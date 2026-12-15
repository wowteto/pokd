# Agent Commerce Specification Delta

## ADDED Requirements

### Requirement: Agent identity and mandates
Agents SHALL act under a DID with an `x/agent` registration and explicit
mandate limits (counterparties, amounts, scopes). The Reality API SHALL check
mandates before agent-initiated mutations.

#### Scenario: Agent registers a reference
- **WHEN** a registered agent with a valid mandate submits a registry record
- **THEN** the action is attributed to the agent DID and its principal

#### Scenario: Mandate exceeded
- **WHEN** an agent request exceeds its mandate limit
- **THEN** the API rejects it before any chain message is sent

### Requirement: No silent authority expansion
Agents SHALL NOT modify their own limits, create issuers, or approve their
own bounty evaluations. Such actions require the principal's chain signature.

#### Scenario: Self-approval attempt
- **WHEN** an agent tries to evaluate its own task
- **THEN** the request is rejected by evaluator-separation rules

### Requirement: Machine-readable audit trail
Every agent action SHALL be recorded with agent DID, principal, request hash,
idempotency key, and resulting record ids.

#### Scenario: Audit lookup
- **WHEN** a principal queries its agent's actions
- **THEN** each action resolves to the records it created or modified
