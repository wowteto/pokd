# PER Registry Specification Delta

## ADDED Requirements

### Requirement: Canonical content-addressed definitions
A rights definition SHALL be encoded as deterministic CBOR and identified by
SHA-256 over a domain tag and the encoding, so that any mutation changes the id and
identical definitions share it.

#### Scenario: Identical definitions
- **WHEN** two clients encode the same logical definition
- **THEN** the bytes and the rights id are identical

#### Scenario: Mutation
- **WHEN** a holder, permission or timestamp changes
- **THEN** the rights id changes

### Requirement: Definitions are never stored on-chain
The registry SHALL store only the rights id, index metadata, lifecycle state and
hashes; full definitions and legal documents remain off-chain.

#### Scenario: Issuance
- **WHEN** a right is issued
- **THEN** the chain stores no definition bytes and no personal data

### Requirement: Authorized issuance
Issuance SHALL require that the signer controls the issuer DID and that the issuer
is active for the definition's profile.

#### Scenario: Unauthorized signer
- **WHEN** a signer does not control the issuer
- **THEN** issuance fails

#### Scenario: Regulated profile
- **WHEN** an issuer without the regulated profile issues a fund interest
- **THEN** issuance fails

### Requirement: Lifecycle enforcement
Every action SHALL carry the definition and a sequence number; the chain SHALL
re-hash the definition, match the stored id, enforce `action_seq` monotonicity, the
state machine, actor permissions, expiry and approvals.

#### Scenario: Replay
- **WHEN** an action reuses a consumed sequence number
- **THEN** it is rejected

#### Scenario: Expiry
- **WHEN** the block time is past `expires_at`
- **THEN** the right becomes expired and the action is rejected

### Requirement: Single exercise per obligation
Exercise SHALL set a unique exercise id and SHALL occur only once per right.

#### Scenario: Double exercise
- **WHEN** a second exercise is attempted after exercise
- **THEN** the state machine rejects it

### Requirement: Approval quorum
When approval rules exist, exercise SHALL leave the right `exercised` until every
rule reaches its threshold of distinct approver DIDs.

#### Scenario: Partial approval
- **WHEN** one of two required approvers approves
- **THEN** the state remains `exercised`
- **AND** the second approval moves it to `approved`

### Requirement: Policy-based revocation
Revocation SHALL be accepted only from a revoker role named in the definition's
revocation policy, evaluated for the signer at execution height.

#### Scenario: Stranger revokes
- **WHEN** an unrelated signer attempts revocation
- **THEN** it fails

### Requirement: Safe composition
Composition SHALL derive profile and permissions from component definitions, verify
each definition against its claimed rights id, reject cycles, depth violations,
duplicate claims, conflicting settlement, contradictory exclusions and delegation
widening, and store a content-addressed aggregate.

#### Scenario: Claimed permissions are ignored
- **WHEN** a client submits a definition whose permissions differ from a claimed field
- **THEN** the chain uses the definition-derived permissions

#### Scenario: Cycle
- **WHEN** component edges form a cycle
- **THEN** the composition is rejected
