# Proof of Fulfillment Specification Delta

## ADDED Requirements

### Requirement: Fulfillment records
Fulfillment records SHALL record fulfillmentId, orderId, offerId, objectId,
deliveryHash, deliveryTimestamp, deliveryMethod, buyerAcknowledgment,
sellerAttestation, verifierAttestations, verificationPolicy and status.
PoF SHALL be evaluated separately from PoUC (§7.4): PoF asks whether the
purchased commitment was fulfilled.

#### Scenario: Delivery recorded
- **WHEN** a seller delivers and submits the delivery hash
- **THEN** the fulfillment enters DELIVERED and awaits the offer's policy check

### Requirement: Fulfillment models
Offers SHALL declare one model: AUTOMATIC, BUYER_ACKNOWLEDGED,
INDEPENDENTLY_VERIFIED, MILESTONE, or USAGE_METERED. A successful HTTP
response alone SHALL NOT prove correctness, utility, or legal authorization.

#### Scenario: Buyer-ack model
- **WHEN** delivery occurs under BUYER_ACKNOWLEDGED
- **THEN** completion requires the buyer's acknowledgment record

#### Scenario: Failed delivery
- **WHEN** the delivered hash does not match the ordered commitment
- **THEN** fulfillment is REJECTED and linked rights do not activate

### Requirement: Rights activation link
Fulfillment completion SHALL be a precondition for PER activation when the
offer/policy requires it; failure SHALL leave rights pre-ACTIVE and surface a
refund/dispute path with references.

#### Scenario: Fulfillment failure
- **WHEN** verification rejects delivery
- **THEN** the order shows the failure reason and a refund reference can be
  recorded
