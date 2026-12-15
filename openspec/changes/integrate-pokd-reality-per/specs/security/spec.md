# Security Specification Delta

## ADDED Requirements

### Requirement: Key and secret handling
Service signing keys SHALL be labelled `off-chain` and stored outside the
repo (env/secret files with documented rotation). Webhook secrets SHALL be
per-provider. No secret, private key, or raw evidence SHALL be committed.

#### Scenario: Leak scan
- **WHEN** the change is reviewed
- **THEN** no keys/secrets appear in git history or fixtures beyond clearly
  marked test vectors

### Requirement: Replay and duplication resistance
Anchoring, attestation, bounty and settlement flows SHALL combine chain
nonces/`action_seq`, single-use consumption registries, and API idempotency
keys so retries and replays cannot double-apply.

#### Scenario: Replayed callback
- **WHEN** a provider webhook or anchor retry repeats a consumed operation
- **THEN** it is rejected or deduplicated without state change

### Requirement: Honest claims and portal hygiene
Docs, API and dApp SHALL NOT claim: EVM compatibility of POKD, mainnet status,
independent audit, legal enforceability, real customers/payments, or that a
hash proves truth / settlement proves payment. Testnet limitations and open
gates (S1, C1, L2–L5) SHALL be linked where status is shown.

#### Scenario: Status page copy
- **WHEN** the dApp shows network status
- **THEN** it labels the testnet as single-host beta and does not present
  pre-alpha releases as mainnet
