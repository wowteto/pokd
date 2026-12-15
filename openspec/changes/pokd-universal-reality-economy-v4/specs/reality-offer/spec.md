# Reality Offer (ROFFER-1) Specification Delta

## ADDED Requirements

### Requirement: Offers are separate from objects
An offer SHALL be its own entity referencing an object, with offerId,
sellerId, sellerAuthorityReference, offerVersion, licenseTemplateId,
rightsGranted, delivery terms and expiration. One object MAY have many offers
from different authorized sellers.

#### Scenario: Two sellers, one object
- **WHEN** two authorized sellers publish offers for the same object
- **THEN** both offers are listed independently

### Requirement: Signed offer versions
Each offer version SHALL be Ed25519-signed by the seller over canonical offer
content (domain-separated). Price changes SHALL create a new version; unsigned
or stale-version offers SHALL NOT be purchasable.

#### Scenario: Tampered price
- **WHEN** an offer payload is modified after signing
- **THEN** signature verification fails and the offer is rejected

#### Scenario: Withdraw
- **WHEN** a seller withdraws an offer with a valid signature
- **THEN** it leaves ACTIVE state and new orders against it fail

### Requirement: Quote records
Quoted pricing SHALL produce a signed quote with its own expiry; expired
quotes SHALL NOT be orderable.

#### Scenario: Expired quote
- **WHEN** an order references an expired quote
- **THEN** the order is rejected
