# POKD Node Capital Economy

Version: draft 1.0. Status: implements the MVP in `x/nodecapital` (devnet).

## 1. Purpose

POKD Node Capital Economy lets people build, operate, support and use real node
infrastructure — without selling a token, selling node "seats", or promising
returns. Revenue comes from real customers paying for real services.

Core rule: **POKD does not sell yield promises. It records real infrastructure,
real orders, real work and real settlement.**

## 2. Inherited architecture (unchanged)

- Sovereign L1 on Cosmos SDK + CometBFT; CometBFT keeps finality.
- No speculative native token. `upokd` is a non-transferable accounting unit.
- Mobile nodes verify (PoMV); they never hold consensus power without a formal,
  reviewed protocol change.
- PER represents economic rights; Goodness Points are non-financial recognition;
  Contribution Proofs are evidence, not assets.
- External payment stays with authorized providers; POKD does not custody funds
  in the MVP.
- Pluralistic governance has no token voting.

## 3. Four participant types

| Type | Typical operator | Equipment & running cost | Services provided | Admission | Quality metrics | Income source | Main risks | Exit |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Mobile Node** | Ordinary phone user | Phone + data/battery; near-zero marginal cost | Header checks, proof verification, attestation tasks | Android app, registered verifier key | Accuracy, task completion, disputes | Verification service contracts (economics budgets) | Emulator/sybil, key compromise | Uninstall / key revocation |
| **Home Node** | FHH/small operator | Mini-PC or home server, household power/broadband | RPC/API relay, light verification, local services | Registered node + capability record | Uptime, latency, completion | RPC subscriptions, relay service orders | ISP outage, hardware failure | Decommission, node status update |
| **Validator Node** | Professional/institutional team | Dedicated server, redundancy, monitoring, HSM keys | CometBFT consensus (proposal/vote) | Governance admission via `x/authority` | Uptime, signing correctness, incident handling | Infrastructure service contracts (no block rewards) | Key compromise, collusion, legal accountability | Governance removal / voluntary exit |
| **Edge Node** | GPU/storage operator | GPU/server/storage + bandwidth | Compute, storage, data availability, inference-adjacent services | Registered node + capacity record | Latency, completion, cost efficiency | Compute/storage service orders | Hardware cost, demand volatility | Capacity sale/decommission |

Nodes are **not** one revenue model. A mobile verifier, a home RPC operator and a
GPU edge operator have different costs, services, risks and buyers. The registry
records them separately; the marketplace matches orders to capabilities.

Commercial ranking (performance marketplace) never influences CometBFT voting
power. Validator admission remains governance-only via `x/authority`.

## 4. Revenue chain (traceability requirement)

Every unit of revenue must trace:

```text
Customer → Order → Budget → Task → Contribution Proof → Acceptance
         → Revenue Record → PER Right → External Settlement
```

- **Customer** signs a service contract off-chain.
- **Budget** is registered in `x/economics` against external funding evidence.
- **Order/Task** binds customer demand to a registered node.
- **Contribution Proof** evidences the work (`x/economics`, may reference PoMV).
- **Acceptance** is recorded by the customer or an authorized evaluator.
- **Revenue Record** (`x/nodecapital`) books gross revenue, costs, reserve and
  distributable result. It is a ledger entry, **not** custody of money.
- **PER Right** (service reward right) represents the contractual claim.
- **External Settlement** (`x/settlement`) confirms real payment by an authorized
  provider; only then is revenue marked settled.

No real funding source ⇒ no cash payment promise, no reward issuance.

## 5. Revenue model (summary)

```text
Distributable = Gross Revenue − Operating Cost − Reserve
Operator Share / Backer Share = Distributable × contract bps (per agreement)
```

Rules: no default split ratio; losses are borne by the operator (distributable
floor is zero, never a negative payout); unsettled revenue is never distributed
early; backer shares exist only for legally reviewed projects. Full model:
[NODE_REVENUE_MODEL.md](NODE_REVENUE_MODEL.md).

## 6. Marketplace (summary)

Open project disclosure for node builds, equipment, capacity expansion, storage/
bandwidth services and validator operations. Disclosure is public; **investment,
fundraising and custody are not open** until legal review per jurisdiction.
Support types A (donation) and B (lease/procurement) are recordable now; C
(revenue-share operations) and D (loans/equity/yield rights) require a legal
review hash and remain gated. See [NODE_CAPITAL_MARKETPLACE.md](NODE_CAPITAL_MARKETPLACE.md)
and [NODE_PROJECT_SCHEMA.md](NODE_PROJECT_SCHEMA.md).

## 7. Anti-Ponzi rules (binding)

1. No paying earlier participants with later joiners' funds.
2. No cash rewards without a funding source.
3. No promised APR, daily yield or guaranteed payback.
4. Referral counts never determine cash income.
5. No sale of guaranteed-yield node seats.
6. Goodness Points: non-withdrawable, non-transferable, non-convertible.
7. Contribution Proofs are not financial assets.
8. No fabricated orders or revenue.
9. No circular related-party transactions to fake income; related-party trades
   must be disclosed.
10. Operators bear real operating risk.
11. Backers must acknowledge possible total loss (project risk disclosure).
12. Unsettled revenue is never pre-distributed as profit.

Enforcement and monitoring: [NODE_ECONOMIC_SECURITY.md](NODE_ECONOMIC_SECURITY.md).

## 8. Cold start (single developer, limited funds)

| Stage | Goal | Explicitly not doing |
| --- | --- | --- |
| M0 Design & audit | This specification set + OpenSpec | Buying servers, opening investment |
| M1 Local devnet | Node registry, capability records, proofs, orders, virtual ledger tests | Real money movement |
| M2 Real-service MVP | One real service scenario, one real buyer, real order, recorded costs/revenue/acceptance | Platform-wide fundraising |
| M3 Operator marketplace | Home/validator/edge nodes, quality ranking, order matching | Consensus-power markets |
| M4 Reviewed capital pilots | Per-jurisdiction legal review; start with equipment leasing/service procurement | Global passive-yield public offering |

## 9. Module map (MVP)

```text
x/nodecapital
  NodeRecord · ProjectRecord · SupportIntentRecord · OrderRecord
  RevenueRecord · PerformanceRecord
        │
        ├── reads x/economics (budget funded? proof exists?)
        ├── reads x/settlement (provider-confirmed?)
        └── reads x/identity (operator/customer/supporter controllers)
services/settlement-adapters
  SettlementAdapter interface + mock adapter (off-chain execution)
```

## 10. Non-goals

Token issuance, node-seat sales, yield products, fund custody, exchange/lending
services, and any claim of regulatory approval. Legal classification is per
jurisdiction and per arrangement; PER metadata records it, technology does not
decide it.
