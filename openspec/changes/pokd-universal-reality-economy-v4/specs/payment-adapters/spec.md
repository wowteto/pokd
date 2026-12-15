# Payment Adapters Specification Delta

## ADDED Requirements

### Requirement: Adapter interface
Payment adapters SHALL implement createPaymentRequest, verifyPayment,
submitPayment, getPaymentStatus, reconcilePayment, processRefund (reference),
and verifyReceipt. Phase 2 ships one adapter (manual/HMAC) reusing
`services/settlement-adapters` signature verification. The interface shape is
x402-compatible; no x402 certification/compliance SHALL be claimed.

#### Scenario: Verify callback
- **WHEN** a provider callback arrives with a valid HMAC and matching
  amount/currency/provider binding
- **THEN** the payment transitions to PAYMENT_VERIFIED

#### Scenario: Forged callback
- **WHEN** the signature or amount mismatches
- **THEN** verification fails and no order state advances (frontend callbacks
  are never trusted)

### Requirement: Payment state machine
Payments SHALL follow CREATED→PAYMENT_REQUIRED→PAYMENT_SUBMITTED→
PAYMENT_VERIFIED→PAYMENT_SETTLED (+FAILED/EXPIRED/REFUND_PENDING/REFUNDED/
DISPUTED/RECONCILIATION_REQUIRED). Payment and chain transactions SHALL NOT
be assumed atomic.

#### Scenario: Duplicate payment claim
- **WHEN** the same provider reference is submitted twice
- **THEN** the second is rejected as duplicate

### Requirement: Replay protection
Callbacks SHALL require per-provider secrets, uniqueness of provider
reference/confirmation hash, and idempotency handling. Replays SHALL NOT
double-settle orders.

#### Scenario: Replayed webhook
- **WHEN** an identical callback is delivered again
- **THEN** it is deduplicated without changing settled amounts
