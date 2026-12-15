# dApp Specification Delta

## ADDED Requirements

### Requirement: Reality views on existing wallet patterns
The dApp SHALL extend the Wallet/Explorer patterns (network switcher, explicit
signing confirmation, keystore import/export) with Reality pages: registry
browse/detail, graph neighbourhood, PoUC evidence viewer, bounty board, and
PER portfolio. Keys SHALL never leave the client; the service/dApp SHALL NOT
custody user keys or funds.

#### Scenario: Create wallet and register
- **WHEN** a user creates a wallet in the dApp and registers a reference
- **THEN** signing happens only after explicit confirmation and the record
  shows its anchor state

### Requirement: Verbatim finality and evidence language
The dApp SHALL render finality labels (`anchored` with height/tx links, or
`off-chain / non-final`) and settlement-evidence wording exactly as returned
by the API. It SHALL NOT upgrade labels client-side.

#### Scenario: Unanchored record view
- **WHEN** a record is not yet anchored
- **THEN** the page shows `off-chain / non-final` prominently

### Requirement: Network honesty
Network configuration SHALL come from the TS SDK `networks.js` (no hard-coded
RPCs in pages). Mainnet signing SHALL remain disabled until launch gates
close; the public testnet SHALL be labelled single-host beta.

#### Scenario: Mainnet selection
- **WHEN** a user selects the reserved mainnet network
- **THEN** signing controls stay disabled with an explanatory notice
