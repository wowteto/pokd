# Node Capital Threat Model

Version: draft 1.0. Extends [THREAT_MODEL.md](THREAT_MODEL.md).

## 1. Threats

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| NC1 | Fake node/project (no real equipment) | Operator registers node | Supporters fund a ghost project | Customer proof missing, performance mismatch | Disclosure hashes, performance records, customer acceptance before revenue | Medium | Project without customer proof cannot record revenue |
| NC2 | Fabricated orders / circular trading | Related parties collude | Fake revenue, fake distributable profit | Timing/volume anomalies, related-party disclosure review | Traceability chain (order→proof→acceptance), monitoring, audits | Medium-high | Related-party indicators in tests/fixtures |
| NC3 | Double settlement | Replay/race on payment | Payee paid twice | Settlement id uniqueness, state machine | Deterministic ids, terminal settled state, single link per revenue | Low | Duplicate settlement test |
| NC4 | Provider confirmation forgery | Compromised provider key | Marked settled without payment | Reconciliation mismatch | Provider signer authorization, confirmation hash, reconciliation, disputes | Medium | Stranger confirmation must fail |
| NC5 | Yield marketing / Ponzi drift | Operator promises returns | Regulatory + fraud risk | Docs/UI review, governance complaints | Rule set, no transferable yield instrument in MVP, legal gates for C/D | Medium | C/D without legal review rejected |
| NC6 | Sybil nodes inflate performance | Many fake nodes | Unfair order matching | Attestation classes, dispute rates, identity binding | Authority-recorded metrics, DID binding, rate limits | High | Performance records are authority-only |
| NC7 | Self-reported performance inflation | Operator edits own metrics | Ranking manipulation | Cross-checks vs attestations/orders | Authority-only `UpdatePerformance` | Low-medium | Operator-signed update must fail |
| NC8 | Budget without real funding | Fake funding evidence | Unfunded rewards | Provider reconciliation, audits | Funding evidence hash + source enum, settlement gating | Medium | Reward settles only with confirmed settlement |
| NC9 | Exit scam | Operator collects support then exits | Supporter loss | Project status, exit terms | Exit terms disclosure, milestone-based off-chain releases | High (business risk) | Exited node cannot accept orders |
| NC10 | Privacy leakage in disclosures | Sensitive data in documents | Harm to individuals | Review | Hashes only on-chain; documents off-chain | Low | Genesis/chain payload review |

## 2. Economic security tests (acceptance)

- Double-payment attempt on one revenue record fails.
- Settlement confirmation by non-provider fails.
- Revenue with negative distributable books zero shares (no negative payout).
- Support type C/D without legal review hash is rejected at publish time.
- Performance update by non-authority fails.
- Reward issuance without funded budget fails (existing economics tests).
