# Reality Object (RO-1) Specification Delta

## ADDED Requirements

### Requirement: Standardized reality objects
A Reality Object SHALL carry identity (objectId, schemaVersion, objectType,
category, creatorId, publisherId, version, supersedesObjectId), content
(contentHash, dataReference, mediaType, format), provenance references,
rights references, commerce and verification sections per master spec §2.4.
Raw media bytes and personal data SHALL NOT be stored.

#### Scenario: Register an object
- **WHEN** a publisher registers a video reference with content hash and URI
- **THEN** the service stores metadata only and returns the object in
  REGISTERED state with a version

#### Scenario: Forbidden payload
- **WHEN** a registration embeds raw media bytes or PII fields
- **THEN** the API rejects it

### Requirement: Lifecycle states
Objects SHALL follow DRAFT→REGISTERED→PUBLISHED→DISCOVERABLE→OFFERED→
LICENSED→ACCESSED→CONSUMED plus SUSPENDED/WITHDRAWN/REVOKED/EXPIRED/DISPUTED/
SUPERSEDED. Registration SHALL NOT imply ownership; publication SHALL NOT
imply verification.

#### Scenario: Supersede
- **WHEN** a new version supersedes an object
- **THEN** the old version remains queryable as SUPERSEDED with a link

### Requirement: Synthetic labelling
Synthetic/simulated resources SHALL be labelled synthetic and SHALL NOT be
presented as real-world observations.

#### Scenario: Synthetic object
- **WHEN** originType is synthetic
- **THEN** API and marketplace output include the synthetic label
