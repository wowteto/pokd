# Pricing Specification Delta

## ADDED Requirements

### Requirement: Explicit billing unit
Every offer SHALL specify pricing model (MVP: FIXED, PER_UNIT; QUOTED via
quote records), price, currency and billing unit (e.g. USD per image, per
API request, per completed task). A price without a unit SHALL be invalid; a
price without a rights scope SHALL be incomplete and rejected.

#### Scenario: Missing unit
- **WHEN** an offer omits billingUnit
- **THEN** creation fails validation

### Requirement: Price field separation
Asking price, accepted quote, actual paid price, refund-adjusted value and
seller-reported value SHALL be distinct fields. Asking price SHALL NEVER be
labelled market/fair value by API or marketplace copy.

#### Scenario: Paid order
- **WHEN** an order completes
- **THEN** paidPrice differs from askingPrice fields and both are reported

### Requirement: No fair-price oracle
The service SHALL NOT claim to prove objective price fairness. PoUC-Pricing
MAY verify signature, version consistency, unit/rights completeness and
transaction evidence, and SHALL flag wash-trading indicators without
certifying fairness.

#### Scenario: Pricing check output
- **WHEN** a pricing verification runs
- **THEN** output lists evidence checked and explicitly excludes fairness
