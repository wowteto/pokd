# PER Rights Object Schema (v2.0)

Canonical CBOR (deterministic, RFC 8949 core). `rights_id = SHA-256("per/rights/v1" || cbor)`.
All v2 fields are optional (`omitempty`) so v1 definitions encode byte-identically.

| Field | Type | Req | Notes |
| --- | --- | --- | --- |
| protocol | string | yes | `per/1` |
| schema_version | string | v2 | `2.0` when present; absent = 1.0 |
| issuer | DID | yes | Must control signing key at issuance |
| holder | {kind, value} | yes | DID / commitment / predicate |
| classification | enum | v2 | PER-N / PER-S / PER-P / PER-G / PER-M |
| category | enum | yes | See PER_SPEC categories |
| profile | enum | yes | core / contract / regulated |
| project_id | string | PER-P | Links to nodecapital project |
| entitlement_type | string | v2 | e.g. `service_payment`, `lease`, `revenue_share`, `credential` |
| eligibility_policy | string/hash | v2 | Reference to eligibility rules |
| issuance_policy | string/hash | v2 | Issuance constraints reference |
| supply_policy | string/hash | v2 | Divisibility/supply constraints |
| evidence | []EvidenceRef | no | Content hashes |
| conditions | []Condition | no | Machine-checkable predicates |
| permissions | []Permission | yes | exercise/transfer/delegate/revoke/view |
| effective_from / expires_at | int64 unix | yes/no | 0/nil = no expiry |
| transferability | enum | yes | non_transferable / issuer_approved / free_with_policy |
| delegation | enum | yes | none / scoped / full |
| exercise_policy | string/hash | v2 | Exercise constraints reference |
| revocation | policy | yes | Revokers, unilateral, dispute window |
| jurisdiction | {country, subdivision, legal_basis_ref} | yes | Issuer jurisdiction |
| legal_classification | string | v2 | Counsel classification text/reference |
| legal_document | {hash, media_type, uri, confidentiality} | yes | Off-chain contract |
| funding_source | string | PER-S/PER-P | Budget id or external funding reference |
| payment_formula | hash | PER-S/PER-P | Calculation formula document hash |
| settlement | requirements | contract+ | Provider class, currency, confirmation |
| approvals | []ApprovalRule | no | m-of-n |
| dispute_resolution | string | v2 | Forum/process reference |
| extensions | map | no | Namespaced extras only |
| metadata_commitment | hash | v2 | Commitment to metadata bundle |

Validation (chain + library): profile/category/classification consistency;
PER-M ⇒ regulated profile and transferability ≠ free_with_policy (in-library);
chain additionally rejects PER-M transfers while marketplace is disabled.
Divisible rights: only via multiple rights under one project (distinct ids);
there is no fungible balance.
