# Reality Graph Specification Delta

## ADDED Requirements

### Requirement: Node and relationship types
The graph SHALL index node types (RealityObject, Dataset, HumanContributor,
Publisher, Buyer, Agent, Device, Service, Offer, Demand, PERRight, Payment,
Fulfillment, Verification, License, Outcome, Bounty) and relationships
(CREATED_BY, OBSERVED_BY, DERIVED_FROM, PART_OF, PUBLISHED_BY, OFFERED_AS,
REQUESTED_BY, PURCHASED_BY, LICENSED_TO, PAID_THROUGH, DELIVERED_AS,
VERIFIED_BY, CONTRIBUTED_TO, EXECUTED_BY, FULFILLED_BY, SETTLED_TO,
DISPUTED_BY, SUPERSEDES) as events occur.

#### Scenario: Purchase indexed
- **WHEN** an order completes
- **THEN** PurchasedBy/LicensedTo/PaidThrough/DeliveredAs edges exist with
  provenance

### Requirement: Selective disclosure
Public graph views SHALL contain only public objects/offers, non-sensitive
provenance and aggregate statistics. Private identities, confidential
transactions and private demands SHALL remain in restricted views.

#### Scenario: Private demand in graph
- **WHEN** a private demand is indexed
- **THEN** public neighbourhood queries expose only commitment metadata

### Requirement: Bounded queries
Traversal SHALL enforce depth/node limits; edge provenance SHALL distinguish
chain-anchored from service-asserted links.

#### Scenario: Excessive traversal
- **WHEN** depth exceeds the limit
- **THEN** the API rejects with a limit error
