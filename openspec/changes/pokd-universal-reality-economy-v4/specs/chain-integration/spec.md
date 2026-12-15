# Chain Integration Specification Delta

## ADDED Requirements

### Requirement: Existing chain only (Profile D)
Integration SHALL reuse the existing Cosmos chain and modules. No consensus,
block production, validator, account, transaction-format or network changes.
EVM compatibility is **absent** (Phase Zero Profile D); contract deployment
(§13.3 modules) SHALL NOT occur until a future EVM gate passes under a
separate change.

#### Scenario: Adapter EVM method
- **WHEN** a caller invokes getCode/call/estimateGas on the chain adapter
- **THEN** it returns an explicit not-supported error naming Profile D

### Requirement: Adapter completeness for implemented methods
The adapter SHALL implement getChainId, getLatestBlock, submitTransaction,
getReceipt, getLogs (CometBFT tx-search equivalent) and getFinalityStatus
over CometBFT RPC, with no hard-coded chain id, RPC URL or finality
assumptions (all from configuration).

#### Scenario: Configured endpoint
- **WHEN** the service starts with a configured RPC endpoint
- **THEN** chain id/height reflect that endpoint, verified live in tests
  against a fake transport

### Requirement: Indexer checkpoints and reorganization
The indexer SHALL persist checkpoints (height+hash) and SHALL handle a
competing block hash at an applied height by rolling back projections to the
pre-height checkpoint and replaying, recording the reorg event.

#### Scenario: Reorg-shaped feed
- **WHEN** height N arrives with a different hash than applied
- **THEN** projections from the old N are rolled back and N is reapplied

### Requirement: No custody / no false anchoring claims
Anchored records SHALL carry height/tx references; unanchored records SHALL
be labelled off-chain/non-final. A settlement record SHALL NOT be presented
as proof an off-chain payment occurred, and a hash SHALL NOT be presented
as proof of truth/ownership.

#### Scenario: Label check
- **WHEN** any record is returned
- **THEN** its finality label and (if anchored) chain references are present
