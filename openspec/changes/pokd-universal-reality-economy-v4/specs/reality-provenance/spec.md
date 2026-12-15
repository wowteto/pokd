# Reality Provenance Specification Delta

## ADDED Requirements

### Requirement: Provenance capture
Objects SHALL record originType, collectionMethod, captureDevice class,
observedAt, locationPrecision, provenanceReferences and creatorAttestation
where available. Precision of location SHALL be reduced (coarse) by default.

#### Scenario: Precise coordinates submitted
- **WHEN** a payload includes exact GPS coordinates
- **THEN** the service stores only the coarse precision value

### Requirement: Hash is not ownership
Provenance records and UI copy SHALL NOT claim that a hash establishes legal
ownership, consent, or authenticity of the underlying media/event.

#### Scenario: Display
- **WHEN** provenance is shown
- **THEN** it is labelled as claimant-supplied references with any anchored
  commitment references, without an authenticity guarantee

### Requirement: Attestation binding
Creator attestations SHALL be bound to the content hash so a changed payload
is detectable.

#### Scenario: Payload changed after attestation
- **WHEN** the referenced content hash differs from the attested hash
- **THEN** verification surfaces a mismatch and the object is flagged
