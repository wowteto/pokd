# Node Settlement Specification

Version: draft 1.0. Extends [NODE_ECONOMICS.md](NODE_ECONOMICS.md) §12 of the
master specification and the implemented `x/settlement` module.

## 1. Flow

```text
1. Customer signs service contract (off-chain)
2. Customer pays licensed provider OR provides verified payment commitment
3. System confirms usable budget (x/economics)
4. Node delivers service; contribution proof recorded
5. Customer / authorized acceptor confirms delivery
6. PER generates a payment request matching contract terms
7. External provider executes payment
8. Provider returns transaction evidence (reference + hash)
9. POKD marks Settled (x/settlement → x/economics/x/nodecapital links)
```

POKD does not custody customer funds in the MVP. Money moves customer → provider
→ payee outside the chain's control; the chain records authorizations and
evidence.

## 2. Requirements

| Requirement | Implementation |
| --- | --- |
| Payment Authorization | Budget registered with funding evidence; provider authorized by authority (`x/settlement` ProviderRecord) |
| Idempotency | Deterministic settlement ids; duplicate create/confirm rejected by state machine |
| Double-payment prevention | One settlement per payment request; settled is terminal except via dispute |
| Refund handling | Correcting records only; history append-only (refund = reversal record referencing original) |
| Dispute handling | Dispute reference hash on the settlement; resolution recorded off-chain + on-chain status |
| Payment failure | Provider-signed failure with reason hash |
| Audit trail | Every transition carries actor, height, timestamps and evidence hashes |

## 3. Adapter interface

Off-chain execution sits behind `SettlementAdapter` (see
`services/settlement-adapters`):

```go
type SettlementAdapter interface {
    ProviderID() string
    CreatePayment(ctx, PaymentRequest) (ProviderRef, error)
    QueryPayment(ctx, ProviderRef) (PaymentStatus, error)
}
```

Adapters authenticate provider callbacks; the chain accepts confirmation only
from the registered provider signer account with a provider reference and a
32-byte confirmation hash. A mock adapter ships for devnet/tests; production
adapters require provider due diligence (see THREAT_MODEL).

## 4. Statuses

`pending → settled | failed`, any → `disputed`; `settled → reconciled` via
authority reconciliation reference. `settled` requires confirmation evidence —
an emitted event or UI state is never sufficient.

## 5. Non-goals

Custody, escrow of customer funds by POKD, exchange services, lending, and
automatic payout execution inside consensus.
