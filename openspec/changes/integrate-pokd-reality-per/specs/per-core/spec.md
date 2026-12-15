# PER Core Specification Delta

## ADDED Requirements

### Requirement: Reality PER profiles
The `per/` library SHALL define reality profiles (media reference, event
claim, bounty claim, licence grant) as canonical CBOR definitions with
content-addressed ids, following the existing deterministic encoding and
hashing rules. Definitions SHALL be validated in `per/types` before any
on-chain message is built.

#### Scenario: Identical definitions
- **WHEN** two clients encode the same reality definition
- **THEN** the bytes and rights id are identical

#### Scenario: Invalid definition
- **WHEN** a definition references a disabled (regulated/PER-M) profile
- **THEN** validation fails and no chain message is sent

### Requirement: Definitions never on-chain
Only rights ids, lifecycle state and hashes SHALL be written on-chain; full
definitions, URIs with personal data, and legal documents remain off-chain.

#### Scenario: Issuance
- **WHEN** a reality right is issued
- **THEN** the chain stores no definition bytes and no personal data

### Requirement: Lifecycle reuse
Reality rights SHALL use the existing `x/rights` lifecycle (issue, activate,
exercise, approve, revoke, transfer, delegate, suspend, resume, settle,
compose) with `action_seq` monotonicity and single-exercise semantics.

#### Scenario: Replay attempt
- **WHEN** a lifecycle action reuses a consumed `action_seq`
- **THEN** the chain rejects it and the service surfaces the rejection
