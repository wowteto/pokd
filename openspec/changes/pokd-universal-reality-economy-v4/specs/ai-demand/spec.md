# AI Demand Specification Delta

## ADDED Requirements

### Requirement: Demand objects
A Demand Object SHALL record demandId, requesterId, agentId, taskType,
resourceType, requiredModality/attributes, quality/provenance/rights
requirements, quantity, budget, currency, deadline and privacy constraints.
Phase 2 implements demand objects and match records; the matching engine
internals are post-MVP expansion (§21.6).

#### Scenario: Publish a demand
- **WHEN** an agent publishes a demand with budget and deadline
- **THEN** it is stored as PUBLISHED with its visibility class

### Requirement: Match distinction
Matches SHALL distinguish exact, compatible, partial, and requires-new-
collection. Ranking SHALL NOT be by price alone; seller reputation,
fulfillment history, provenance and rights compatibility SHALL be inputs.

#### Scenario: Partial match
- **WHEN** an offer satisfies modality but not quantity
- **THEN** the match is recorded as partial with reasons

### Requirement: Funded honesty
Only funded demands MAY advertise guaranteed monetary payment. Unfunded
demands/bounties SHALL be labelled UNFUNDED. Demand-to-bounty conversion
SHALL preserve budget status honestly.

#### Scenario: Unfunded demand
- **WHEN** a demand has no verified funding basis
- **THEN** its label is UNFUNDED and no payment guarantee is shown

### Requirement: Demand privacy
Private/restricted demands SHALL NOT expose confidential buyer needs in
public graph or marketplace output; hashed commitments MAY be published.

#### Scenario: Private demand
- **WHEN** a private demand is listed publicly
- **THEN** only its commitment/visibility metadata is exposed
