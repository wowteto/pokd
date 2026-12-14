# Design: node-capital-economy

## 1. Repository audit

| Area | State before this change |
| --- | --- |
| Chain modules | authority, identity, rights, verification, sponsorship, settlement, economics, agent, governance (+feegrant) |
| PER | `per/` library + `x/rights` (issue/activate/exercise/approve/revoke/compose) |
| Node economics | budgets, goodness, proofs, service tasks, rewards (settlement-gated) |
| Settlement | providers, requests, confirmation/failure/dispute/reconcile |
| Mobile verification | chain-side protocol complete; Android client blocked (no SDK/device) |
| Missing | node registry, project registry, orders, revenue ledger, performance, adapter interface |

## 2. Module dependency graph

```text
pokdd app
├── consensus params, auth, bank (send-restricted upokd), feegrant
├── x/authority ── caller: x/governance (passed proposals)
├── x/identity ── used by rights, economics, agent, nodecapital (controllers)
├── x/rights ── PER registry (definitions off-chain)
├── x/verification ── PoMV records (proof source, kind=pomv)
├── x/sponsorship ── feegrant allowances + quota accounting
├── x/settlement ── providers + confirmation evidence
│      ▲ used by x/economics (settled check) and x/nodecapital
├── x/economics ── budgets, proofs, tasks, rewards
│      ▲ used by x/nodecapital (funded budget? proof exists?)
├── x/agent ── delegations/audit (independent)
├── x/governance ── bodies/members/proposals → executes into x/authority
└── x/nodecapital ── nodes, projects, orders, revenue, performance
        reads: identity (controller), economics (budget/proof),
               settlement (status)
services/settlement-adapters (separate Go module)
        SettlementAdapter interface + MockAdapter ── used off-chain by providers
```

No module reads another module's store directly; keepers expose interfaces.

## 3. Funds/data flow

```text
Customer ──contract(off-chain)──► Provider ──money──► Payee
    │                                ▲ confirmation tx (provider signer)
    ▼                                │
Order (x/nodecapital) ──► Budget (x/economics) ──► Node delivers
    ▲                                                     │
    └──────────── Contribution Proof ◄────────────────────┘
Node completes → Customer accepts → RevenueRecord booked
    → PER service reward right (terms off-chain, id on-chain via economics)
    → Settlement confirmed → Revenue settled
```

## 4. On-chain state model (`x/nodecapital`)

| Record | Key fields | Notes |
| --- | --- | --- |
| NodeRecord | node_id, operator_did, node_type, status, services[], region | mobile/home/validator/edge |
| ProjectRecord | project_id, operator_did, disclosure hashes, budget, support_types, legal_review_hash, status | C/D gated |
| SupportIntentRecord | intent_id, project_id, supporter_did, type, amount, currency, terms_hash | intent only, no custody |
| OrderRecord | order_id, customer_did, node_id, budget_id, amount, state, proof_id | funded-budget check |
| RevenueRecord | revenue_id, order_id, gross, cost, reserve, distributable, operator/backer shares+bps, settlement_id, state | ledger, not custody |
| PerformanceRecord | node_id, bps metrics, latency, disputes | authority-recorded |

## 5. Threat model (summary)

Full table: NODE_CAPITAL_THREAT_MODEL.md. Highest residual risks: fake projects
(NC1), circular trading (NC2), sybil performance inflation (NC6), exit scams
(NC9). Mitigations are disclosure, traceability, authority-recorded metrics and
settlement gating; business risk remains with operators/supporters (disclosed).

## 6. Test plan

- Unit: node registration authorization; node-type validation.
- Unit: project disclosure completeness; C/D legal gate.
- Unit: support intent supporter binding; C/D gate.
- Unit: order creation requires active node + funded budget (economics mock).
- Unit: completion requires existing proof for the operator DID.
- Unit: revenue math (profit split, loss floor at zero, bps sum ≤ 10000,
  backer bps requires legal review).
- Unit: settlement gating (pending settlement cannot settle revenue; settled can).
- Unit: performance ranges; authority-only updates.
- Unit: exited node cannot accept orders.
- Regression: full chain test suite + localnet acceptance.

## 7. Alternatives considered

- Extend `x/economics` with node records: rejected — economics owns budgets/
  proofs/rewards; node capital is a distinct registry/order concern and would
  bloat the module.
- One generic "asset" record for all rights: rejected — conflates service claims
  with revenue shares (legal risk).
- Custodial project funding inside the chain: rejected — out of scope and
  regulatory-heavy; intents only.
