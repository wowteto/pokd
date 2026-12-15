# Bounty Specification Delta

## ADDED Requirements

### Requirement: Bounty structure
Bounties SHALL record bountyId, requesterId, demandId, taskDescription,
requirements, quantity, price, billingUnit, currency, budgetStatus,
fundingReference, rightsGranted, submissionFormat, qualityCriteria,
verificationPolicy, deadline and status (DRAFT→OPEN→CLAIMED→SUBMITTED→
VERIFYING→ACCEPTED→EARNED→SETTLED +REJECTED/DISPUTED/CANCELLED/EXPIRED).

#### Scenario: Funded bounty opened
- **WHEN** a bounty with verified funding is published
- **THEN** it appears as OPEN with funding reference and rights terms

### Requirement: No fabricated funding
Unfunded bounties SHALL be labelled UNFUNDED and SHALL NOT advertise
guaranteed payment. Acceptance SHALL NOT be automatic on submission;
rejection SHALL carry explicit reasons; duplicate submissions SHALL be
detected.

#### Scenario: Unfunded challenge
- **WHEN** a community challenge has no funding reference
- **THEN** UI/API label it UNFUNDED with no payment promise

#### Scenario: Duplicate submission
- **WHEN** the same evidence is submitted twice
- **THEN** the second is rejected as duplicate

### Requirement: Evidence-based settlement
EARNED→SETTLED transitions SHALL require verification outcomes and bind
settlement evidence (payment-adapters spec). Rights terms SHALL be disclosed
before work begins.

#### Scenario: Settled bounty
- **WHEN** a verified submission earns and settles
- **THEN** the bounty links reward and settlement references
