# PoUC Verification Specification Delta

## ADDED Requirements

### Requirement: Evidence bundles
A PoUC bundle SHALL be a content-addressed set of evidence references (hashes
of captures, sensor readings, media) bound to a reality record. The bundle
hash — not raw evidence — is what verifiers attest to.

#### Scenario: Bundle creation
- **WHEN** a contributor submits evidence for a record
- **THEN** the service stores references only and computes the bundle hash

### Requirement: Signed verifier attestations
Verification SHALL reuse `x/verification`: registered verifiers (proof of
possession) sign canonical attestation bytes over (task, bundle hash, result,
height, nonce). Relayers SHALL NOT be trusted; the Ed25519 signature is the
authority. Mobile devices attest only and hold no BFT voting power.

#### Scenario: Forged attestation
- **WHEN** an attestation signature or nonce is invalid
- **THEN** the chain/service rejects it and it does not count toward quorum

#### Scenario: Quorum reached
- **WHEN** `required_attestations` distinct verifiers submit matching results
- **THEN** the task finalizes into a PoMV record usable by bounties

### Requirement: Dispute window
Finalized PoUC records SHALL remain disputable during the task dispute window
via `MsgOpenDispute`; bounty payout eligibility SHALL respect open disputes.

#### Scenario: Dispute blocks payout
- **WHEN** a dispute is open on the underlying PoMV record
- **THEN** linked bounty rewards cannot transition to payout-eligible until
  the dispute resolves
