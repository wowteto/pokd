package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestGroupAttributesAndPayloads(t *testing.T) {
	events := map[string][]string{
		"settlement_settled.settlement_id": {"abc123"},
		"settlement_settled.provider_id":   {"mock-bank"},
		"message.action":                   {"/pokd.settlement.v1.MsgSubmitConfirmation"},
		"tx.hash":                          {"DEADBEEF"},
	}
	grouped := groupAttributes(events)
	if len(grouped["settlement_settled"]) != 2 {
		t.Fatalf("expected 2 settlement attributes, got %v", grouped)
	}
	payloads := buildPayloads("pokd-localnet-1", "DEADBEEF", 42, grouped)
	if len(payloads) != 1 {
		t.Fatalf("expected 1 domain payload (message/tx filtered), got %d", len(payloads))
	}
	p := payloads[0]
	if p.EventType != "settlement_settled" || p.ChainID != "pokd-localnet-1" || p.Height != 42 {
		t.Fatalf("unexpected payload: %+v", p)
	}
	if p.Attributes["settlement_id"][0] != "abc123" {
		t.Fatalf("attribute mismatch: %+v", p.Attributes)
	}
}

func TestEventIDDeterministic(t *testing.T) {
	attrs := map[string][]string{"b": {"2"}, "a": {"1"}}
	id1 := eventID("TXHASH", 7, "settlement_settled", attrs)
	id2 := eventID("TXHASH", 7, "settlement_settled", map[string][]string{"a": {"1"}, "b": {"2"}})
	if id1 != id2 {
		t.Fatalf("event id not deterministic: %s vs %s", id1, id2)
	}
	if other := eventID("TXHASH", 8, "settlement_settled", attrs); other == id1 {
		t.Fatal("event id must change with height")
	}
}

func TestAsyncWorkersIsolateSlowSubscribersAndDisableRedirects(t *testing.T) {
	var mu sync.Mutex
	var fastGotSig, fastGotTS string
	var redirectFollowed bool

	fastSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		fastGotSig = r.Header.Get("X-POKD-Signature")
		fastGotTS = r.Header.Get("X-POKD-Timestamp")
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer fastSrv.Close()

	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		redirectFollowed = true
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer targetSrv.Close()

	redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetSrv.URL, http.StatusTemporaryRedirect)
	}))
	defer redirSrv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &config{
		Subscriptions: []subscription{
			{ID: "redir", URL: redirSrv.URL, Secret: "sec-redir"},
			{ID: "fast", URL: fastSrv.URL, Secret: "sec-fast"},
		},
	}
	queues := startWorkers(ctx, cfg)
	enqueueEvents(cfg, queues, "pokd-1", "DEAD", 10, map[string][]string{
		"settlement_settled.settlement_id": {"s1"},
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		done := fastGotSig != "" && fastGotTS != ""
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if fastGotSig == "" || fastGotTS == "" {
		t.Fatalf("expected fast worker delivery with signature and timestamp, got sig=%q ts=%q", fastGotSig, fastGotTS)
	}
	if redirectFollowed {
		t.Fatal("outbound webhook client must NOT follow redirects")
	}
}
