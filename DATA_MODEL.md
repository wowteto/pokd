# Data Model

Version: draft 0.1 (Milestone 0).

## 1. Data classes

| Class | Where | Examples | Retention |
| --- | --- | --- | --- |
| Consensus state | On-chain | Validators, power, evidence hashes | Forever (pruned by snapshots) |
| Rights state | On-chain | rights_id, state, issuer DID, category, hashes | Forever |
| Commitments | On-chain | Document hashes, evidence hashes, status list anchors | Forever |
| Public documents | Off-chain, public | Published specs, legal templates | Maintainer policy |
| Private documents | Off-chain, encrypted | Contracts, KYC, legal opinions | Issuer policy + law |
| Personal data | Off-chain only | Names, addresses, identity documents | Lawful basis, minimal |
| Mobile attestations | On-chain (public keys, hashes) | Task id, result, verifier key | Epoch summaries forever; raw attestations prunable |
| Settlement records | On-chain refs + adapter logs | Request id, status hash, confirmation hash | Forever for audit |
| Operational logs | Off-chain | Metrics, traces | 30–90 days |

## 2. On-chain store layout (Cosmos SDK KV stores)

Each module owns one store key; no cross-module store access.

```text
authority:    0x01/validator/<operator_id>   ValidatorRecord
              0x02/power/<consensus_pubkey>  uint64
              0x03/evidence/<hash>          EvidenceRecord
identity:     0x01/issuer/<did>              IssuerRecord
              0x02/agent/<did>              AgentRecord
rights:       0x01/right/<rights_id>         RightsRecord
              0x02/by_issuer/<did>/<id>      index
              0x03/by_holder/<commitment>/<id> index
              0x04/composition/<aggregate_id> CompositionRecord
evidence:     0x01/evidence/<hash>           EvidenceRecord
verification: 0x01/task/<task_id>            TaskRecord
              0x02/attestation/<task>/<key>  AttestationRecord
              0x03/epoch/<n>                EpochSummary
              0x04/dispute/<id>             DisputeRecord
sponsorship:  0x01/sponsor/<did>             SponsorRecord
              0x02/budget/<id>              BudgetRecord
              0x03/usage/<budget>/<epoch>    UsageRecord
economics:    0x01/budget/<id>               BudgetRecord
              0x02/service_task/<id>        ServiceTaskRecord
              0x03/contribution/<id>        ContributionProof
              0x04/reward/<rights_id>       RewardRecord
settlement:   0x01/request/<id>              SettlementRequest
              0x02/provider/<id>            ProviderRecord
governance:   0x01/proposal/<id>             ProposalRecord
              0x02/body/<id>                BodyRecord
              0x03/member/<did>             MemberRecord
```

Keys are length-prefixed or fixed-size to prevent prefix collisions. Values are
protobuf with explicit version fields. Indexes are derived and rebuildable.

## 3. Canonical types

- On-chain: Protobuf (deterministic field numbering, no unknown fields at the chain
  boundary).
- PER definitions: deterministic CBOR (`per/1`), hashed with SHA-256.
- Attestations: Protobuf + Ed25519 domain-separated signature.
- Documents: content-addressed by SHA-256; media type recorded; URIs are hints only.
- DIDs: W3C DID Core identifiers; document content stored off-chain, hash on-chain.

## 4. Privacy rules

1. No names, addresses, phone numbers, government IDs, bank accounts, health data, or
   raw device identifiers on-chain.
2. Holder references may be salted commitments; salts never go on-chain.
3. Jurisdiction at country level for issuers; no personal location data.
4. Selective disclosure: verifiable credentials + status lists; presentations are
   off-chain.
5. Mobile attestations: no raw fingerprints; coarse classes only; aggregation.
6. Encrypted off-chain storage with key rotation; the chain stores only references.

## 5. Integrity and availability

- Content addressing for all documents.
- Status lists for revocation, anchored on-chain.
- Evidence URIs are untrusted; clients verify hashes before use.
- Issuers are responsible for availability; the chain does not guarantee document
  retrieval.
- Backups: genesis export, state snapshots, off-chain document escrow guidance.

## 6. Genesis and migrations

- Genesis contains authority set, issuer registry, module params, and initial
  governance bodies. No balances for users.
- Module migrations are versioned; each upgrade has a migration test.
- State export/import is tested every release.

## 7. Data lifecycle

- Rights: immutable definition hash, mutable state; terminal states retained.
- Mobile raw attestations: prunable after epoch aggregation + dispute window.
- Operational data: retention documented per service.
- User data deletion: off-chain documents can be deleted by their custodian; on-chain
  hashes remain (documented in privacy notices).

## 8. Open questions

1. Encrypted-memo support for private references.
2. Status list format and hosting.
3. Whether attestation aggregation should use a Merkle tree or a zk commitment.
