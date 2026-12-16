// Package ports defines the interface boundaries of the Reality ecosystem.
// The domain and application layers depend only on these interfaces; concrete
// implementations live in adapters/ and are selected by the composition root
// (cmd/realityd). Nothing in domain/ or app/ imports an adapter.
package ports

import (
	"context"

	"github.com/pokd/pokd/services/reality/domain"
)

// Store is the repository port. The chain remains the source of commitment
// truth; any store is a rebuildable projection.
type Store interface {
	Put(kind, id string, v any) error
	Get(kind, id string, out any) (bool, error)
	List(kind string, out any) error // out must be pointer to slice
	Delete(kind, id string) error
	IdempotencyGet(key string) (*domain.IdemRecord, bool, error)
	IdempotencyPut(rec *domain.IdemRecord) error
	AuditAdd(ev *domain.AuditEvent) error
	AuditList() ([]*domain.AuditEvent, error)
	Checkpoint() (*domain.Checkpoint, error)
	SetCheckpoint(cp *domain.Checkpoint) error
	Close() error
}

// ChainAdapter is the §13.2 chain port, implemented over Cosmos RPC.
// EVM-named methods return domain.ErrEVMNotSupported (Profile D).
type ChainAdapter interface {
	ChainID(ctx context.Context) (string, error)
	LatestBlock(ctx context.Context) (height int64, hash string, err error)
	GetCode(ctx context.Context, address string) (string, error)
	Call(ctx context.Context, to string, data []byte) ([]byte, error)
	EstimateGas(ctx context.Context, tx []byte) (uint64, error)
	SubmitTransaction(ctx context.Context, txBytes []byte) (string, error)
	GetReceipt(ctx context.Context, txHash string) (*domain.TxResult, error)
	GetLogs(ctx context.Context, query string) ([]*domain.TxResult, error)
	FinalityStatus(ctx context.Context) (string, error)
}

// PaymentAdapter is the §8.1 payment port (x402-shaped; no x402 compliance
// is claimed). VerifyWebhookSignature authenticates raw provider callbacks.
type PaymentAdapter interface {
	CreatePaymentRequest(ctx context.Context, o *domain.Order) (*domain.PaymentRequest, error)
	VerifyPayment(ctx context.Context, c *domain.PaymentConfirmation) error
	VerifyWebhookSignature(providerID string, body []byte, signatureHex string) error
	GetPaymentStatus(ctx context.Context, orderID string) (string, error)
	ReconcilePayment(ctx context.Context, orderID string) (string, error)
	ProcessRefund(ctx context.Context, orderID, refundRef string) error
	VerifyReceipt(ctx context.Context, orderID string) (*domain.Order, error)
}

// Anchor is the chain-anchoring port: it commits a reality record intent to
// the existing POKD chain (PER issuance via x/rights) and returns the anchor
// reference. Implementations: adapters/anchor (Cosmos real, Fake for dev).
// Anchoring is optional ecosystem behavior — app.Service works without it,
// leaving records labelled off-chain / non-final.
type Anchor interface {
	AnchorObject(ctx context.Context, intent domain.AnchorIntent) (*domain.AnchorRef, error)
}

// EventBus is the ecosystem event port. Producers (application services)
// publish; independent consumers (indexer projections, graph, notifications,
// MCP gateway, analytics) subscribe. Publishers never call consumers directly.
type EventBus interface {
	Publish(ctx context.Context, ev domain.Event) error
}

// EventLister is optionally implemented by a bus for inspection/debugging.
type EventLister interface {
	List() []domain.Event
}
