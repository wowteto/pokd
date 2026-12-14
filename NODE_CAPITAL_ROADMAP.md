# Node Capital Roadmap

Version: draft 1.0. Milestone gates are evidence-based, not date-based.
See also [ROADMAP.md](ROADMAP.md).

## M0 — Design and audit (done in this change)

- OpenSpec change `node-capital-economy` with proposal/design/tasks/specs.
- This document set: economy, revenue model, marketplace, project schema, PER
  rights, settlement, economic security, threat model, API, roadmap.
- Existing-module audit (see OpenSpec design): 9 chain modules present; node
  capital layer was missing.

## M1 — Local devnet (implementing now)

- `x/nodecapital`: node registry, project registry, support intents,
  service orders, revenue ledger, performance records.
- Links to `x/economics` (budgets/proofs) and `x/settlement` (confirmation).
- `services/settlement-adapters`: adapter interface + mock.
- Unit tests incl. double-payment, legal-gate, negative-profit and authorization
  cases. No real money.

## M2 — Real-service MVP

- One real service scenario with one real buyer.
- Real order → proof → acceptance → revenue → PER right → external settlement.
- Recorded operating costs and outcome; publish lessons learned.
- Exit criteria: a third party can verify the full trace on-chain.

## M3 — Operator marketplace

- Onboard home, validator and edge operators (mobile already via PoMV).
- Quality ranking and order matching/bidding (commercial only).
- Node replacement and violation handling processes.

## M4 — Reviewed capital-support pilots

- Per-jurisdiction legal review completed and recorded (`legal_review_hash`).
- Start with equipment leasing / service procurement (type B).
- Revenue-share pilots (type C) only after review; no global public offering.
- Independent audit of funds flow before scaling.

## Explicit non-goals until gates pass

Token issuance tied to nodes, guaranteed-yield products, public fundraising,
custody by POKD, and consensus-power markets.
