package adapter

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// WebhookVerifier verifies generic payment-provider webhooks without tying
// POKD to any specific provider: any PSP that can send an HMAC-SHA256 signed
// JSON webhook works. The expected payload shape is provider-agnostic:
//
//	{
//	  "idempotency_key": "<settlement id reference>",
//	  "provider_ref": "<provider transaction reference>",
//	  "status": "succeeded" | "failed" | "refunded" | "pending",
//	  "amount": 5000,
//	  "currency": "USD"
//	}
//
// The signature header value must be the hex HMAC-SHA256 of the raw body
// using the shared secret configured for that provider.
type WebhookVerifier struct {
	Secret string
}

// WebhookEvent is a normalized payment webhook.
type WebhookEvent struct {
	IdempotencyKey string `json:"idempotency_key"`
	ProviderRef    string `json:"provider_ref"`
	Status         string `json:"status"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	// Timestamp (unix seconds) and EventID are optional freshness/replay
	// fields (audit R3-08): when Timestamp is set, Verify enforces a ±5
	// minute window; gateways additionally dedupe EventID. Providers that
	// cannot send them rely on the chain-side provider_ref uniqueness.
	Timestamp int64  `json:"timestamp,omitempty"`
	EventID   string `json:"event_id,omitempty"`
}

// Verify checks the HMAC signature and parses the event.
func (v WebhookVerifier) Verify(body []byte, signatureHex string) (*WebhookEvent, error) {
	if v.Secret == "" {
		return nil, errors.New("webhook: secret not configured")
	}
	expected := ComputeWebhookSignature(body, v.Secret)
	got, err := hex.DecodeString(strings.TrimSpace(signatureHex))
	if err != nil {
		return nil, errors.New("webhook: signature must be hex")
	}
	if !hmac.Equal(got, expected) {
		return nil, errors.New("webhook: signature mismatch")
	}
	var ev WebhookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return nil, err
	}
	if ev.Timestamp != 0 {
		now := time.Now().Unix()
		diff := now - ev.Timestamp
		if diff < 0 {
			diff = -diff
		}
		if diff > 300 {
			return nil, errors.New("webhook: timestamp outside 5-minute freshness window")
		}
	}
	return &ev, nil
}

// ComputeWebhookSignature returns HMAC-SHA256(body, secret).
func ComputeWebhookSignature(body []byte, secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return mac.Sum(nil)
}

// ConfirmationHashForEvent derives the uniform on-chain evidence hash.
func (ev *WebhookEvent) ConfirmationHashForEvent() []byte {
	return ConfirmationHash("webhook-"+ev.Status, ev.ProviderRef, ev.IdempotencyKey, strconv.FormatInt(ev.Amount, 10), ev.Currency)
}
