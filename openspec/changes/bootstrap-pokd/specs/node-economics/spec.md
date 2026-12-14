# Node Economics Specification Delta

## ADDED Requirements

### Requirement: No automatic rewards
The protocol SHALL NOT mint or automatically pay rewards for running nodes,
verifying tasks or referring users.

#### Scenario: Block production
- **WHEN** a validator produces blocks
- **THEN** no token reward is created
- **AND** any compensation requires a funded budget and a service agreement

### Requirement: Funded budgets only
A service reward right SHALL NOT be issued unless a registered budget with funding
evidence and remaining capacity exists.

#### Scenario: Unfunded task
- **WHEN** a reward is requested against an exhausted or unregistered budget
- **THEN** the request is rejected

### Requirement: Separation of records
Goodness Points, Contribution Proofs and Service Reward Rights SHALL be distinct
records with distinct capabilities.

#### Scenario: Goodness Points are not money
- **WHEN** a Goodness Point balance exists
- **THEN** it cannot be transferred, redeemed, converted to a reward right, or used for governance or consensus

### Requirement: Contribution evidence
A Contribution Proof SHALL reference verifiable evidence (e.g. PoMV records,
artifact hashes) and the DID that performed the work.

#### Scenario: Mobile contribution
- **WHEN** a mobile verifier completes corroborated tasks
- **THEN** a contribution proof references the PoMV epoch summary
- **AND** it does not itself create a payment obligation

### Requirement: External settlement confirmation
A service reward SHALL be marked settled only after an authenticated external
provider confirmation and reconciliation.

#### Scenario: Contract event only
- **WHEN** a settlement adapter emits an event without provider confirmation
- **THEN** the reward remains pending

### Requirement: Prohibited reward inputs
Referral count, device count, uptime and Goodness Points SHALL NOT be inputs to
cash or security compensation.

#### Scenario: Referral-based reward
- **WHEN** a reward calculation includes referral count
- **THEN** the proposal is rejected in review and the calculation is invalid
