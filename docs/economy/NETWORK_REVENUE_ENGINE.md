# Network Revenue Engine

Version: 3.0-draft. Implements spec §6/§10. Ledger: `x/nodecapital` RevenueRecord
+ `x/economics` budgets/rewards. The chain records; providers move money.

## 1. Waterfall (per order/revenue record)

```text
Gross Revenue
− Operating Costs
− Taxes & Obligations
− Reserves (maintenance/refund/risk)
= Distributable Profit (floor 0)
→ Contractual payments (PER-S service rights first)
→ Authorized project distributions (PER-P, only if legally reviewed)
→ Remaining surplus (operator/treasury per contract)
```

No fixed percentages are baked in: operator/backer bps are per-contract inputs,
their sum must be ≤ 10000, and backer bps > 0 requires a legally reviewed
project for the node. Distributions may not exceed settled funds; revenue is
booked at acceptance but marked settled only after provider confirmation.

## 2. Per-order trace

Customer, provider node, order id, contract hash, budget id, task spec,
acceptance conditions, delivery evidence (proof id), gross, costs, taxes,
reserve, distributable, operator/backer shares, settlement id + status — all
indexed on-chain (hashes for documents).

## 3. Sources (admissible)

Enterprise verification, RPC/API subscriptions, compute/storage/bandwidth,
data validation, agent infrastructure, developer platform, research/ecosystem
contracts. Each source maps to a funded `x/economics` budget with a funding
source enum and evidence hash. No budget ⇒ no payment claim.

## 4. Treasury transparency

Protocol treasury activity (grants/sponsorship budgets) is recorded as budgets
with audit contact hashes and public queries. There is no token-denominated
treasury; funding is external and disclosed per budget.
