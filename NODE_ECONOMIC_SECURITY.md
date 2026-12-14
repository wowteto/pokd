# Node Economic Security (Anti-Ponzi Rules)

Version: draft 1.0. Binding rules for POKD node-capital activity.

## 1. Prohibited patterns (protocol + policy)

1. Paying earlier participants with later participants' funds.
2. Cash rewards without a funding source (no budget ⇒ no issuance).
3. Promised fixed APR, daily yield, or guaranteed payback — in code, docs, UI or
   marketing.
4. Cash income determined by referral/invitation counts.
5. Selling node seats/qualifications with guaranteed returns.
6. Goodness Points that are withdrawable, transferable, or convertible into
   financial assets (no such messages exist by design).
7. Treating Contribution Proofs as financial assets.
8. Fabricated customer orders or revenue.
9. Circular related-party trading to manufacture income; related-party deals
   must be disclosed (evidence hash + off-chain disclosure).
10. Shifting operating losses onto later supporters.
11. Undisclosed risk to supporters (projects must publish risk disclosures,
    including possible total loss).
12. Pre-distributing profit from unsettled revenue.

## 2. Enforcement layers

| Layer | Mechanism |
| --- | --- |
| Protocol | Budget-gated issuance; settlement-gated finalization; unique ids (no double pay); GP has no transfer/redemption messages; revenue-share support types C/D require legal review hash |
| Accounting | Append-only records; refunds as correcting records; reconciliation references |
| Market | Performance scores are authority-recorded metrics, not self-reported profit |
| Governance | Provider authorization, issuer authorization, emergency suspension of abusive operators/providers |
| Operations | Independent audit of budgets vs. provider statements; anomaly monitoring (volume spikes, related-party loops, dispute rates) |

## 3. Monitoring indicators

- Revenue concentration from a single customer or related parties.
- Order/proof/acceptance timing anomalies (instant circular completion).
- Dispute and refund rates per operator/provider.
- Budget spend vs. provider settlement mismatches.
- Support-intent surges into C/D projects without matching legal review.

## 4. Incident response

Suspend provider/operator, freeze new issuances against the budget, open disputes
on affected settlements, and publish findings. Emergency powers follow
[GOVERNANCE_SPEC.md](GOVERNANCE_SPEC.md). Losses from provider failure are borne
per contract — the protocol never socializes them with new funds.

## 5. Honest limits

These rules reduce fraud surface; they do not make any project safe. Node
operators bear real business risk, supporters can lose everything they commit,
and legal classification remains jurisdiction-specific.
