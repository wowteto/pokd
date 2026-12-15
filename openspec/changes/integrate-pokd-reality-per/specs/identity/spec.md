# Identity Specification Delta

## ADDED Requirements

### Requirement: DID-bound actors
Publishers, rights holders, bounty sponsors, verifiers and agents SHALL be
addressed by DIDs (`did:pokd:...`) whose control is proven by chain account
signature and, for verifiers, Ed25519 proof of possession (`x/verification`
registration). The service SHALL NOT invent identities unbound to chain keys.

#### Scenario: Unproven DID claim
- **WHEN** a request claims a DID without a valid signature
- **THEN** the API rejects it

### Requirement: Issuer and party registry reuse
Sponsors/issuers SHALL reuse `x/identity` registration and status. Regulated
issuer profiles SHALL remain unavailable until legal gates close; the service
SHALL surface those profiles as disabled, not silently usable.

#### Scenario: Regulated profile attempt
- **WHEN** an issuer without the regulated profile attempts a regulated action
- **THEN** creation fails with a policy error

### Requirement: No personal data in identity records
Identity-linked records SHALL store DIDs, public keys and status only. Legal
names, contact data and KYC material SHALL remain off-chain in the relevant
provider's systems and SHALL NOT be copied into PER definitions or the
reality graph.

#### Scenario: Profile submission
- **WHEN** a submission embeds personal data fields
- **THEN** the API rejects the payload
