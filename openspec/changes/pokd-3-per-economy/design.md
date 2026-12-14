# Design: pokd-3-per-economy

## Audit (Step 1 summary)

Existing: Cosmos SDK/CometBFT tokenless chain; `x/authority` runtime validator
updates; `x/identity` (genesis + runtime registration); `per/` library +
`x/rights` (issue/activate/exercise/approve/revoke/transfer/delegate/suspend/
resume/settle/compose); `x/verification` (PoMV); `x/sponsorship` + feegrant;
`x/settlement` + adapter interface/mock; `x/economics` (budgets, GP, proofs,
tasks, rewards, badges, reputation); `x/agent`; `x/governance`;
`x/nodecapital` (nodes/projects/orders/revenue/performance). Gaps for 3.0:
rights classification, portfolio-by-holder query, eligibility engine, explicit
tax in waterfall, PER-M market gate. All addressed additively here.

## Classification enforcement points

| Class | Library validation | Chain enforcement |
| --- | --- | --- |
| PER-N | core profile; no financial categories | — |
| PER-S | contract profile; service/reward/payment categories | Budget + acceptance + settlement (economics) |
| PER-P | contract or regulated; not governance | Project legal gate for C/D; backer bps gate |
| PER-G | core + governance category | Body membership (governance module) |
| PER-M | regulated; not freely transferable | Transfers rejected (`ErrUnsupported`) until legal activation |

## Migration

See docs/architecture/POKD_3_MIGRATION_PLAN.md. No state migration required:
new fields default to zero values reproducing prior behavior.

## Acceptance

docs/testing/PER_ECONOMY_ACCEPTANCE_TESTS.md (T3-01…T3-15). Live-network items
depend on the B-02 regression fix tracked in docs/audit blockers.
