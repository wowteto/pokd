# Node Project Schema

Version: draft 1.0. On-chain record: `x/nodecapital` `ProjectRecord`.
Documents live off-chain; the chain stores hashes and index fields.

## 1. ProjectRecord fields

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `project_id` | string | yes | Unique project identifier |
| `operator_did` | DID | yes | Accountable operator |
| `node_id` | string | optional | Related registered node, if any |
| `node_type` | enum | yes | mobile / home / validator / edge |
| `title_hash` | 32 bytes | yes | Project title/document hash |
| `equipment_hash` | 32 bytes | yes | Equipment list hash |
| `budget_amount` | int64 | yes | Total project budget (minor units) |
| `currency` | string | yes | ISO currency code of amounts |
| `use_of_funds_hash` | 32 bytes | yes | Where money/equipment goes |
| `operations_plan_hash` | 32 bytes | yes | Build + operate plan |
| `service_capacity_hash` | 32 bytes | yes | Declared service capacity |
| `customer_proof_hash` | 32 bytes | yes | Demand/order evidence (may state "none yet" explicitly in the document) |
| `operating_cost_hash` | 32 bytes | yes | Recurring cost estimate |
| `risk_disclosure_hash` | 32 bytes | yes | Risks incl. possible total loss |
| `exit_terms_hash` | 32 bytes | yes | Exit/termination/refund terms |
| `support_types` | []string | yes | Subset of A/B/C/D (letters with optional labels) |
| `legal_review_hash` | 32 bytes | C/D only | Counsel review reference; empty forbids C/D |
| `status` | enum | — | published / suspended / closed |
| `created_at` | unix | — | Publication time |

## 2. Validation rules (enforced on-chain)

1. All disclosure hashes must be present and 32 bytes.
2. `budget_amount > 0`, currency non-empty.
3. Support types C or D require `legal_review_hash` (32 bytes). Without it the
   project is rejected — this is a gate, not a suggestion.
4. The signer must control `operator_did` (identity registry).
5. A published project cannot be edited in place; corrections require closing
   and republishing (history stays auditable).

## 3. SupportIntentRecord

| Field | Meaning |
| --- | --- |
| `intent_id` | Unique intent id |
| `project_id` | Target project |
| `supporter_did` | Supporter identity |
| `support_type` | A / B / C / D |
| `amount` | Intended amount (minor units) or equipment value |
| `currency` | Currency code |
| `status` | recorded (MVP terminal state for intents) |
| `terms_hash` | Off-chain agreement hash |

Intents record intent and terms references. They do not move money, create
tokens, or create yield claims by themselves.

## 4. NodeRecord (registry companion)

`node_id`, `operator_did`, `node_type`, `status` (active/suspended/exited),
`services[]` (declared capability strings), `region` (coarse code), controller
address, registration height. Capability claims are operator assertions;
performance records provide measured evidence (see API spec).

## 5. Privacy

No personal data, bank details or contract contents on-chain — hashes only.
Project documents are shared by the operator under their own responsibility.
