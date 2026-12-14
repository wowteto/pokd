# Proposal: pokd-3-per-economy

## Why

POKD 2.0 has a working chain, PER core, mobile verification protocol, economics,
settlement, agents and governance. POKD 3.0 upgrades it into a complete
Programmable Economic Rights Economy: strict rights classification (PER-N/S/P/G/M),
a versioned Rights Object, a transfer/eligibility engine, Genesis
contribution-to-economy flow, a transparent revenue waterfall, portfolio queries,
and legal gates that keep financial/market functions disabled until reviewed.

## What changes

- Documents under `docs/economy/`, `docs/per/`, `docs/legal/`,
  `docs/architecture/`, `docs/testing/` (see tasks).
- PER Rights Object schema 2.0 (backward-compatible optional fields) +
  classification validation in `per/types`.
- `x/rights`: PER-M transfer gate; RightsByHolder portfolio query.
- `x/economics`: eligibility evaluations (proof-count based).
- `x/nodecapital`: explicit tax field in the revenue waterfall.
- This OpenSpec change with capability deltas.

## Out of scope

Public trading of PER-M (disabled by design), real-money pilots (M7/M8 require
external counterparties + legal review), Android closed-loop verification
(tracked separately), IBC/EVM/mainnet.

## Impact

- Additive only: new optional fields, new messages/queries, new records.
- Existing definitions keep identical ids (omitempty encoding).
