# Marketplace Specification Delta

## ADDED Requirements

### Requirement: Minimal honest marketplace
The Phase 2 marketplace SHALL list objects with offers showing asking price,
billing unit, currency, included/excluded rights, license duration, seller,
offer version, verification level, availability and delivery policy. The
cheapest offer SHALL NOT be automatically ranked first; comparison SHALL
expose provenance, quality and seller history.

#### Scenario: Object detail
- **WHEN** a buyer opens an object page/API view
- **THEN** all offers for it are shown with rights and delivery terms, with
  no "market value" label on asking prices

### Requirement: Transaction history integrity
History SHALL distinguish asking/accepted/paid/refund-adjusted values where
present and SHALL NOT fabricate trades, volumes or counterparties.

#### Scenario: History view
- **WHEN** completed orders exist
- **THEN** each shows paid price and settlement reference; empty history
  shows none rather than samples

### Requirement: Agent-readable surface
Marketplace data SHALL be available via the same REST API agents use, with
identical visibility rules (private objects/demands excluded from public
listings).

#### Scenario: Agent search
- **WHEN** an agent searches public offers
- **THEN** results match human public listings exactly
