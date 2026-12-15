# Reality Registry Specification Delta

## ADDED Requirements

### Requirement: Reference registration
The registry SHALL record media/event references as: content hash, content
URI, media/event type, rights-holder DID, and optional PER rights id. Raw
media bytes and personal data SHALL NOT be accepted or stored.

#### Scenario: Register a reference
- **WHEN** a publisher submits a content hash + URI + holder DID
- **THEN** the service stores the reference, anchors a PER definition, and
  returns the record with its finality label

#### Scenario: Forbidden payload
- **WHEN** a submission contains raw media bytes or PII fields
- **THEN** the API rejects it with a validation error

### Requirement: Revocation and supersession
A holder or authorized issuer SHALL be able to revoke or supersede a
reference; supersession SHALL link old and new records without deleting
history.

#### Scenario: Supersede
- **WHEN** a corrected reference replaces an earlier one
- **THEN** both records remain queryable and the old one is marked superseded

### Requirement: Honest semantics
Registry copy and API fields SHALL describe records as *references/commitments*,
never as proof that media is authentic or that an event occurred.

#### Scenario: Claim display
- **WHEN** the dApp shows a registered item
- **THEN** it shows the hash, holder and anchor state without an
  authenticity guarantee
