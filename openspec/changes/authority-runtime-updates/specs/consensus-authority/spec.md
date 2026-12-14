# Authority Runtime Updates Specification Delta

## ADDED Requirements

### Requirement: Governance-gated validator changes
Validator admission, removal, power change and key rotation SHALL be executable only through signed messages whose authority equals the configured authority address.

#### Scenario: Unauthorized message
- **WHEN** a signer other than the authority submits a validator change
- **THEN** the message is rejected

#### Scenario: Authorized admission
- **WHEN** the authority admits a new validator with a unique consensus key and positive power
- **THEN** the record is stored
- **AND** CometBFT receives a validator update at the end of the block

### Requirement: Deterministic reconciliation
The module SHALL reconcile the desired validator set with the last applied powers and emit only the difference, including power-0 updates for removals.

#### Scenario: Removal
- **WHEN** a validator is removed from the desired set
- **THEN** EndBlock emits a power-0 update for its consensus key
- **AND** the applied-power record is deleted

#### Scenario: No-op block
- **WHEN** the desired set equals the applied set
- **THEN** EndBlock emits no validator updates

### Requirement: Power cap and non-empty set
Every mutation SHALL be validated against the resulting full set: non-empty, unique operator ids and keys, positive bounded powers, and no operator above the configured basis-point cap (strictly below one third).

#### Scenario: Cap violation
- **WHEN** a change would give one operator 40% of total power under a 30% cap
- **THEN** the transaction fails with a cap error

#### Scenario: Empty set
- **WHEN** a removal would leave no validators
- **THEN** it is rejected

### Requirement: Consensus key uniqueness
A consensus public key SHALL belong to at most one operator at any time, and rotation SHALL reject keys already in use.

#### Scenario: Duplicate key
- **WHEN** admission or rotation uses an existing consensus key
- **THEN** it is rejected

### Requirement: End-to-end evidence
The runtime path SHALL be demonstrated on a live multi-validator network via generated transactions, not only unit tests.

#### Scenario: Live removal and admission
- **WHEN** the authority removes a validator from a 5-validator devnet
- **THEN** the CometBFT validator set drops to 4
- **AND** re-admission restores 5 with the same consensus key
