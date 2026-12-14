# Node Capital Specification Delta

## ADDED Requirements

### Requirement: Typed node registry
Operators SHALL register nodes of type mobile, home, validator or edge with a controller-bound operator DID, and ONLY the operator controller or authority SHALL change node status.

#### Scenario: Exited node
- **WHEN** a node is marked exited
- **THEN** it cannot accept new service orders

### Requirement: Complete project disclosure
A published project SHALL include equipment, budget, use-of-funds, operations, capacity, customer-proof, operating-cost, risk and exit-term hashes; incomplete disclosure SHALL be rejected.

#### Scenario: Missing disclosure
- **WHEN** any required hash is absent or not 32 bytes
- **THEN** publication fails

### Requirement: Legal gate for C/D support
Projects offering revenue-share (C) or financing (D) support SHALL require a legal review hash at publication, and support intents of types C/D SHALL be rejected without it.

#### Scenario: Ungated revenue share
- **WHEN** a project lists support type C without a legal review hash
- **THEN** publication fails

### Requirement: Funded service orders
An order SHALL reference an active node and an existing funded economics budget, and completion SHALL require a contribution proof recorded for the operator.

#### Scenario: Unfunded order
- **WHEN** the referenced budget does not exist or is not active
- **THEN** order creation fails

### Requirement: Revenue ledger math
Revenue records SHALL compute distributable profit as gross minus operating cost minus reserve with a zero floor, SHALL reject share bps sums above 10000, and SHALL permit backer shares only for legally reviewed projects.

#### Scenario: Loss-making order
- **WHEN** gross revenue is below cost plus reserve
- **THEN** distributable and both shares are zero

### Requirement: Settlement-gated revenue
A revenue record SHALL be marked settled only when linked to a settlement confirmed by its external provider.

#### Scenario: Pending settlement
- **WHEN** the linked settlement is still pending
- **THEN** marking settled fails

### Requirement: Authority-recorded performance
Performance metrics SHALL be updatable only by the authority and SHALL be range-validated; they SHALL never affect CometBFT voting power.

#### Scenario: Self-reported metrics
- **WHEN** an operator attempts to update its own performance
- **THEN** it is rejected
