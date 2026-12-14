# Devnet Specification Delta

## ADDED Requirements

### Requirement: Tokenless application module set
The Milestone 1 application SHALL NOT register staking, mint, distribution,
slashing, or governance modules, and SHALL NOT expose any message that creates or
bonds a validator through capital.

#### Scenario: Module inspection
- **WHEN** the running app's module set is queried
- **THEN** only auth, bank, consensus and POKD modules are present
- **AND** no staking message service is routed

### Requirement: Multi-validator local network
A developer SHALL be able to initialize and start a local network with at least four
CometBFT validators without purchasing or staking a native asset.

#### Scenario: Network boots
- **WHEN** the localnet script initializes four nodes and starts them
- **THEN** blocks are produced and finalized
- **AND** the CometBFT validator set contains exactly the four genesis validators with equal power

### Requirement: Non-transferable accounting unit
The `upokd` denom SHALL NOT be transferable between user accounts; only module
account movements and fee deduction are permitted.

#### Scenario: User transfer rejected
- **WHEN** a user submits a bank send to another user
- **THEN** the transaction fails with a send-restriction error

#### Scenario: Fee deduction allowed
- **WHEN** a transaction pays a fee to the fee collector module account
- **THEN** the deduction succeeds

### Requirement: Zero base fee with documented cost
The devnet SHALL run with zero minimum gas price while documentation states that
operating costs are real and must be funded externally.

#### Scenario: Node startup
- **WHEN** a node starts with the generated app.toml
- **THEN** it does not halt on an empty minimum gas price

### Requirement: No hidden validator updates
The Milestone 1 devnet SHALL use a static validator set defined in genesis, and SHALL NOT emit validator updates from any module.

#### Scenario: Static set
- **WHEN** the chain runs for multiple blocks
- **THEN** the validator set is unchanged
