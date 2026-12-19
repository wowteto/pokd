# Economic Integrity & Anti-Ponzi Controls (3.0)

Version: 3.0-draft. Extends `NODE_ECONOMIC_SECURITY.md`.

## 1. Control matrix

| Abuse | Control (code) | Evidence |
| --- | --- | --- |
| New-user-funded payouts | Rewards only from funded budgets; distributable floor 0 | economics budget checks; nodecapital revenue tests |
| Unbacked payment claims | PER-S requires budget/contract refs in definition (funding_source, payment_formula) | per validation + economics issuance |
| Guaranteed returns / fixed APR | No such fields/messages; docs + governance review | code search; legal gates |
| Fake revenue / wash trading | Order→proof→acceptance trace; related-party disclosure policy | nodecapital flow tests |
| Artificial valuation / fake volume | No price oracle; PER-M restricted to policy/issuer-authorized definitions | rights permission checks |
| Referral pyramids | No referral inputs anywhere | msg schemas |
| Duplicate task rewards | Unique proof ids; task state machine; single exercise | economics/verification tests |
| Double settlement | Deterministic settlement ids; terminal settled; single link per revenue/reward | settlement + economics tests |
| Unauthorized issuance/transfer | Controller checks; policy checks; sequence replay protection | rights tests |
| Hidden liabilities | Project disclosure hashes incl. costs/risks/exit terms | nodecapital publish validation |

## 2. Audit & monitoring

Append-only on-chain records (hashes, states, actors, heights) + provider
reconciliation references. Off-chain monitoring checklist lives in
`docs/operations/TESTNET_RUNBOOK.md`. Incident reporting: suspend provider/
operator via governance emergency powers; publish post-mortems.

## 3. Residual risks

Off-chain collusion (fake acceptance) cannot be fully prevented by consensus
code; it is mitigated by traceability, audits and legal accountability of
registered operators/providers.
