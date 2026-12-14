# Agent Authorization Specification Delta

## ADDED Requirements

### Requirement: Principal-bound agents
An agent SHALL be registered with a disclosed principal DID and a controller account, and only that controller may act for the agent.

#### Scenario: Wrong controller
- **WHEN** another account executes an agent action
- **THEN** it is rejected

### Requirement: Scoped delegations
Delegations SHALL restrict operations, counterparties, per-transaction amount, per-epoch amount, operation count and expiry.

#### Scenario: Out of scope
- **WHEN** an action uses a disallowed operation or counterparty
- **THEN** it is rejected

#### Scenario: Limit exceeded
- **WHEN** an action exceeds per-transaction or per-epoch limits
- **THEN** it is rejected

### Requirement: Approval threshold
Actions above the delegation threshold SHALL require an approved, unconsumed principal approval matching operation, counterparty and amount.

#### Scenario: Approval consumed once
- **WHEN** an approved action executes
- **THEN** the approval becomes used and cannot authorize a second action

### Requirement: Subset re-delegation
A child delegation SHALL be a subset of its parent in operations, counterparties, limits and expiry, and SHALL require explicit parent permission.

#### Scenario: Widening child
- **WHEN** a child requests an operation the parent does not allow
- **THEN** creation fails

### Requirement: Revocation and audit
Principals SHALL be able to revoke delegations, revoked delegations SHALL not act, and every execution SHALL produce an audit record.

#### Scenario: After revocation
- **WHEN** the agent acts after revocation
- **THEN** the action fails
