# Chain Integration Specification Delta

## ADDED Requirements

### Requirement: Anchoring via existing modules only
The Reality service SHALL anchor commitments through existing Cosmos module
messages (`x/rights` PER lifecycle, `x/verification` attestations,
`x/economics` budgets/tasks, `x/settlement` evidence). It SHALL NOT require a
chain fork, new consensus software, or changes to validator/node/account/block
software.

#### Scenario: Anchor a registry record
- **WHEN** a media reference is registered
- **THEN** the service issues it via `MsgIssueRight` and stores the returned
  `rights_id` with the anchoring height and tx hash

#### Scenario: Chain unavailable
- **WHEN** the chain RPC is unreachable during anchoring
- **THEN** the record stays `off-chain / non-final` and anchoring is retried
  with the same idempotency key, never duplicated

### Requirement: Anchor traceability
Every anchored record SHALL carry `chain_height`, `tx_hash` and the relevant
on-chain id (`rights_id`, `task_id`, `settlement_id`), so any UI claim can be
verified against the chain.

#### Scenario: Verify from UI
- **WHEN** a user opens an anchored record
- **THEN** the API returns its chain references and they resolve via chain
  queries (`x/rights` by id/holder)

### Requirement: Indexer projection
The service SHALL maintain its read model from CometBFT Tx events plus its own
anchoring writes. The projection SHALL be rebuildable from genesis/height 0
without data loss beyond the rebuild window.

#### Scenario: Rebuild after DB loss
- **WHEN** the service DB is dropped and rebuilt
- **THEN** anchored records are reconstructed from chain state and the
  service event log
