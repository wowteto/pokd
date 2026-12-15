# PER Contract Boundary Specification Delta (Profile D)

## ADDED Requirements

### Requirement: No on-chain contracts in this change
Phase Zero proved the chain has no EVM (Profile D:
`openspec/handoff/evm-compatibility-report.md`). This change SHALL NOT deploy,
write, or depend on Solidity/EVM contracts on POKD. The contract surface is
the PER application interface (`x/rights` messages) plus signed off-chain
attestations.

#### Scenario: Contract request
- **WHEN** a feature would require an on-chain contract
- **THEN** it is implemented as PER interface calls + signed attestations, or
  deferred to a separate EVM proposal

### Requirement: Finality labelling
Every reality record SHALL carry a finality label: `anchored` (commitment
accepted by the chain at a stated height) or `off-chain / non-final`
(service-signed only). Labels SHALL be returned by the API and rendered
verbatim by clients.

#### Scenario: Unanchored record
- **WHEN** a record exists only in the service DB
- **THEN** responses show `off-chain / non-final` and no anchor references

### Requirement: Optional EVM sidecar process
Any future minimal-EVM capability SHALL be proposed as a separate OpenSpec
change with its own compatibility report and founder approval. It SHALL NOT be
implemented implicitly by this change, and no copy may claim POKD is
EVM-compatible before such a change ships and is verified.

#### Scenario: Marketing review
- **WHEN** dApp or docs copy mentions EVM
- **THEN** it states POKD itself has no EVM and external EVM receipts are
  settlement evidence only
