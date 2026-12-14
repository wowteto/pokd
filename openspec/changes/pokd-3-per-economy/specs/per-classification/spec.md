# PER Classification Specification Delta

## ADDED Requirements

### Requirement: Schema versioning compatibility
Definitions without schema_version SHALL remain valid, and empty v2 fields SHALL NOT change the encoded bytes or rights id.

#### Scenario: Legacy definition
- **WHEN** a 1.0 definition (no new fields) is validated and hashed
- **THEN** it succeeds and its id matches the pre-3.0 encoding

### Requirement: Classification consistency
A classified definition SHALL satisfy its class rules: PER-N core/non-financial, PER-S contract/service categories, PER-P contract-or-regulated/non-governance, PER-G core/governance, PER-M regulated/non-freely-transferable.

#### Scenario: PER-M free transfer
- **WHEN** a PER-M definition uses free_with_policy transferability
- **THEN** validation fails

#### Scenario: PER-N financial category
- **WHEN** a PER-N definition uses a payment-claim category
- **THEN** validation fails

### Requirement: PER-M transfers disabled
The chain SHALL reject transfers of PER-M rights while market activation is pending legal review.

#### Scenario: PER-M transfer attempt
- **WHEN** a holder attempts to transfer a PER-M right
- **THEN** the transaction fails with an unsupported-market error

### Requirement: Eligibility evaluation
The authority SHALL be able to record an eligibility evaluation comparing a DID's contribution-proof count against a criteria threshold, and eligibility SHALL NOT by itself create payment rights.

#### Scenario: Insufficient proofs
- **WHEN** proofs_count is below min_proofs
- **THEN** eligible=false is recorded

### Requirement: Portfolio by holder
Holders SHALL be queryable for their rights records by current holder reference, without any fabricated valuation fields.

#### Scenario: Holder query
- **WHEN** RightsByHolder is queried for a DID
- **THEN** only records currently held by that DID are returned

### Requirement: Tax-aware waterfall
Revenue records SHALL deduct an explicit tax/obligation amount before distributable profit, with the zero floor preserved.

#### Scenario: Tax reduces distributable
- **WHEN** gross=10000, cost=2000, tax=1000, reserve=1000
- **THEN** distributable=6000
