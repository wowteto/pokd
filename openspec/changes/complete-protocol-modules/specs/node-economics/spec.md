# Node Economics Specification Delta

## ADDED Requirements

### Requirement: Funded budgets only
Service tasks and rewards SHALL be defined and issued only against registered budgets with funding evidence and sufficient remaining balance.

#### Scenario: Unfunded task
- **WHEN** a task amount exceeds the remaining budget
- **THEN** definition fails

### Requirement: Evaluated work before reward
A reward SHALL be issuable only for an approved task with a linked contribution proof from the contributor.

#### Scenario: Early issuance
- **WHEN** issuance is attempted before evaluation approval
- **THEN** it fails and no budget is spent

### Requirement: Settlement-gated finalization
A reward SHALL be marked settled only when linked to a settlement confirmed by its external provider.

#### Scenario: Pending settlement
- **WHEN** the linked settlement is still pending
- **THEN** marking settled fails

### Requirement: Goodness Points have no financial path
Goodness Points SHALL be awardable by the authority and SHALL have no transfer, redemption or conversion message.

#### Scenario: Recognition award
- **WHEN** points are awarded
- **THEN** only the recipient's balance changes and no payment obligation is created
