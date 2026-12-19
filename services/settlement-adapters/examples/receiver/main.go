// Example POKD event webhook receiver (developer-facing reference).
//
// Verifies evtwebhook HMAC signatures (hex HMAC-SHA256 over the raw body
// with the shared secret), dedupes by X-POKD-Event-Id, and logs each new
// event as one JSON line. Copy this pattern into your dApp backend; return
// any 2xx quickly and process asynchronously (evtwebhook retries on 5xx).
//
// Run: POKD_WEBHOOK_SECRET=shared-secret go run ./examples/receiver -addr :8090
package main

import (
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	adapter "github.com/pokd/pokd/services/settlement-adapters"
)

func main() {
	addr := flag.String("addr", ":8090", "listen address")
	secret := flag.String("secret", os.Getenv("POKD_WEBHOOK_SECRET"), "shared HMAC secret (or $POKD_WEBHOOK_SECRET)")
	flag.Parse()
	if *secret == "" {
		log.Fatal("receiver: set -secret or POKD_WEBHOOK_SECRET")
	}

	var mu sync.Mutex
	seen := map[string]bool{}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /webhook/pokd", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read body", http.StatusBadRequest)
			return
		}
		got, err := hex.DecodeString(strings.TrimSpace(r.Header.Get("X-POKD-Signature")))
		if err != nil || !hmac.Equal(got, adapter.ComputeWebhookSignature(body, *secret)) {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}
		eventID := r.Header.Get("X-POKD-Event-Id")
		mu.Lock()
		if seen[eventID] {
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"duplicate"}`))
			return
		}
		seen[eventID] = true
		mu.Unlock()

		// Parse + handle your business logic here (idempotent on event_id).
		var ev map[string]any
		if err := json.Unmarshal(body, &ev); err == nil {
			line, _ := json.Marshal(ev)
			fmt.Println(string(line))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	log.Printf("receiver listening on %s (POST /webhook/pokd)", *addr)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
