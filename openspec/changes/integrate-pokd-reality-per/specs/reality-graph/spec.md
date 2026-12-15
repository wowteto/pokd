# Reality Graph Specification Delta

## ADDED Requirements

### Requirement: Off-chain graph index
The service SHALL maintain a graph index over reality references, PER
composition edges, holders, tasks and settlements. Traversal and neighbourhood
queries SHALL be served from the service DB, never by fan-out chain queries.

#### Scenario: Neighbourhood lookup
- **WHEN** a client asks for records related to a rights id
- **THEN** the API returns the indexed neighbourhood with finality labels

### Requirement: Edge provenance
Every graph edge SHALL record its source (PER composition on-chain, service
link, attestation) and anchoring references when available.

#### Scenario: On-chain edge
- **WHEN** rights are composed via `MsgComposeRights`
- **THEN** the indexer adds the corresponding edges with chain references

### Requirement: Bounded traversal
Graph queries SHALL enforce depth/node limits to prevent unbounded scans.

#### Scenario: Excessive depth
- **WHEN** a request exceeds the depth limit
- **THEN** the API rejects it with a clear limit error
