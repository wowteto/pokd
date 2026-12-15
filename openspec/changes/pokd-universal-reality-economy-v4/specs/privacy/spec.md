# Privacy Specification Delta

## ADDED Requirements

### Requirement: Privacy classes
Records SHALL carry a privacy class: PUBLIC_METADATA, PUBLIC_PREVIEW,
AUTHORIZED_ACCESS, PRIVATE, RESTRICTED, or DELETED_OR_WITHDRAWN. Public
pricing/listings SHALL NOT expose private content.

#### Scenario: Private object listed
- **WHEN** an object is PRIVATE
- **THEN** public listings show at most its commitment metadata

### Requirement: Data minimization
The service SHALL reject payloads containing raw media bytes, credentials,
seed phrases or personal-data fields; SHALL reduce location precision; and
SHALL support deletion/withdrawal workflows that remove or tombstone data
as legally required.

#### Scenario: PII rejection
- **WHEN** a submission includes an email/phone/biometric field
- **THEN** the API rejects it with a privacy validation error

### Requirement: Access control and expiry
Authorized-access delivery SHALL use access-controlled references with
expiring credentials and access logging. A hash SHALL NOT be treated as
proof of consent or authorization.

#### Scenario: Expired credential
- **WHEN** an access credential expires
- **THEN** delivery references stop resolving for that grantee
