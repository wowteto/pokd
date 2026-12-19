package payment

import (
	"context"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pokd/pokd/services/reality/domain"

	adapters "github.com/pokd/pokd/services/settlement-adapters"
)

// ManualAdapter implements ports.PaymentAdapter (interface in ports/;
// PaymentRequest/PaymentConfirmation types in domain/).

// ManualAdapter verifies HMAC-signed provider webhooks using the same scheme
// as services/settlement-adapters. Secrets are per-provider; an empty secret
// for a provider means that provider is not configured (fail closed, unless
// AllowInsecureDev is set for local tests — server-side explicit opt-in).
type ManualAdapter struct {
	mu               sync.Mutex
	Secrets          map[string]string // providerID -> HMAC secret
	AllowInsecureDev bool              // tests/local only; never production
	seenRefs         map[string]bool   // providerRef single-use registry
	seenConfirms     map[string]bool   // confirmation hash single-use
	statusByOrder    map[string]string
	statePath        string
}

func NewManualAdapter(secrets map[string]string) *ManualAdapter {
	return &ManualAdapter{
		Secrets: secrets, seenRefs: map[string]bool{},
		seenConfirms: map[string]bool{}, statusByOrder: map[string]string{},
	}
}

func NewManualAdapterWithState(secrets map[string]string, statePath string) (*ManualAdapter, error) {
	m := NewManualAdapter(secrets)
	m.statePath = statePath
	if statePath != "" {
		bz, err := os.ReadFile(statePath) // #nosec G304 -- operator-configured state path
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			var snap struct {
				SeenRefs      map[string]bool   `json:"seen_refs"`
				SeenConfirms  map[string]bool   `json:"seen_confirms"`
				StatusByOrder map[string]string `json:"status_by_order"`
			}
			if err := json.Unmarshal(bz, &snap); err != nil {
				return nil, fmt.Errorf("load manual payment state: %w", err)
			}
			if snap.SeenRefs != nil {
				m.seenRefs = snap.SeenRefs
			}
			if snap.SeenConfirms != nil {
				m.seenConfirms = snap.SeenConfirms
			}
			if snap.StatusByOrder != nil {
				m.statusByOrder = snap.StatusByOrder
			}
		}
	}
	return m, nil
}

func (m *ManualAdapter) secret(providerID string) (string, bool) {
	if m.Secrets != nil {
		if s, ok := m.Secrets[providerID]; ok && s != "" {
			return s, true
		}
	}
	if m.AllowInsecureDev {
		return "", true
	}
	return "", false
}

func (m *ManualAdapter) CreatePaymentRequest(ctx context.Context, o *domain.Order) (*domain.PaymentRequest, error) {
	providerID := "manual"
	return &domain.PaymentRequest{
		OrderID: o.ID, ProviderID: providerID,
		ProviderRef: "pay_" + o.ID,
		AmountMinor: o.AskingPriceMinor, Currency: o.Currency,
		BillingUnit:  o.BillingUnit,
		Instructions: "Pay via the configured provider, then the provider webhook confirms.",
	}, nil
}

// VerifyWebhookSignature checks an X-POKD-Signature hex HMAC over the raw body.
func (m *ManualAdapter) VerifyWebhookSignature(providerID string, body []byte, signatureHex string) error {
	secret, ok := m.secret(providerID)
	if !ok {
		return fmt.Errorf("%w: provider %s not configured", domain.ErrUnauthorized, providerID)
	}
	expected := adapters.ComputeWebhookSignature(body, secret)
	sig, err := hex.DecodeString(strings.TrimSpace(signatureHex))
	if err != nil {
		return fmt.Errorf("%w: bad signature encoding", domain.ErrUnauthorized)
	}
	if !hmac.Equal(expected, sig) {
		return fmt.Errorf("%w: webhook signature mismatch", domain.ErrUnauthorized)
	}
	return nil
}

func (m *ManualAdapter) VerifyPayment(ctx context.Context, c *domain.PaymentConfirmation) error {
	if c.Status != "succeeded" {
		return fmt.Errorf("%w: provider status %q is not succeeded", domain.ErrValidation, c.Status)
	}
	if c.ProviderRef == "" {
		return fmt.Errorf("%w: provider_reference required", domain.ErrValidation)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seenRefs == nil {
		m.seenRefs = map[string]bool{}
	}
	if m.seenConfirms == nil {
		m.seenConfirms = map[string]bool{}
	}
	if m.seenRefs[c.ProviderRef] {
		return fmt.Errorf("%w: provider_reference already consumed", domain.ErrDuplicate)
	}
	confKey := c.ProviderID + ":" + c.ProviderRef
	if c.ConfirmationID != "" {
		confKey = c.ProviderID + ":" + c.ConfirmationID
	}
	if m.seenConfirms[confKey] {
		return fmt.Errorf("%w: confirmation already consumed", domain.ErrDuplicate)
	}
	m.seenRefs[c.ProviderRef] = true
	m.seenConfirms[confKey] = true
	if m.statusByOrder == nil {
		m.statusByOrder = map[string]string{}
	}
	prevStatus := m.statusByOrder[c.OrderID]
	m.statusByOrder[c.OrderID] = "PAYMENT_VERIFIED"
	if err := m.flushLocked(); err != nil {
		delete(m.seenRefs, c.ProviderRef)
		delete(m.seenConfirms, confKey)
		if prevStatus == "" {
			delete(m.statusByOrder, c.OrderID)
		} else {
			m.statusByOrder[c.OrderID] = prevStatus
		}
		return err
	}
	return nil
}

func (m *ManualAdapter) GetPaymentStatus(ctx context.Context, orderID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.statusByOrder[orderID]; ok {
		return s, nil
	}
	return "PAYMENT_REQUIRED", nil
}

func (m *ManualAdapter) ReconcilePayment(ctx context.Context, orderID string) (string, error) {
	return m.GetPaymentStatus(ctx, orderID)
}

func (m *ManualAdapter) ProcessRefund(ctx context.Context, orderID, refundRef string) error {
	if refundRef == "" {
		return fmt.Errorf("%w: refund reference required", domain.ErrValidation)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.statusByOrder == nil {
		m.statusByOrder = map[string]string{}
	}
	m.statusByOrder[orderID] = "REFUNDED"
	return m.flushLocked()
}

func (m *ManualAdapter) flushLocked() error {
	if m.statePath == "" {
		return nil
	}
	snap := struct {
		SeenRefs      map[string]bool   `json:"seen_refs"`
		SeenConfirms  map[string]bool   `json:"seen_confirms"`
		StatusByOrder map[string]string `json:"status_by_order"`
	}{
		SeenRefs:      m.seenRefs,
		SeenConfirms:  m.seenConfirms,
		StatusByOrder: m.statusByOrder,
	}
	bz, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	dir := filepath.Dir(m.statePath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".manual-payment-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(bz); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Chmod(0o600)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, m.statePath)
}

func (m *ManualAdapter) VerifyReceipt(ctx context.Context, orderID string) (*domain.Order, error) {
	return nil, errors.New("receipt resolution is performed by the Reality service store")
}
