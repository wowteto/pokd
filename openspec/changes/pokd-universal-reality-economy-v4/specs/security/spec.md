# Security Specification Delta

## ADDED Requirements

### Requirement: Threat coverage
The implementation SHALL address master spec §17.1 threats: fake seller,
unauthorized publisher, fake provenance, duplicate registration, replayed
signatures, fake payment callback, duplicate payment, fake fulfillment,
colluding verifiers, Sybil accounts, wash trading, price manipulation,
unauthorized data access, agent budget escalation, rights escalation,
malicious storage links, expired license reuse, chain reorganization and
indexer inconsistency.

#### Scenario: Escalation attempt
- **WHEN** an agent or seller attempts rights/budget escalation
- **THEN** policy checks reject it and an audit event is recorded

### Requirement: Disputes with honest scope
Disputes SHALL support evidence, both-side responses, independent review,
appeal, refund reference, rights suspension and a final outcome record.
The system SHALL NOT claim all real-world disputes resolve automatically.

#### Scenario: Dispute lifecycle
- **WHEN** a fulfillment is disputed
- **THEN** linked rights suspend until a final outcome is recorded

### Requirement: Audit logging and key hygiene
Mutations SHALL write audit events (actor, action, target, idempotency key,
result). Secrets SHALL be per-provider/per-purpose, kept outside the repo,
with documented rotation. No private keys in fixtures beyond marked test
vectors.

#### Scenario: Audit query
- **WHEN** an operator reviews an order
- **THEN** every state transition has an audit entry with actor and time
