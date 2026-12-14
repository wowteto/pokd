# Node Capital Marketplace (3.0)

Version: 3.0-draft. Extends root `NODE_CAPITAL_MARKETPLACE.md` with 3.0 types.

## 1. Project types

mobile verification services · home nodes · validator nodes · edge computing ·
GPU infrastructure · storage infrastructure · RPC infrastructure · data
verification infrastructure. Type is recorded on the project (`node_type`).

## 2. Participation types (distinct, never merged)

| Type | Meaning | Gate |
| --- | --- | --- |
| A | Equipment donation | Disclosure complete |
| B | Equipment lease / service procurement | Disclosure complete |
| C | Operational partnership (incl. revenue share) | Legal review hash (project-level) |
| D | Legally reviewed project financing | Legal review hash + PER-P classification discipline |

Support intents record intent + terms hash only. No custody, no token, no
generic "investment product" abstraction over A–E.

## 3. Disclosure (per project, hash-committed)

Equipment list, capacity, operating costs, funding need, customer contracts /
demand evidence, revenue history (if any), performance history, risks,
maintenance requirements, ownership/responsibilities, exit terms. See
`NODE_PROJECT_SCHEMA.md`.

## 4. Prohibitions

No fixed APR, no guaranteed principal/returns, no referral-funded payouts in
code, docs or UI. Marketing claims are governance-reviewable incidents.
