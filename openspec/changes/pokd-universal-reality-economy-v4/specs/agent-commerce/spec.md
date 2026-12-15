# Agent Commerce Specification Delta

## ADDED Requirements

### Requirement: Agent identity
Agents SHALL register with agentId, ownerId, developerId, capabilities,
supported payment rails, public key and status. Registration SHALL NOT imply
legal personhood; a responsible human/organization SHALL be identifiable
where required.

#### Scenario: Register agent
- **WHEN** an owner registers an agent with a policy
- **THEN** the agent can act only within that policy

### Requirement: Spending policy enforcement
Every agent SHALL have a policy (maximumSinglePayment, daily/monthly limits,
allowedCurrencies, allowedCategories, allowedRightsTypes, approvalThreshold,
requiredHumanApproval, policyExpiration, emergencyRevocation). Orders
exceeding policy SHALL be rejected before payment. Agents SHALL NOT increase
their own budget, grant themselves admin rights, or bypass human approval.

#### Scenario: Over-limit purchase
- **WHEN** an agent orders above maximumSinglePayment
- **THEN** the order fails with a policy error and no payment is requested

#### Scenario: Self-escalation attempt
- **WHEN** an agent tries to update its own policy limits
- **THEN** the API rejects it (owner signature required)

### Requirement: Equal permissions across interfaces
REST, SDK and (future) MCP interfaces SHALL enforce identical permission and
spending logic. No interface SHALL bypass policy checks.

#### Scenario: MCP parity (when added)
- **WHEN** an MCP tool performs a purchase
- **THEN** the same policy checks as REST apply
