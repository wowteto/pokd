# Node Revenue Model

Version: draft 1.0. Companion to [NODE_CAPITAL_ECONOMY.md](NODE_CAPITAL_ECONOMY.md).

## 1. Principles

- Revenue exists only when a real customer pays for a real service.
- The ledger records money movement; it does not hold money.
- Costs and losses are real: operators bear operating risk.
- Splits are contractual, never a protocol default.

## 2. Revenue sources

| Source | Buyer | Typical node types | Evidence |
| --- | --- | --- | --- |
| Enterprise RPC/API service | Enterprises, dApp teams | Home, Edge | Subscription contract + usage records |
| Data verification / compute orders | Organizations, researchers | Mobile, Edge | Order + contribution proof + acceptance |
| Storage, bandwidth, edge compute | Anyone needing capacity | Edge, Home | Service order + delivery proof |
| Network verification service contracts | Ecosystem programs | Mobile, Home | Funded budget + PoMV/contribution proofs |
| Grants (foundation/research) | Grantors | All | Grant agreement + budget registration |

## 3. Revenue accounting

Per revenue record (all amounts in the contract currency's minor units):

```text
Gross Revenue        revenue recognized from the customer order
Operating Cost       direct costs of delivering the service
Reserve              maintenance, refund and risk reserve (contract-set)
Distributable Profit max(0, Gross − Operating Cost − Reserve)
Operator Share       Distributable × operator_bps / 10000
Backer Share         Distributable × backer_bps / 10000
```

Rules:

- `operator_bps + backer_bps ≤ 10000`; the remainder stays in reserve/retained.
- If `Gross < Operating Cost + Reserve`, distributable is **zero**. The loss is
  the operator's; backers never receive a negative distribution and operators
  never receive a guaranteed top-up from new joiners.
- Backer shares are recorded only for projects with completed legal review
  (`legal_review_hash` present); otherwise `backer_bps` must be 0.
- Revenue is booked on acceptance, but **settled** only after provider
  confirmation (`x/settlement`). Profit distribution happens from settled funds
  off-chain per contract; the chain records the settlement link.

Worked example (illustrative only, no promise):

```text
Gross 10,000 · Operating Cost 6,000 · Reserve 1,000
Distributable = 3,000
operator_bps 7000 → operator share 2,100 · backer_bps 2000 → backer share 600
retained/reserve remainder 300
```

## 4. Cost categories operators must budget

Equipment depreciation, power, bandwidth, hosting, maintenance/replacement
reserve, monitoring/security, insurance where applicable, and contract/compliance
costs. Projects disclose operating costs before support is recorded
([NODE_PROJECT_SCHEMA.md](NODE_PROJECT_SCHEMA.md)).

## 5. Pricing and competition

Performance marketplace ranking (uptime, latency, accuracy, completion, security,
reliability, cost efficiency, disputes) informs order matching and bidding.
Ranking is commercial metadata: it never changes CometBFT voting power, and
bidding never admits a validator. See [NODE_MARKETPLACE_API.md](NODE_MARKETPLACE_API.md).

## 6. Anti-fraud accounting rules

- No revenue without an order, proof and acceptance (traceability chain).
- Related-party orders/revenue must be disclosed as such off-chain with an
  on-chain evidence hash; circular trading to fake income is prohibited.
- Refunds reduce gross revenue via a new correcting record; history is never
  rewritten.
- Unsettled revenue cannot be marked settled, and settled revenue cannot be
  re-settled (idempotent settlement ids).

## 7. Sustainability

Node income must cover real costs. The protocol's job is to make costs, revenue
and settlement auditable — not to subsidize operations with emissions (there are
none). Grant-funded budgets are labeled by funding source in `x/economics`.
