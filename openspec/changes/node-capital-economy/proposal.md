# Proposal: node-capital-economy

## Why

POKD's node economics cover contributions and service rewards, but there is no
registry for node operators/projects, no service-order layer binding customers to
nodes, no revenue ledger, and no performance marketplace. Node Capital Economy
adds that layer on top of the existing economics/settlement/PER stack — without
tokens, custody, or yield promises.

## Audit summary (Step 1)

Existing chain modules: `authority`, `identity`, `rights`, `verification`,
`sponsorship` (+ SDK `feegrant`), `settlement`, `economics`, `agent`,
`governance`. Existing OpenSpec changes: bootstrap-pokd, minimal-devnet,
authority-runtime-updates, per-core, mobile-verification-protocol,
complete-protocol-modules.

Gaps found:

- No node registry (operator/node-type/capability records).
- No project registry with mandatory disclosure or legal gating for C/D support.
- No customer order object linking demand → node → proof → acceptance.
- No revenue ledger (gross/cost/reserve/distributable/shares).
- No performance records (authority-recorded quality metrics).
- No settlement adapter interface for off-chain providers.

Conflicts avoided: economics already owns budgets/proofs/rewards; settlement
owns provider confirmation. Node capital reuses both instead of duplicating.

## What changes

- Documents: NODE_CAPITAL_ECONOMY, NODE_REVENUE_MODEL,
  NODE_CAPITAL_MARKETPLACE, NODE_PROJECT_SCHEMA, NODE_PER_RIGHTS_SPEC,
  NODE_SETTLEMENT_SPEC, NODE_ECONOMIC_SECURITY, NODE_CAPITAL_THREAT_MODEL,
  NODE_MARKETPLACE_API, NODE_CAPITAL_ROADMAP; updates to ARCHITECTURE,
  PER_SPEC, NODE_ECONOMICS, SECURITY, THREAT_MODEL, GOVERNANCE_SPEC, ROADMAP,
  README.
- New module `x/nodecapital`: node registry, project registry, support intents,
  service orders, revenue ledger, performance records.
- `services/settlement-adapters`: `SettlementAdapter` interface + mock adapter.
- App wiring, localnet genesis parameters, unit tests.

## Milestone

NC-M1 (local devnet MVP). Out of scope: real money, public fundraising, custody,
Android client, NC-M2+ operations.

## Impact

- New: `chain/x/nodecapital`, `services/settlement-adapters`, 10 documents.
- Updated: app wiring, localnet script, root specs (additive sections).
