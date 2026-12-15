# PoUC Specification Delta

## ADDED Requirements

### Requirement: Proof records
PoUC proof records SHALL record proofId, contributorId, subjectId, proofType
(PoK/PoI/PoC/PoV/PoU/PoUC-Pricing), evidenceHash, evidenceReference,
verifierIds, score + scoreVersion, timestamps and status. Scores SHALL be
versioned and reproducible from the published methodology.

#### Scenario: Submit proof
- **WHEN** a contributor submits evidence for a subject
- **THEN** a proof record is stored with the evidence hash (not raw evidence)

### Requirement: Sybil honesty
The system SHALL apply rate limits, duplicate/similarity detection, random
challenges and reviewer reputation, and SHALL explicitly acknowledge that
no-KYC participation cannot guarantee one human equals one account. Trust
SHALL be risk-based.

#### Scenario: Duplicate evidence
- **WHEN** near-identical evidence is submitted by a new account
- **THEN** it is flagged for review and high-value rewards are delayed

### Requirement: PoUC-Pricing scope
PoUC-Pricing MAY verify offer signature, price publication/history, unit and
rights completeness, transaction evidence, seller authority and wash-trading
indicators. It SHALL NOT certify objective price fairness.

#### Scenario: Pricing proof output
- **WHEN** a pricing proof completes
- **THEN** it enumerates checks performed and excludes any fairness claim

### Requirement: No idle/fabricated rewards
Contributions SHALL require evidence of actual work product. Invitations,
idle presence, empty compute claims and fabricated contributions SHALL NOT
earn rewards.

#### Scenario: Empty-compute claim
- **WHEN** a PoC claim lacks verifiable output evidence
- **THEN** it is rejected
