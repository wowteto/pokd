# Mobile Verification Specification Delta

## ADDED Requirements

### Requirement: Capability-based roles
Mobile participation SHALL be modeled as capabilities (participation, verification,
committee) rather than a hierarchy, and no capability SHALL grant consensus power.

#### Scenario: Role independence
- **WHEN** a device is assigned to a verification committee
- **THEN** its CometBFT voting power remains zero

### Requirement: Defined verification tasks
Every task type SHALL define input commitment, verification procedure, deadline,
signature requirements, duplicate detection and result status.

#### Scenario: Task execution
- **WHEN** a verifier receives a task input
- **THEN** it verifies the proof locally against a trusted header
- **AND** it signs a domain-separated attestation over the input commitment and result

#### Scenario: Duplicate submission
- **WHEN** the same verifier key submits an attestation twice for one task
- **THEN** the second submission is rejected or is a no-op

### Requirement: Replay-resistant attestations
Attestations SHALL bind chain id, task id, input hash, verifier key, height and nonce.

#### Scenario: Cross-chain replay
- **WHEN** an attestation from one chain is submitted to another
- **THEN** it is rejected

### Requirement: Independent cross-checking
Each task SHALL be assigned to multiple independent verifiers, and a result SHALL be
accepted only when a configured quorum of matching results exists or a challenge
window passes without successful dispute.

#### Scenario: Disagreement
- **WHEN** assigned verifiers return conflicting results
- **THEN** a dispute record is created with all attestations as evidence

### Requirement: PoMV is a work record, not personhood
PoMV records SHALL assert only that a signed attestation over a committed task was
independently corroborated; documentation SHALL NOT claim personhood, device honesty
or on-device execution.

#### Scenario: Non-claim
- **WHEN** a PoMV record is queried
- **THEN** its metadata describes the corroborated task, not a human identity

### Requirement: No liveness assumption
Task assignment and rewards SHALL tolerate devices being offline; deadlines are
height-based and no reward SHALL depend on continuous uptime.

#### Scenario: Offline device
- **WHEN** a device is offline for an epoch
- **THEN** the network continues producing blocks without it

### Requirement: Android background constraints
The Android client SHALL NOT depend on permanent background execution, and SHALL
respect battery and data constraints.

#### Scenario: Background restriction
- **WHEN** the OS suspends background work
- **THEN** cached tasks remain valid until their height deadline
- **AND** results are submitted on reconnect without duplication

### Requirement: Privacy of mobile metadata
Attestations SHALL NOT contain raw hardware identifiers, location, contacts or
content, and SHALL be aggregatable per epoch.

#### Scenario: Attestation fields
- **WHEN** an attestation is inspected
- **THEN** it contains only task data, public key, coarse optional claims, height and signature

### Requirement: Randomness limitations documented
The selection randomness source SHALL be documented with its bias properties; an
influenceable source SHALL NOT be presented as unbiasable.

#### Scenario: MVP seed
- **WHEN** the MVP uses a block-hash-derived seed
- **THEN** the documentation states that validators can influence it
- **AND** audit sampling mitigations are described
