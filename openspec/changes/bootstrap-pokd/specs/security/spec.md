# Security Specification Delta

## ADDED Requirements

### Requirement: No personal data on-chain
The chain SHALL NOT store personal identity, banking, health or contact data;
documents SHALL be represented by commitments with off-chain storage.

#### Scenario: Issuance payload review
- **WHEN** a rights message is validated
- **THEN** only DIDs/commitments, hashes, category, profile, jurisdiction country and state are accepted

### Requirement: No secrets in the repository
Private keys, mnemonics, API tokens and credentials SHALL NOT be committed or logged.

#### Scenario: Secret scanning
- **WHEN** CI runs secret scanning on a pull request
- **THEN** any detected secret blocks the merge and the key is rotated

### Requirement: No unverified security claims
Documentation and release notes SHALL NOT claim audits, formal verification,
decentralization or security guarantees that have not been demonstrated.

#### Scenario: Audit claim
- **WHEN** a release describes the code as audited
- **THEN** a public audit report is referenced
- **AND** otherwise the claim is removed

### Requirement: Threat-model coverage
Every threat row in THREAT_MODEL.md that names a module SHALL have an executed
automated test or a documented manual procedure before the module is declared
complete.

#### Scenario: Module completion review
- **WHEN** a module is proposed as complete
- **THEN** its threat rows list test evidence or open-risk status

### Requirement: Dependency integrity
Dependencies SHALL be pinned with committed lockfiles and checked for known
vulnerabilities in CI.

#### Scenario: Vulnerability scan
- **WHEN** a known critical vulnerability affects a pinned dependency
- **THEN** the upgrade or mitigation is tracked as a blocking issue

### Requirement: External payment confirmation
No external payment SHALL be recorded as settled without authenticated provider
confirmation and reconciliation.

#### Scenario: Forged callback
- **WHEN** a callback without a valid provider signature is received
- **THEN** it is rejected and logged

### Requirement: Privacy-preserving mobile metadata
Mobile attestations SHALL contain no raw hardware identifiers or location data, and
SHALL be aggregatable.

#### Scenario: Field inspection
- **WHEN** an attestation is decoded
- **THEN** only task data, public key, coarse optional claims, height, nonce and signature are present
