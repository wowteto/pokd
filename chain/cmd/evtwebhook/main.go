// evtwebhook is the POKD chain-event webhook dispatcher.
//
// It subscribes to CometBFT transaction events and POSTs signed JSON
// payloads to developer-configured endpoints (dApp backends, payment
// reconcilers, indexers). This is the OUTBOUND direction of the universal
// webhook integration: PSP -> POKD confirmations enter through mobilegw
// /webhooks/{providerID}; POKD -> developer notifications leave through
// this service.
//
// Delivery contract:
//   - Headers: X-POKD-Signature = hex HMAC-SHA256(body, subscription secret)
//     (same scheme as inbound PSP webhooks; verify with
//     services/settlement-adapters ComputeWebhookSignature), X-POKD-Event-Id.
//   - event_id is deterministic per event instance; receivers MUST dedupe
//     on it (delivery is at-least-once: retries reuse the same body).
//   - Retries: up to 5 attempts with exponential backoff on network errors
//     and 5xx; other 4xx are dropped (logged).
//
// Config (JSON file, -config):
//
//	{"subscriptions":[{"id":"demo","url":"http://127.0.0.1:8090/webhook/pokd",
//	                   "secret":"shared-secret","events":["settlement_settled"]}]}
//
// Empty "events" subscribes to all event types.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"time"

	cmthttp "github.com/cometbft/cometbft/rpc/client/http"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	tmtypes "github.com/cometbft/cometbft/types"

	adapter "github.com/pokd/pokd/services/settlement-adapters"
)

const subscriptionQueueSize = 256

type queuedDelivery struct {
	eventID string
	body    []byte
}

type subscription struct {
	ID     string   `json:"id"`
	URL    string   `json:"url"`
	Secret string   `json:"secret"`
	Events []string `json:"events,omitempty"`
}

type config struct {
	Subscriptions []subscription `json:"subscriptions"`
}

type payload struct {
	EventID    string              `json:"event_id"`
	EventType  string              `json:"event_type"`
	ChainID    string              `json:"chain_id"`
	Height     int64               `json:"height"`
	TxHash     string              `json:"txhash"`
	Timestamp  string              `json:"timestamp"`
	Attributes map[string][]string `json:"attributes"`
}

func main() {
	node := flag.String("node", "tcp://127.0.0.1:26657", "CometBFT RPC node (tcp://host:port)")
	wsEndpoint := flag.String("ws-endpoint", "/websocket", "websocket endpoint path")
	configPath := flag.String("config", "evtwebhook-subscriptions.json", "subscriptions JSON file")
	chainID := flag.String("chain-id", "pokd-localnet-1", "chain id stamped on payloads")
	flag.Parse()

	raw, err := os.ReadFile(*configPath)
	if err != nil {
		fatal(err)
	}
	var cfg config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fatal(fmt.Errorf("parse config: %w", err))
	}
	if len(cfg.Subscriptions) == 0 {
		fatal(fmt.Errorf("no subscriptions configured"))
	}
	for _, s := range cfg.Subscriptions {
		if s.URL == "" || s.Secret == "" {
			fatal(fmt.Errorf("subscription %q: url and secret are required", s.ID))
		}
	}
	fmt.Printf("evtwebhook: %d subscription(s), node=%s chain=%s\n", len(cfg.Subscriptions), *node, *chainID)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	queues := startWorkers(ctx, &cfg)

	reconnectDelay := time.Second
	for {
		if ctx.Err() != nil {
			fmt.Println("evtwebhook: shutting down")
			return
		}
		client, err := cmthttp.New(*node, *wsEndpoint)
		if err != nil {
			fmt.Fprintf(os.Stderr, "evtwebhook: invalid node client (%v)\n", err)
			if !sleepContext(ctx, reconnectDelay) {
				return
			}
			reconnectDelay = nextBackoff(reconnectDelay)
			continue
		}
		var events <-chan ctypes.ResultEvent
		if err := client.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "evtwebhook: waiting for node events (%v)\n", err)
			if !sleepContext(ctx, reconnectDelay) {
				return
			}
			reconnectDelay = nextBackoff(reconnectDelay)
			continue
		}
		events, err = client.Subscribe(ctx, "", "tm.event='Tx'", 128)
		if err != nil {
			_ = client.Stop()
			fmt.Fprintf(os.Stderr, "evtwebhook: subscribe failed (%v)\n", err)
			if !sleepContext(ctx, reconnectDelay) {
				return
			}
			reconnectDelay = nextBackoff(reconnectDelay)
			continue
		}
		reconnectDelay = time.Second
		fmt.Println("evtwebhook: subscribed to tm.event='Tx'")

		streamClosed := false
		for !streamClosed {
			select {
			case <-ctx.Done():
				_ = client.Stop()
				fmt.Println("evtwebhook: shutting down")
				return
			case ev, ok := <-events:
				if !ok {
					fmt.Fprintln(os.Stderr, "evtwebhook: websocket stream closed, reconnecting")
					streamClosed = true
					break
				}
				etx, ok := ev.Data.(tmtypes.EventDataTx)
				if !ok {
					continue
				}
				txHashBytes := sha256.Sum256(etx.Tx) // CometBFT tx hash = sha256(tx)
				enqueueEvents(&cfg, queues, *chainID, hex.EncodeToString(txHashBytes[:]), etx.Height, ev.Events)
			}
		}
		_ = client.Stop()
		if !sleepContext(ctx, reconnectDelay) {
			return
		}
	}
}

func nextBackoff(cur time.Duration) time.Duration {
	next := cur * 2
	if next > 30*time.Second {
		return 30 * time.Second
	}
	return next
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func startWorkers(ctx context.Context, cfg *config) map[string]chan queuedDelivery {
	queues := make(map[string]chan queuedDelivery, len(cfg.Subscriptions))
	for _, sub := range cfg.Subscriptions {
		s := sub
		ch := make(chan queuedDelivery, subscriptionQueueSize)
		queues[s.ID] = ch
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-ch:
					if !ok {
						return
					}
					deliver(ctx, s, item.eventID, item.body)
				}
			}
		}()
	}
	return queues
}

func enqueueEvents(cfg *config, queues map[string]chan queuedDelivery, chainID, txHash string, height int64, events map[string][]string) {
	byType := groupAttributes(events)
	payloads := buildPayloads(chainID, txHash, height, byType)
	for _, sub := range cfg.Subscriptions {
		ch := queues[sub.ID]
		for _, p := range payloads {
			if len(sub.Events) > 0 && !contains(sub.Events, p.EventType) {
				continue
			}
			body, err := json.Marshal(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "evtwebhook: marshal %s: %v\n", sub.ID, err)
				continue
			}
			if ch == nil {
				deliver(context.Background(), sub, p.EventID, body)
				continue
			}
			select {
			case ch <- queuedDelivery{eventID: p.EventID, body: body}:
			default:
				fmt.Fprintf(os.Stderr, "evtwebhook: subscription %s queue full (%d), dropping event %s\n", sub.ID, subscriptionQueueSize, p.EventID)
			}
		}
	}
}

// groupAttributes splits "type.attr" event keys into per-type attribute maps.
func groupAttributes(events map[string][]string) map[string]map[string][]string {
	out := map[string]map[string][]string{}
	for key, values := range events {
		typ, attr, found := strings.Cut(key, ".")
		if !found {
			continue
		}
		if out[typ] == nil {
			out[typ] = map[string][]string{}
		}
		out[typ][attr] = values
	}
	return out
}

func buildPayloads(chainID, txHash string, height int64, byType map[string]map[string][]string) []payload {
	types := make([]string, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	sort.Strings(types)
	out := make([]payload, 0, len(types))
	for _, t := range types {
		if t == "message" || t == "tx" {
			continue // envelope events, not domain events
		}
		out = append(out, payload{
			EventID:    eventID(txHash, height, t, byType[t]),
			EventType:  t,
			ChainID:    chainID,
			Height:     height,
			TxHash:     txHash,
			Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
			Attributes: byType[t],
		})
	}
	return out
}

// eventID is deterministic per event instance: same event redelivered after
// retry carries the same id so receivers can dedupe.
func eventID(txHash string, height int64, eventType string, attrs map[string][]string) string {
	h := sha256.New()
	h.Write([]byte("pokd/evtwebhook/v1|"))
	h.Write([]byte(txHash))
	h.Write([]byte(fmt.Sprintf("|%d|%s|", height, eventType)))
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		for _, v := range attrs[k] {
			h.Write([]byte(v))
			h.Write([]byte{0})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func deliver(ctx context.Context, sub subscription, eventID string, body []byte) {
	sig := hex.EncodeToString(adapter.ComputeWebhookSignature(body, sub.Secret))
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	backoff := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second}
	for attempt := 0; attempt <= len(backoff); attempt++ {
		if ctx.Err() != nil {
			return
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.URL, bytes.NewReader(body))
		if err != nil {
			fmt.Fprintf(os.Stderr, "evtwebhook: %s bad url: %v\n", sub.ID, err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-POKD-Signature", sig)
		req.Header.Set("X-POKD-Event-Id", eventID)
		req.Header.Set("X-POKD-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
		resp, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				fmt.Printf("evtwebhook: delivered %s -> %s (attempt %d)\n", eventID, sub.ID, attempt+1)
				return
			}
			if resp.StatusCode < 500 {
				fmt.Fprintf(os.Stderr, "evtwebhook: %s -> %s rejected HTTP %d (dropping)\n", eventID, sub.ID, resp.StatusCode)
				return
			}
			err = fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if attempt < len(backoff) {
			fmt.Fprintf(os.Stderr, "evtwebhook: %s -> %s attempt %d failed (%v), retrying in %s\n", eventID, sub.ID, attempt+1, err, backoff[attempt])
			if !sleepContext(ctx, backoff[attempt]) {
				return
			}
		}
	}
	fmt.Fprintf(os.Stderr, "evtwebhook: %s -> %s EXHAUSTED retries (dropped)\n", eventID, sub.ID)
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "evtwebhook:", err)
	os.Exit(1)
}
