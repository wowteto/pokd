# Node Capital Marketplace

Version: draft 1.0. Companion to [NODE_CAPITAL_ECONOMY.md](NODE_CAPITAL_ECONOMY.md)
and [NODE_PROJECT_SCHEMA.md](NODE_PROJECT_SCHEMA.md).

## 1. What the marketplace is

An open registry of node infrastructure projects and service demand:

- Node build projects (equipment + setup + operation).
- Equipment procurement plans.
- Compute capacity expansion plans.
- Storage/bandwidth service projects.
- Validator operation plans (operations only — admission stays with governance).

Anyone may **read** published project disclosures. Reading is not investing.

## 2. What the marketplace is not (yet)

- Not a public investment offering.
- Not a fundraising platform.
- Not a custodian of supporter funds.
- Not a token or yield-product issuer.

Until a jurisdiction-specific legal review is completed and recorded, the system
supports disclosure and non-custodial support intents only.

## 3. Support types

| Type | Support | Custody by POKD | Legal gate |
| --- | --- | --- | --- |
| A | Equipment donation / free provision | None (off-chain transfer) | Record intent; donor/recipient evidence hash |
| B | Equipment lease / commercial service procurement | None (contract off-chain) | Record intent; contract hash |
| C | Operating cooperation with revenue share | None | **Legal review hash required**; jurisdiction counsel review |
| D | Loan / equity / yield right / other financing | None | **Legal review hash required**; securities/fund analysis per jurisdiction |

Support intents are records of intent and terms references. Money, equipment and
contracts move off-chain between the parties (and authorized providers). The
chain never holds supporter funds.

## 4. Project lifecycle

```text
draft → published → suspended → closed
              └──────► closed (operator or authority)
```

Publication requires complete disclosure (see schema). Suspension/closure stops
new support intents. Closed projects retain their disclosure history for audit.

## 5. Order marketplace (services, not capital)

Separately from capital projects, the performance marketplace matches service
orders to nodes by capability and quality:

- Customers publish orders (service type, budget, deadline, acceptance criteria).
- Nodes accept orders within their declared capabilities.
- Delivery requires a contribution proof; the customer accepts or disputes.
- Accepted orders produce revenue records (see [NODE_REVENUE_MODEL.md](NODE_REVENUE_MODEL.md)).

Bidding/ranking affects order matching only. It never affects consensus power.

## 6. Cold-start discipline

M1–M2 run the marketplace as a registry on devnet with virtual budgets. M3 adds
operator onboarding (Home/Validator/Edge) and quality-based matching. M4 pilots
support type B (leases/procurement) first in a reviewed jurisdiction; types C/D
follow only with specific legal clearance. There is no global public passive
investment offering in this roadmap.

## 7. Transparency requirements

Every published project discloses operator DID, equipment list and budget, use of
funds, operating plan, service capacity, customer demand evidence, operating
costs, risk disclosure, and exit/termination terms. Supporters must be able to
verify these hashes against the off-chain documents before recording intent.
