package reality

import (
	"context"
	"crypto/hmac"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	adapters "github.com/pokd/pokd/services/settlement-adapters"
)

// PaymentRequest is created for an order before payment is submitted.
type PaymentRequest struct {
	OrderID     string `json:"order_id"`
	ProviderID  string `json:"provider_id"`
	ProviderRef string `json:"provider_reference"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	BillingUnit string `json:"billing_unit"`
	// Instructions are operator-defined text for manual rails; empty otherwise.
	Instructions string `json:"instructions,omitempty"`
}

// PaymentConfirmation is verified provider evidence for an order.
type PaymentConfirmation struct {
	OrderID        string `json:"order_id"`
	ProviderID     string `json:"provider_id"`
	ProviderRef    string `json:"provider_reference"`
	Status         string `json:"status"` // succeeded|failed
	AmountMinor    int64  `json:"amount_minor"`
	Currency       string `json:"currency"`
	ConfirmationID string `json:"confirmation_id,omitempty"`
}

// PaymentAdapter is the §8.1 interface (x402-shaped; no x402 compliance claimed).
type PaymentAdapter interface {
	CreatePaymentRequest(ctx context.Context, o *Order) (*PaymentRequest, error)
	VerifyPayment(ctx context.Context, c *PaymentConfirmation) error
	GetPaymentStatus(ctx context.Context, orderID string) (string, error)
	ReconcilePayment(ctx context.Context, orderID string) (string, error)
	ProcessRefund(ctx context.Context, orderID, refundRef string) error
	VerifyReceipt(ctx context.Context, orderID string) (*Order, error)
}

// ManualAdapter verifies HMAC-signed provider webhooks using the same scheme
// as services/settlement-adapters. Secrets are per-provider; an empty secret
// for a provider means that provider is not configured (fail closed, unless
// AllowInsecureDev is set for local tests — server-side explicit opt-in).
type ManualAdapter struct {
	Secrets          map[string]string // providerID -> HMAC secret
	AllowInsecureDev bool              // tests/local only; never production
	seenRefs         map[string]bool   // providerRef single-use registry
	seenConfirms     map[string]bool   // confirmation hash single-use
	statusByOrder    map[string]string
}

func NewManualAdapter(secrets map[string]string) *ManualAdapter {
	return &ManualAdapter{
		Secrets: secrets, seenRefs: map[string]bool{},
		seenConfirms: map[string]bool{}, statusByOrder: map[string]string{},
	}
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

func (m *ManualAdapter) CreatePaymentRequest(ctx context.Context, o *Order) (*PaymentRequest, error) {
	providerID := "manual"
	return &PaymentRequest{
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
		return fmt.Errorf("%w: provider %s not configured", ErrUnauthorized, providerID)
	}
	expected := adapters.ComputeWebhookSignature(body, secret)
	sig, err := hex.DecodeString(strings.TrimSpace(signatureHex))
	if err != nil {
		return fmt.Errorf("%w: bad signature encoding", ErrUnauthorized)
	}
	if !hmac.Equal(expected, sig) {
		return fmt.Errorf("%w: webhook signature mismatch", ErrUnauthorized)
	}
	return nil
}

func (m *ManualAdapter) VerifyPayment(ctx context.Context, c *PaymentConfirmation) error {
	if c.Status != "succeeded" {
		return fmt.Errorf("%w: provider status %q is not succeeded", ErrValidation, c.Status)
	}
	if c.ProviderRef == "" {
		return fmt.Errorf("%w: provider_reference required", ErrValidation)
	}
	if m.seenRefs == nil {
		m.seenRefs = map[string]bool{}
	}
	if m.seenConfirms == nil {
		m.seenConfirms = map[string]bool{}
	}
	if m.seenRefs[c.ProviderRef] {
		return fmt.Errorf("%w: provider_reference already consumed", ErrDuplicate)
	}
	confKey := c.ProviderID + ":" + c.ProviderRef
	if c.ConfirmationID != "" {
		confKey = c.ProviderID + ":" + c.ConfirmationID
	}
	if m.seenConfirms[confKey] {
		return fmt.Errorf("%w: confirmation already consumed", ErrDuplicate)
	}
	m.seenRefs[c.ProviderRef] = true
	m.seenConfirms[confKey] = true
	if m.statusByOrder == nil {
		m.statusByOrder = map[string]string{}
	}
	m.statusByOrder[c.OrderID] = "PAYMENT_VERIFIED"
	return nil
}

func (m *ManualAdapter) GetPaymentStatus(ctx context.Context, orderID string) (string, error) {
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
		return fmt.Errorf("%w: refund reference required", ErrValidation)
	}
	if m.statusByOrder == nil {
		m.statusByOrder = map[string]string{}
	}
	m.statusByOrder[orderID] = "REFUNDED"
	return nil
}

func (m *ManualAdapter) VerifyReceipt(ctx context.Context, orderID string) (*Order, error) {
	return nil, errors.New("receipt resolution is performed by the Reality service store")
}
