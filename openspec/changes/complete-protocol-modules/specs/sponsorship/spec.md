# Sponsorship Specification Delta

## ADDED Requirements

### Requirement: Real fee allowances
A sponsorship grant SHALL create an x/feegrant BasicAllowance from the sponsor account so the ante handler can deduct fees from the sponsor.

#### Scenario: Grant
- **WHEN** a sponsor grants sponsorship to a grantee
- **THEN** a feegrant allowance exists for that grantee with the stated spend limit and expiry

### Requirement: Budget and quota accounting
Recorded usage SHALL NOT exceed the sponsor's total budget or per-epoch quota, and usage SHALL reset each epoch.

#### Scenario: Quota exceeded
- **WHEN** recorded usage would exceed the epoch quota
- **THEN** it is rejected

### Requirement: Revocation propagates
Revoking a sponsor SHALL revoke its outstanding feegrant allowances.

#### Scenario: Revoke
- **WHEN** a sponsor is revoked
- **THEN** its grantee allowances are removed and the sponsor cannot grant again
