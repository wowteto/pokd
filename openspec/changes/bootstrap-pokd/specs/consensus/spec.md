# Consensus Specification Delta

## ADDED Requirements

### Requirement: No staking-based voting power
The chain SHALL NOT include token staking, minting, or distribution as sources of
validator power or rewards.

#### Scenario: Staking modules are absent
- **WHEN** the application is assembled
- **THEN** `x/staking`, `x/mint` and `x/distribution` are not registered
- **AND** no message can bond, delegate or unbond voting power

#### Scenario: No token rewards
- **WHEN** a block is finalized
- **THEN** no native token is minted or distributed to validators

### Requirement: Explicit validator authority
Validator power SHALL be assigned only by the `x/authority` module from
governance-approved records, and SHALL be capped per operator.

#### Scenario: Power cap enforced
- **WHEN** a governance action would give one operator more than the configured cap
- **THEN** the action is rejected

#### Scenario: Validator update emitted
- **WHEN** the active validator set changes
- **THEN** `x/authority` emits a deterministically ordered `abci.ValidatorUpdate`
- **AND** the CometBFT set matches the on-chain record after the block

### Requirement: Governance-gated admission and removal
Validator admission, removal, jailing and unjailing SHALL require a recorded
governance resolution with a timelock, except time-limited emergency suspensions.

#### Scenario: Admission requires resolution
- **WHEN** an operator requests admission without an approved resolution
- **THEN** the request is rejected

#### Scenario: Emergency suspension expires
- **WHEN** an emergency suspension is not ratified within its window
- **THEN** the suspension automatically expires and the incident is reported

### Requirement: Equivocation evidence
Duplicate-vote or conflicting-header evidence SHALL be recorded on-chain and SHALL
jail the offending validator pending governance review.

#### Scenario: Duplicate vote
- **WHEN** a validator signs two conflicting votes at the same height and round
- **THEN** the evidence is stored and the validator's power becomes zero

### Requirement: Key rotation
Consensus keys and mobile verifier keys SHALL be rotatable without changing the
operator's authority history.

#### Scenario: Rotation
- **WHEN** a governance-approved rotation is executed
- **THEN** new votes use the new key after the activation height
- **AND** historical evidence remains verifiable against the old key

### Requirement: Mobile roles hold no consensus power
No mobile device, account, referral, Goodness Point balance or device count SHALL
influence CometBFT voting power.

#### Scenario: Mobile attestations do not change power
- **WHEN** mobile verifiers submit attestations
- **THEN** the validator set and voting powers are unchanged

### Requirement: Documented trust model
The consensus documentation SHALL state the BFT thresholds, the permissioned nature
of early validator admission, and the absence of economic security.

#### Scenario: Documentation accuracy
- **WHEN** a release claims decentralization or economic security
- **THEN** the claim is backed by measured evidence in the release notes
- **AND** otherwise the limitation is stated explicitly
