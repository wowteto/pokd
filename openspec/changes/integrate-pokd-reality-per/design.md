# Design: Integrate POKD Reality + PER

## Context

Phase Zero (`openspec/handoff/`) proved: Cosmos SDK v0.55.2 + CometBFT v0.40.1
chain, 14 wired modules, **no EVM anywhere** (Profile D), no SQL layer in the
repo, and a single-host testnet beta running from the original workspace.
Constraints from `openspec/config.yaml` and the Reality spec apply unchanged:
extend never rebuild; no token/staking/mobile-BFT; no PII or raw media
on-chain; no rewards without funded budgets; no invented audits/claims.

## Goals / Non-Goals

Goals: (1) reality registry + graph + PoUC + bounty usable end-to-end against
the existing chain; (2) every anchored record traceable to a chain height/tx;
(3) honest finality labelling (`anchored` vs `off-chain / non-final`);
(4) local dev fully isolated from the original testnet processes.

Non-goals: contracts/EVM (Profile D), chain upgrades, custody, regulated
profiles, hosted DB dependencies for MVP.

## Architecture

```
 clients (web dApp / Android / agents)
        │  HTTPS (TS SDK / gateway patterns)
        ▼
 ┌──────────────────────────── Reality service (NEW, off-chain) ───────────────────────────┐
 │ registry · graph index · PoUC bundles · bounty workflow · API · labelling                │
 │ storage: PostgreSQL via repository interface (SQLite dev profile, migrations = plain SQL)│
 └───────────────▲───────────────────────────────────────▲───────────────────────────────────┘
        indexer  │ (CometBFT Tx events, rebuildable)     │ Msg/query client (anchor/attest)
 ┌───────────────┴───────────────────────────────────────┴───────────────────────────────────┐
 │ POKD chain (UNCHANGED): x/rights · x/verification · x/economics · x/settlement ·           │
 │ x/identity · x/agent · x/governance · x/authority · bank/auth/feegrant/sponsorship/consensus│
 └───────────────────────────────────────────────────────────────────────────────────────────┘
        │ external evidence only
        ▼
 PSP webhooks / external EVM receipts (services/settlement-adapters) — evidence, never custody
```

Key decisions:

1. **Profile D boundary.** No contracts. The "per-contract" surface is the PER
   application interface (`x/rights` lifecycle + commitments) plus signed
   off-chain attestations from the service. Optional EVM sidecar = future
   separate proposal.
2. **Chain is source of commitment truth.** Service DB is a projection built by
   the indexer + service writes; any row can be rebuilt from chain state +
   service event log. Anchored rows carry `chain_height`, `tx_hash`, `rights_id`.
3. **PER definitions off-chain, hashes on-chain** (existing `per/` canonical
   CBOR; chain re-hashes). Reality profiles (media reference, event claim,
   bounty claim, licence) are new profile types in `per/types`, validated there.
4. **PoUC = application profile over `x/verification`.** Verifiers sign
   canonical attestation bytes (result hash over evidence bundle); quorum →
   PoMV record; dispute window before bounty payout eligibility. Mobile
   devices attest only — never validators.
5. **Money safety inherits existing modules.** Bounties draw only on funded
   `x/economics` budgets; payouts bind via `x/settlement` consumption registry
   (single-use); GP rules unchanged (no invite/idle rewards).
6. **Storage**: PostgreSQL production profile; repository interface + plain-SQL
   migrations; SQLite/in-memory dev profile with identical semantics
   (D1-compatible MVP: portable SQL subset only).
7. **Isolation**: Reality devnet/service/gateway/web use dedicated homes and
   ports (nodes 27657+, gateway 8180, service 8090, web 5174) inside this
   worktree. Original testnet PIDs/ports (26657/8080/5173) are never touched.

## Data flow (register → verify → bounty → settle)

1. Publisher registers a media/event reference (content hash + URI) in the
   service; service encodes a PER definition, anchors via `MsgIssueRight`,
   stores the returned `rights_id` → record becomes `anchored`.
2. Verification task created (`MsgCreateTask`); verifiers submit signed
   attestations; quorum finalizes a PoMV record; disputes may open.
3. Sponsor funds a budget (`x/economics`); bounty defined as service task;
   completion evaluated against the PoUC record; reward issued once.
4. Payout evidence bound via `x/settlement` (adapter kinds unchanged);
   settlement id linked back to the PER (`MsgSettleRight` / reward link).
   UI copy: "payment evidence recorded" — never "payment guaranteed".

## Security

Residual risks and mitigations are tracked in
`openspec/handoff/integration-risk-register.md` (R-01…R-12). Threat-model
mapping highlights:

- **Forged anchoring (R-08/R-12):** service keys sign only `off-chain`
  statements; anchored state requires chain account signatures and verifier
  Ed25519 attestations with nonce/height replay checks in `x/verification`.
- **Privacy (R-03):** schema forbids raw media/PII columns; chain writes carry
  hashes/DIDs only; API rejects payloads matching forbidden field patterns.
- **Fund-flow fraud (R-04/R-10):** funded-budget-only rewards, single-use
  proofs/settlements, evaluator separation — all inherited from
  `x/economics`/`x/settlement` Round-3 hardening; service adds idempotency
  keys so retries cannot double-pay.
- **Source-of-truth drift (R-05):** indexer rebuild tool + reconciliation
  endpoint comparing service rows to chain queries (`x/rights` by holder/id).
- **Unauthenticated abuse:** API rate limits, optional gateway token pattern
  reused; mutating endpoints require DID-bound signatures or agent mandates
  with on-chain limits.
- **Honest claims (R-02):** finality labels are part of the data model
  (`finality: anchored|off_chain_nonfinal`) and rendered verbatim by the dApp.

## Alternatives considered

- **Deploy Solidity to an external EVM and bridge claims** — rejected:
  contradicts "extend the existing chain", adds bridge custody/trust, and
  Profile D forbids pretending POKD itself is EVM.
- **New Cosmos modules for registry/graph** — rejected for MVP: graph traversal
  and media workflows are application concerns; chain modules would freeze an
  unproven data model into consensus state. Existing modules suffice as anchors.
- **Hosted DB (D1) as MVP requirement** — rejected: adds vendor dependency;
  repository interface keeps D1-portable SQL as a future deployment option.

## Open questions (decided during implementation, recorded in tasks)

- Whether the dApp needs an `x/identity` query service (gap G1) or resolves
  parties via the service DB + gateway portfolio endpoints.
- Exact dev-port assignments and a one-command local Reality stack script.
