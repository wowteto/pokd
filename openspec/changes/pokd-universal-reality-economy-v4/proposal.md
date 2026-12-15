# Proposal: POKD Universal Reality Economy v4

## Why

POKD has verifiable state infrastructure (PER commitments, signed verification,
funded-budget economics, evidence settlement) but no economic application
layer where reality resources can be represented, explicitly priced, licensed
through PER, discovered by AI agents, purchased over real payment rails, and
verified on delivery. V4 adds that layer as an integration over the existing
chain — never a rewrite — following a zero-capital-first path to the first
genuine paid loop.

Milestone: POKD AI Network v4.0, Phase 0–2 (audit → OpenSpec → MVP architecture
per master spec §19.3/§21). Phase Zero evidence: `openspec/handoff/` (7 reports,
incl. `database-and-api-map.md`). This change supersedes the planning scope of
`integrate-pokd-reality-per` for capability naming; that change's Profile D
verdict remains binding input.

## Phase Zero verdict (binding, re-confirmed for v4)

**EVM Profile D.** No EVM exists on POKD (dependency, module and runtime-probe
evidence in `openspec/handoff/evm-compatibility-report.md`). §13.3 contract
modules deploy **only after the EVM gate passes** — it has not, so v4 Phase 2
implements the same logical modules as off-chain service components plus PER
interface anchoring. No Solidity is written. The §13.2 chain-adapter interface
is implemented over Cosmos RPC with EVM-named methods returning explicit
not-supported errors (documented deviation, not silent fakery).

## What Changes (Phase 2 MVP scope, §21.4)

- **Chain adapter** (`services/reality/chain.go`): Cosmos RPC adapter for
  chain-id/height/tx broadcast/receipts/logs-equivalent queries; EVM methods
  (`getCode`, `call`, `estimateGas`) return `ErrEVMNotSupported`.
- **Reality Object registry (RO-1)**: object registration/versioning with
  taxonomy (A–I categories + primary type), provenance, privacy class,
  lifecycle states; synthetic always labelled; hashes/references only.
- **Offer registry (ROFFER-1)**: separate offer entities, FIXED and PER_UNIT
  pricing in MVP, billing unit mandatory, signed offer versions (Ed25519),
  withdraw, quote records.
- **Basic PER rights**: service rights records aligned to PER lifecycle subset
  (create/assign/authorize/revoke), anchored via `x/rights` when a chain
  client is configured; activation requires authority + payment + fulfillment
  conditions (§5.3) — never payment alone.
- **Agent discovery + spending policy**: search/inspect endpoints; agent
  policy (single-payment/daily limits, currencies, categories) enforced on
  order creation; agents cannot raise own limits.
- **One payment adapter**: manual/HMAC webhook adapter reusing
  `services/settlement-adapters` verification for provider-status enforcement;
  x402-compatible interface shape (§8.1) without claiming x402 certification.
- **Proof of Fulfillment**: fulfillment records per fulfillment model
  (AUTOMATIC, BUYER_ACKNOWLEDGED, INDEPENDENTLY_VERIFIED, MILESTONE,
  USAGE_METERED), seller attestation + buyer/verifier acknowledgment.
- **Minimal marketplace**: read API + simple server-rendered listing page;
  no fabricated market data, asking price never labelled market value.
- **Indexer** with checkpoints and reorganization rollback over chain events.

## Capabilities (all new in this change)

`reality-object`, `reality-taxonomy`, `reality-provenance`, `reality-offer`,
`pricing`, `ai-demand` (demand object + matching surface; engine expansion is
post-MVP), `per-rights`, `agent-commerce`, `payment-adapters`, `pouc`
(proof records incl. PoUC-Pricing scope limits), `proof-of-fulfillment`,
`reality-graph`, `bounty`, `marketplace`, `privacy`, `security`,
`chain-integration`.

## Out of Scope (Phase 2)

- Contract deployment of any kind; EVM sidecar implementation.
- AI Demand matching engine internals beyond demand objects/match records
  (§21.6 expansion), full PoUC reputation system, mobile contributor app.
- AUCTION/SUBSCRIPTION/dynamic pricing (§3.2 later versions).
- Token issuance, staking, mobile BFT power, fund custody, regulated profiles.
- GP/rewards for invitations, idle presence, empty compute, fabricated work.

## Impact

- New: `services/reality/` (service, stores, migrations, tests, README),
  demo marketplace page served by the service.
- Reused unchanged: `per/` library, `services/settlement-adapters`,
  chain modules via RPC, `sdk/typescript` networks pattern.
- No chain code, proto, or genesis changes in Phase 2.
