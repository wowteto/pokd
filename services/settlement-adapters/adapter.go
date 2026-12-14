// Package adapter defines the off-chain settlement execution interface.
//
// POKD records authorizations and evidence on-chain; money moves between the
// customer, an authorized payment provider and the payee off-chain. Adapters
// implement provider-specific payment execution behind this interface.
package adapter

import "context"

// PaymentStatus is the provider-reported state of a payment.
type PaymentStatus string

const (
	StatusPending     PaymentStatus = "pending"
	StatusProcessing  PaymentStatus = "processing"
	StatusSucceeded   PaymentStatus = "succeeded"
	StatusFailed      PaymentStatus = "failed"
	StatusRefunded    PaymentStatus = "refunded"
)

// PaymentRequest is an idempotent request to execute an external payment.
type PaymentRequest struct {
	// IdempotencyKey must be stable across retries for the same payment.
	IdempotencyKey string
	// SettlementID is the on-chain settlement record id.
	SettlementID string
	// PayerRef and PayeeRef are provider-side account references (opaque).
	PayerRef string
	PayeeRef string
	// Amount is in minor currency units.
	Amount    int64
	Currency  string
	// MetadataHash binds the payment to the off-chain agreement hash.
	MetadataHash []byte
}

// PaymentResult is the provider response.
type PaymentResult struct {
	ProviderRef string
	Status      PaymentStatus
	// ConfirmationHash is the provider evidence hash recorded on-chain.
	ConfirmationHash []byte
	FailureReason    string
}

// SettlementAdapter executes payments with an authorized provider.
type SettlementAdapter interface {
	// ProviderID matches the on-chain ProviderRecord provider_id.
	ProviderID() string
	// CreatePayment executes (or deterministically resumes) a payment.
	// Implementations MUST be idempotent for a given IdempotencyKey.
	CreatePayment(ctx context.Context, req PaymentRequest) (PaymentResult, error)
	// QueryPayment reports the current provider-side status.
	QueryPayment(ctx context.Context, providerRef string) (PaymentResult, error)
}
