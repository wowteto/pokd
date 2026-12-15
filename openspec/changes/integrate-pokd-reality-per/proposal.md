# Proposal: Integrate POKD Reality + PER

## Why

POKD already ships a tokenless Cosmos L1 with PER commitments (`x/rights`),
signed mobile verification (`x/verification`), funded-budget economics
(`x/economics`) and evidence-based settlement (`x/settlement`), but it has no
application layer for a *reality network*: registering media/event references,
verifying real-world claims with proof-of-contribution (PoUC), running funded
bounties, and letting agents transact against those records. This change adds
that application layer **without rebuilding the chain**, and it first proves —
with evidence, not assumptions — what the chain can and cannot do (Phase Zero).

Milestone: Reality + PER integration, extending `pokd-3-per-economy` and
`per-core` (see `ROADMAP.md`). Phase Zero evidence lives in
`openspec/handoff/` (chain audit, EVM compatibility report, RPC capability
matrix, module map, risk register, deployment readiness).

## Phase Zero verdict (binding)

**EVM Profile D.** The chain has no EVM at any layer: no EVM dependencies in
`chain/go.mod`, no EVM module in `chain/app/app.go`, and runtime probes show no
Ethereum JSON-RPC namespace (`eth_chainId` → `-32601 Method not found`; ports
8545/8546/1317 refused). Therefore this change deploys **no contracts**.
Reality state lives in a new off-chain application service (PostgreSQL,
repository interface, SQLite dev profile) and anchors commitments/proofs into
the existing Cosmos modules. Records not yet anchored are labelled
`off-chain / non-final`. An optional minimal-EVM sidecar may be proposed
separately; it is not implemented here.

## What Changes

- New off-chain **Reality service**: registry of media/event references
  (hashes + content URIs only), reality graph index, PoUC evidence bundles,
  bounty lifecycle — backed by PostgreSQL behind a repository interface.
- **Chain integration layer**: typed client that anchors reality commitments
  via existing `x/rights` PER messages, submits/collects PoUC attestations via
  `x/verification`, funds bounties via `x/economics` budgets, and binds payout
  evidence via `x/settlement`. No chain fork, no new consensus software.
- **Indexer**: CometBFT Tx-event consumer projecting anchored chain state into
  the service DB (rebuildable projection; chain remains source of truth).
- **PER profiles for reality assets** in the existing `per/` library
  (definitions stay off-chain; only hashes/ids on-chain).
- **Reality dApp**: registry/graph/bounty/PoUC views extending
  `apps/wallet-explorer` patterns and the TypeScript SDK.
- **Agent commerce**: agent identities/delegated limits reusing `x/agent` +
  `x/identity`, with spend limits enforced on-chain before any off-chain step.
- Explicit labelling rules: a hash never proves truth of media/events; a
  settlement record never proves an off-chain payment occurred.

## Capabilities

### New Capabilities

- `chain-integration` — Reality service ↔ existing Cosmos modules (anchor,
  attest, budget, settle), idempotent retries, height/tx references.
- `per-core` — reality PER profiles in `per/` (canonical CBOR, content ids,
  lifecycle states) consumed by `x/rights`.
- `per-contract` — Profile D contract boundary: no on-chain contracts; the
  "contract" surface is PER app interfaces + signed off-chain attestations,
  with finality labelling and the optional future EVM sidecar process.
- `reality-registry` — media/event reference registration, content URIs,
  rights-holder refs, revocation/supersession.
- `reality-graph` — off-chain graph index over reality references and PER
  composition edges; traversal reads never hit chain queries.
- `pouc-verification` — proof-of-contribution evidence bundles built on
  `x/verification` signed attestations + quorum + dispute window.
- `reality-bounty` — funded bounties on `x/economics` budgets/service tasks;
  no rewards without funded budgets or valid proofs.
- `agent-commerce` — agent mandates/limits via `x/agent`/`x/identity`;
  machine-to-machine requests against registry/bounty APIs.
- `settlement` — payout evidence binding via `x/settlement` + adapters;
  evidence, not custody; replay-protected consumption.
- `identity` — DID/issuer/party identity for publishers, verifiers, sponsors
  and agents (`x/identity` + verifier PoP keys).
- `api` — versioned HTTP API of the Reality service (auth levels, errors,
  pagination, idempotency keys).
- `dapp` — browser Reality dApp (registry, graph, bounty, PoUC evidence,
  wallet PER portfolio) on the TS SDK; no secret custody by the dApp.
- `security` — labelling, key handling, rate limits, replay protection and
  honest-claims rules for the whole integration.

### Modified Capabilities

None. The repository has no canonical `openspec/specs/` yet (previous changes
were never archived/synced), so every capability above is introduced by this
change's delta specs. Existing modules are *used*, not re-specified.

## Out of Scope

- Any Solidity/EVM contract deployment (Profile D); any EVM sidecar build.
- Native token, staking, mining, token-based governance or consensus changes.
- Mobile CometBFT voting power.
- Custody of user funds; PER-M market transfers and regulated profiles
  (remain disabled pending legal review, gates L2–L4).
- Storing raw media, PII, trajectories or private agreements on-chain.
- GP for invitations, idle presence, empty GPU or fabricated contributions.
- Automatic conversion between PER-Core records and regulated instruments.

## Impact

- New code: `services/reality/` (service, indexer, repository, migrations),
  additions to `per/types` profiles, TS SDK Reality helpers, dApp pages.
- Existing code: read/use only, except optionally an `x/identity` query
  service (gap G1) if the dApp needs it — decided in design.
- Dependencies: PostgreSQL driver (new, service-side only); no chain deps change.
- Isolation: work happens on branch `feat/integrate-pokd-reality-per` in a
  separate worktree; the running public testnet and `main` are untouched.
