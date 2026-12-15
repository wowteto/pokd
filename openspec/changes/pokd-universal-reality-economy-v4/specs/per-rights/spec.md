# PER Rights Specification Delta

## ADDED Requirements

### Requirement: Right structure and lifecycle
PER rights SHALL record rightId, issuer, beneficiary, subjectObjectId,
rightType, scope, allowed/prohibited actions, usageLimit, geographicScope,
start/expiration, transfer/sublicensing/revocation policies and status,
following PROPOSED→CREATED→PRICED→OFFERED→ASSIGNED→VERIFIED→ACTIVE→
EXERCISED→SETTLED (+REVOKED/EXPIRED/DISPUTED/SUSPENDED/SUPERSEDED). PER-Core,
PER-Contract and PER-Regulated classes SHALL be distinguished; regulated
issuance stays disabled pending legal gates.

#### Scenario: Regulated attempt
- **WHEN** a right is created in the regulated class without clearance
- **THEN** creation fails with a policy error

### Requirement: Gated activation
A right SHALL reach ACTIVE only when seller authority, offer terms, verified
payment conditions, delivery conditions and required verification conditions
all hold. Payment alone SHALL NOT activate every right.

#### Scenario: Paid but not delivered
- **WHEN** payment is verified but fulfillment has not happened
- **THEN** the right remains pre-ACTIVE and usage is denied

#### Scenario: All conditions met
- **WHEN** payment and fulfillment both verify
- **THEN** the right activates with an audit event

### Requirement: Composition and inheritance honesty
Derived resources SHALL preserve parent references, original license terms
and attribution obligations. Inheritance SHALL NOT assume commercial rights
that were never granted; conflicts SHALL be flagged.

#### Scenario: Derivative beyond scope
- **WHEN** a derivative claims training rights its parent license forbids
- **THEN** the composition is flagged conflicting and activation is blocked

### Requirement: Budget honesty
Budget states (proposed/committed/funded/allocated/earned/settled) SHALL be
distinct; unfunded promises SHALL NOT be represented as available money.
Distribution percentages SHALL be declared before purchase.

#### Scenario: Unfunded budget display
- **WHEN** a budget is only proposed
- **THEN** APIs/Marketplace label it unfunded, never available balance
