# Mobile Verification Protocol Specification Delta

## ADDED Requirements

### Requirement: Verifier registration with proof of possession
A verifier key SHALL be registered only with an Ed25519 signature over the exact registration bytes binding DID, public key and owner account, and each key and DID SHALL be unique.

#### Scenario: Invalid proof
- **WHEN** the proof signature does not verify against the registration bytes
- **THEN** registration fails

#### Scenario: Duplicate key
- **WHEN** an already registered public key is submitted again
- **THEN** registration fails

### Requirement: Authority-gated task creation
Only the configured authority address SHALL create tasks, change verifier status, or resolve disputes.

#### Scenario: Unauthorized creation
- **WHEN** a non-authority account creates a task
- **THEN** it is rejected

### Requirement: Deterministic assignment
When no verifiers are supplied, the module SHALL select `q` distinct active verifiers ranked by `SHA-256(seed || pubkey)` where `seed` derives from the last block hash, epoch and task id, and SHALL document that the seed is validator-influenceable.

#### Scenario: Distinct assignments
- **WHEN** a task is created with quorum 2 over a pool of 4
- **THEN** exactly 2 distinct active verifiers are assigned

### Requirement: Signed attestations
An attestation SHALL be accepted only if the verifier is assigned and active, the height is within the task window, and the Ed25519 signature over the canonical attestation bytes is valid.

#### Scenario: Bad signature
- **WHEN** the signature does not verify
- **THEN** the attestation is rejected

#### Scenario: Not assigned
- **WHEN** an unassigned verifier submits
- **THEN** it is rejected

#### Scenario: Duplicate
- **WHEN** the same verifier submits twice for one task
- **THEN** the second submission fails

### Requirement: Quorum creates PoMV
When `q` matching `(result, result_hash)` attestations exist, the task SHALL become verified, the accepted result recorded, and a PoMV record created for each matching verifier.

#### Scenario: Quorum reached
- **WHEN** the second of two matching attestations is submitted for quorum 2
- **THEN** the task is verified and two PoMV records exist

### Requirement: Conflicts produce disputes
When `q` attestations exist without a quorum, the task SHALL become disputed and a dispute record SHALL be created.

#### Scenario: Split result
- **WHEN** one valid and one invalid attestation exist for quorum 2
- **THEN** the task is disputed

### Requirement: Dispute resolution
Resolution SHALL be authority-only, SHALL set a final dispute status, SHALL mark the task verified or rejected, and SHALL withdraw PoMV records for rejected work.

#### Scenario: Resolved invalid
- **WHEN** the authority resolves a dispute as invalid
- **THEN** the task is rejected and its PoMV records are removed

### Requirement: Deadline enforcement
Attestations after the task deadline SHALL be rejected and the task marked expired.

#### Scenario: Late attestation
- **WHEN** the block height exceeds the deadline
- **THEN** the task is expired and the attestation fails

### Requirement: PoMV non-claims
Documentation and records SHALL describe PoMV as corroborated verification work, never as proof of personhood, device honesty or on-device execution.

#### Scenario: Record metadata
- **WHEN** a PoMV record is queried
- **THEN** it contains only task, verifier key, epoch and acceptance time
