# PER Specification Delta

## ADDED Requirements

### Requirement: Canonical content-addressed rights
A rights definition SHALL be encoded as deterministic CBOR and identified by its
SHA-256 content hash, so that any mutation produces a different identifier.

#### Scenario: Mutation changes id
- **WHEN** any field of a rights definition is changed
- **THEN** the computed rights id differs

#### Scenario: Identical definitions share id
- **WHEN** two clients encode the same logical definition
- **THEN** they produce byte-identical CBOR and the same rights id

### Requirement: Authorized issuance
A right SHALL be issuable only by an active issuer registered in `x/identity` with
the required profile permission.

#### Scenario: Unknown issuer
- **WHEN** an unregistered DID submits an issuance message
- **THEN** the transaction fails and no rights record is created

### Requirement: Lifecycle state machine
Rights state transitions SHALL be restricted to the specified transition table, with
actors and guards validated at execution height.

#### Scenario: Invalid transition
- **WHEN** a message attempts a transition not in the table
- **THEN** it is rejected

#### Scenario: Unauthorized revocation
- **WHEN** a signer not authorized by the revocation policy attempts revocation
- **THEN** it is rejected

### Requirement: No double exercise or duplicate settlement
Each underlying obligation SHALL be exercised at most once, and each exercise SHALL
have at most one active settlement route.

#### Scenario: Concurrent exercise
- **WHEN** two exercise messages for the same obligation execute in the same block
- **THEN** exactly one succeeds

#### Scenario: Settlement requires confirmation
- **WHEN** a settlement request has no authenticated provider confirmation
- **THEN** the right remains `SettlementPending` and is not marked `Settled`

### Requirement: Replay protection
Signed rights actions SHALL bind chain id, rights id, action sequence and expiry.

#### Scenario: Cross-chain replay
- **WHEN** a signed action from chain A is submitted to chain B
- **THEN** it is rejected

### Requirement: Safe composition
Compositions SHALL be acyclic, bounded in depth and size, preserve provenance, and
never grant more permissions than their components.

#### Scenario: Cycle rejected
- **WHEN** a composition would create a cycle
- **THEN** it is rejected

#### Scenario: No privilege escalation
- **WHEN** a composition is evaluated
- **THEN** its effective permissions are a subset of the intersection of component permissions

#### Scenario: Conflicting settlement
- **WHEN** two components declare conflicting settlement instructions for one obligation
- **THEN** the composition is rejected

### Requirement: Profile gating
Regulated categories SHALL be disabled by default and enabled only for explicitly
authorized issuers with jurisdiction and legal attestation metadata.

#### Scenario: Regulated issuance without authorization
- **WHEN** an issuer without regulated authorization attempts to issue a fund interest
- **THEN** the transaction is rejected

#### Scenario: Most restrictive profile
- **WHEN** a composition contains a regulated component
- **THEN** the aggregate profile is regulated

### Requirement: Privacy-preserving representation
The chain SHALL store only commitments and references, never personal data or full
legal documents.

#### Scenario: On-chain fields
- **WHEN** a right is issued
- **THEN** only DIDs/commitments, hashes, category, profile, jurisdiction country and state are stored on-chain
