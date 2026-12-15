# Reality Bounty Specification Delta

## ADDED Requirements

### Requirement: Funded budgets only
A bounty SHALL require a registered, funded `x/economics` budget with
sufficient remaining balance. No budget, no bounty, no rewards — mirroring the
chain rule that rewards without funded budgets are impossible.

#### Scenario: Unfunded bounty
- **WHEN** a sponsor creates a bounty without a funded budget
- **THEN** creation fails

### Requirement: Proof-gated rewards
Reward issuance SHALL require: accepted service task, a finalized PoUC/PoMV
record (where the bounty type demands verification), single-use proof
consumption, and evaluator separation inherited from `x/economics`. Goodness
Points SHALL NOT be awarded for invitations, idle presence, empty GPU claims,
or fabricated contributions.

#### Scenario: Double claim
- **WHEN** the same proof is submitted twice
- **THEN** the second submission is rejected as already consumed

#### Scenario: Idle claim
- **WHEN** a contribution proof shows no verifiable work product
- **THEN** evaluation rejects it and no GP are awarded

### Requirement: Lifecycle visibility
Bounty state (defined → accepted → completed → evaluated → reward issued →
settlement linked → settled) SHALL be queryable with chain references at each
anchored step.

#### Scenario: Sponsor tracking
- **WHEN** a sponsor opens a bounty
- **THEN** each transition shows actor, height and tx reference where anchored
