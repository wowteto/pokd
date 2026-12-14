package adapter

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// MockAdapter is a deterministic in-memory adapter for devnet and tests.
// It never moves real money.
type MockAdapter struct {
	mu       sync.Mutex
	provider string
	payments map[string]PaymentResult // by idempotency key
	byRef    map[string]string        // provider ref -> idempotency key
	failNext bool
}

// NewMockAdapter creates a mock adapter for a provider id.
func NewMockAdapter(providerID string) *MockAdapter {
	return &MockAdapter{
		provider: providerID,
		payments: map[string]PaymentResult{},
		byRef:    map[string]string{},
	}
}

var _ SettlementAdapter = (*MockAdapter)(nil)

// ProviderID returns the provider id.
func (m *MockAdapter) ProviderID() string { return m.provider }

// FailNext makes the next CreatePayment fail (test control).
func (m *MockAdapter) FailNext() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failNext = true
}

// CreatePayment executes a payment idempotently.
func (m *MockAdapter) CreatePayment(_ context.Context, req PaymentRequest) (PaymentResult, error) {
	if req.IdempotencyKey == "" {
		return PaymentResult{}, errors.New("adapter: idempotency key is required")
	}
	if req.Amount <= 0 {
		return PaymentResult{}, errors.New("adapter: amount must be positive")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.payments[req.IdempotencyKey]; ok {
		return existing, nil
	}
	if m.failNext {
		m.failNext = false
		return PaymentResult{}, fmt.Errorf("adapter: provider unavailable for %s", req.IdempotencyKey)
	}

	ref := providerRef(m.provider, req.IdempotencyKey)
	hash := sha256.Sum256([]byte(m.provider + "|" + req.IdempotencyKey + "|" + req.SettlementID))
	result := PaymentResult{
		ProviderRef:      ref,
		Status:           StatusSucceeded,
		ConfirmationHash: hash[:],
	}
	m.payments[req.IdempotencyKey] = result
	m.byRef[ref] = req.IdempotencyKey
	return result, nil
}

// QueryPayment reports a payment by provider reference or idempotency key.
func (m *MockAdapter) QueryPayment(_ context.Context, refOrKey string) (PaymentResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if result, ok := m.payments[refOrKey]; ok {
		return result, nil
	}
	if key, ok := m.byRef[refOrKey]; ok {
		return m.payments[key], nil
	}
	return PaymentResult{}, fmt.Errorf("adapter: unknown payment %s", refOrKey)
}

func providerRef(providerID, idempotencyKey string) string {
	h := sha256.Sum256([]byte(providerID + "|" + idempotencyKey))
	return "mock-" + strings.ToLower(fmt.Sprintf("%x", h[:8]))
}
