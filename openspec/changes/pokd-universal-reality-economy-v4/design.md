# Design: POKD Universal Reality Economy v4 (Phase 2 MVP)

## Context

Phase Zero (7 reports in `openspec/handoff/`) established: Cosmos SDK v0.55.2 +
CometBFT v0.40.1 chain with 14 modules; **Profile D** (no EVM anywhere);
no SQL layer; gateway/gRPC/CometBFT surfaces inventoried. Master spec v4.0
§21.4 limits Phase 2 to: chain adapter, RO registration, offer registration,
fixed-price offers, basic PER, agent discovery, one payment adapter, PoF,
minimal marketplace. §21.5 lists required tests. Open Spec config rules apply
(proposal naming, design security section, tasks ending build/test/docs).

## Architecture (logical → physical)

```
Human dApp / Agent SDK / MCP (future)          ← clients (REST /api/v1)
        │
Reality service (services/reality, NEW Go module)
  reality-object · offer/pricing · demand-lite · per-rights · agent policy
  payment-adapters (manual/HMAC) · PoF · marketplace listing · audit log
  repository interface ── MemStore/FileStore (dev) · SQLStore (PostgreSQL)
  chain adapter ── Cosmos RPC (status/tx) · EVM methods → ErrEVMNotSupported
  indexer ── CometBFT-shaped block/tx feed, checkpoints, reorg rollback
        │
Existing POKD chain (UNCHANGED modules) + settlement-adapters (reused)
```

## Key decisions

1. **Profile D deviation (documented, §13.2).** Adapter implements
   `getChainId`, `getLatestBlock`, `submitTransaction`, `getReceipt`,
   `getLogs` (tx-search equivalent), `getFinalityStatus` over CometBFT RPC.
   `getCode`/`call`/`estimateGas` return `ErrEVMNotSupported`. No silent stubs
   returning fake success.
2. **Objects/offers are separate entities (RO vs ROFFER-1).** Offer carries
   seller authority reference; signature = Ed25519 over canonical offer JSON
   (domain-separated), verified server-side on create/update/withdraw.
3. **Pricing integrity.** Billing unit + currency + rights scope mandatory;
   `FIXED`/`PER_UNIT` in MVP; asking price, paid price and seller-reported
   value are distinct fields. Analytics (later) must show sample sizes.
4. **PER activation gates (§5.3).** A right reaches ACTIVE only when seller
   authority, offer terms, verified payment, and fulfillment conditions (per
   offer policy) all hold. Payment alone never activates.
5. **Payment = one adapter.** Manual/HMAC adapter implementing §8.1 interface;
   webhook verification reuses `settlement-adapters.ComputeWebhookSignature`
   pattern (constant-time compare, per-provider secrets, duplicate-claim
   rejection). Interface is x402-shaped; no x402 compliance is claimed.
6. **PoF separate from PoUC (§7.4).** Fulfillment asks "was the commitment
   fulfilled?" and is recorded per order with delivery hash + acknowledgments.
7. **Storage.** Repository interface; MemStore for tests/dev; FileStore
   (JSON snapshot) for durable local dev; SQLStore (database/sql, portable
   records schema) for PostgreSQL. `migrations/001_init.sql` contains the
   portable schema actually used by SQLStore, with §14 normalized tables as
   the documented production target. Chain remains commitment source of truth;
   service DB is a rebuildable projection (indexer checkpoints).
8. **Privacy by schema (§2.7).** Privacy classes enforced server-side;
   forbidden payload keys (raw media bytes, password/seed/PII patterns)
   rejected; location precision reduced to coarse values at ingest.
9. **Idempotency everywhere.** `Idempotency-Key` on mutations; stored request
   hash + response; same key+different payload → conflict.
10. **Indexer reorg handling.** Blocks keyed by (height, hash); a competing
    hash at an applied height triggers rollback to the checkpoint before that
    height and replay. (CometBFT has deterministic finality; rollback logic
    still protects against reorg-shaped feeds and manual corrections.)

## State machines (summary)

- Object: DRAFT→REGISTERED→PUBLISHED→DISCOVERABLE→OFFERED→LICENSED→ACCESSED→CONSUMED (+SUSPENDED/WITHDRAWN/REVOKED/EXPIRED/DISPUTED/SUPERSEDED)
- Offer: DRAFT→ACTIVE→WITHDRAWN/EXPIRED (versioned; signature per version)
- Demand: DRAFT→PUBLISHED→MATCHING→OFFERS_RECEIVED→SELECTED→FUNDED→FULFILLING→VERIFIED→COMPLETED (+CANCELLED/EXPIRED/DISPUTED/UNFUNDED) — objects/matches in Phase 2; engine later
- PER right: PROPOSED→CREATED→PRICED→OFFERED→ASSIGNED→VERIFIED→ACTIVE→EXERCISED→SETTLED (+REVOKED/EXPIRED/DISPUTED/SUSPENDED/SUPERSEDED)
- Payment: CREATED→PAYMENT_REQUIRED→PAYMENT_SUBMITTED→PAYMENT_VERIFIED→PAYMENT_SETTLED (+FAILED/EXPIRED/REFUND_PENDING/REFUNDED/DISPUTED/RECONCILIATION_REQUIRED)
- Bounty: DRAFT→OPEN→CLAIMED→SUBMITTED→VERIFYING→ACCEPTED→EARNED→SETTLED (+REJECTED/DISPUTED/CANCELLED/EXPIRED); UNFUNDED explicit
- Fulfillment: PENDING→DELIVERED→ACKNOWLEDGED/VERIFIED→COMPLETED (+REJECTED/DISPUTED)

## Security

Residual risks: `openspec/handoff/integration-risk-register.md` (R-01…R-12)
plus v4 §17.1 threat list. Mapping highlights:

- Fake payment callback / duplicate payment → HMAC + provider-status +
  amount/currency binding + single-consumption; frontend callbacks never trusted.
- Agent budget escalation → policy stored server-side; agents cannot mutate
  own policy; on-chain `x/agent` limits remain the hard ceiling when anchored.
- Rights escalation → activation gate (§5.3) + seller-authority reference check.
- Replay → idempotency keys, offer version signatures with nonce/deadline,
  payment claim uniqueness.
- Privacy → forbidden-field rejection, privacy classes, no raw media storage.
- Honest claims → "asking price ≠ market value", finality labels, Profile D
  disclosures in API `meta` and docs. No audit/mainnet/token claims.

## API contract (Phase 2 subset of §14.1)

Objects, offers (+quote/withdraw), demands (create/get/match record),
rights (create/get/assign/authorize/revoke), agents (create/get/policy/
authorize/revoke), orders (+payment/receipt), proofs (record/get),
fulfillments, disputes (create on fulfillment/order), bounties
(create/list/claim/submit minimal records over economics-shaped fields).
Full routes are implemented in `services/reality/server.go`.

## Acceptance criteria (Phase 2)

MVP user story (§19) demonstrable against MemStore/FileStore with a fake or
local chain adapter: register object → publish signed fixed-price offer →
agent discovers → policy check → order → manual payment verified → delivery →
PoF → PER ACTIVE → receipt. All §21.5 test areas covered by Go tests.
Expansion phases (demand engine internals, full PoUC, graph service, mobile)
explicitly deferred to §21.6.
