# PER Portfolio & Value Discovery

Version: 3.0-draft. Implements spec §8/§9 (infrastructure stage).

## 1. Portfolio inspection (available today)

Chain queries give a holder-scoped view (see RightsByHolder query):

- rights owned (id, issuer, category, classification, project, state)
- effective/expiry, transfer policy, settlement requirements
- economics rewards: state (issued/settlement_pending/settled), amount, currency
- nodecapital revenue: gross, costs, taxes, reserve, distributable, shares
- settlement history: provider, confirmation hash, reconciliation ref
- badges + reputation + proofs for the DID (Genesis profile)

## 2. Valuation honesty rules

Never display a single fabricated "net worth". Permitted displays, always
labeled with source + timestamp:

| Field | Source | Meaning |
| --- | --- | --- |
| Face value | Rights/reward amount | Contractual nominal amount |
| Outstanding claim | Revenue/reward records unsettled | Amount awaiting settlement |
| Cash received | Confirmed settlements | Actually settled sum |
| Estimated project valuation | Project disclosures (methodology hash) | Operator-published estimate, methodology-linked |
| Secondary price | Marketplace trades (sandbox only) | Last trade price, if any |

PER-M market transfers require the `regulated` issuer profile and support both
`IssuerApproved` and `FreeWithPolicy` transfer policies (see Legal Matrix). Valuation engine inputs (cash flows,
disclosures, history, risks, timestamp, source) are carried as record fields;
no price oracle is fabricated in code.
