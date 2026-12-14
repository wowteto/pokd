# Settlement Specification Delta

## ADDED Requirements

### Requirement: Authorized providers only
Settlements SHALL reference an active provider registered by the authority.

#### Scenario: Suspended provider
- **WHEN** a suspended provider is named in a new settlement
- **THEN** creation fails

### Requirement: Confirmation-gated settlement
A settlement SHALL become settled only when the provider signer submits a provider reference and a 32-byte confirmation hash.

#### Scenario: Stranger confirms
- **WHEN** a non-provider signer submits a confirmation
- **THEN** it is rejected and the settlement remains pending

### Requirement: Failure and dispute states
Providers SHALL be able to report failure with a reason hash, and any actor SHALL be able to dispute a settlement with a dispute reference.

#### Scenario: Failure
- **WHEN** the provider submits failure evidence
- **THEN** the settlement is failed, not settled

### Requirement: Reconciliation
The authority SHALL be able to reconcile only settled payments, recording a reconciliation reference.

#### Scenario: Reconcile pending
- **WHEN** reconciliation is attempted on a pending settlement
- **THEN** it fails
