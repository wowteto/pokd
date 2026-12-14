# Agent Authorization Specification Delta

## ADDED Requirements

### Requirement: Principal-bound agent identity
Every AI agent SHALL act on behalf of a disclosed human or organizational principal
through an explicit delegation record.

#### Scenario: Unbound agent
- **WHEN** an agent key attempts an action without a delegation from a principal
- **THEN** the action is rejected

### Requirement: Scoped delegation
Delegations SHALL specify scope (operations, rights, counterparties), spending and
operation limits, expiry, and revocation.

#### Scenario: Out-of-scope action
- **WHEN** an agent attempts an operation outside its delegation scope
- **THEN** it is rejected

#### Scenario: Expired delegation
- **WHEN** a delegation has expired
- **THEN** no action signed under it is valid

### Requirement: No authority from key possession
Possessing an API key or agent credential SHALL NOT by itself grant ownership or
authority beyond the delegation.

#### Scenario: Stolen credential
- **WHEN** a credential is used after revocation
- **THEN** actions fail and an audit event is emitted

### Requirement: Non-transitive delegation by default
An agent SHALL NOT re-delegate unless the delegation explicitly allows it, and any
sub-delegation scope SHALL be a subset of the parent scope.

#### Scenario: Re-delegation attempt
- **WHEN** an agent without re-delegation permission creates a sub-agent
- **THEN** the sub-delegation is rejected

### Requirement: Human approval for high-risk actions
High-risk operations (above configured limits, new counterparties, irreversible
transitions) SHALL require human approval.

#### Scenario: Limit exceeded
- **WHEN** an agent action exceeds its approval threshold
- **THEN** it is queued for principal approval and not executed

### Requirement: Audit history
All agent actions, approvals and delegations SHALL be logged with principal, scope,
timestamp and outcome.

#### Scenario: Audit query
- **WHEN** a principal queries its agent history
- **THEN** every executed action has a corresponding authorization record
