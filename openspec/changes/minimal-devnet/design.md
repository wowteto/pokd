# Design: minimal-devnet

## Approach

Start from the official Cosmos SDK v0.55 reference chain (`cosmos/example`, verified
current) and remove every staking-dependent module instead of writing app wiring
from scratch. This keeps the wiring idiomatic and auditable.

## Module set (Milestone 1)

| Module | Included | Reason |
| --- | --- | --- |
| auth | yes | Accounts, signatures |
| bank | yes | Internal `upokd` accounting, send restrictions |
| consensus | yes | Consensus params |
| staking / mint / distribution / slashing / gov / genutil | **no** | Token/staking or staking-coupled |
| feegrant / authz / group / upgrade | later | Added by their own changes |

## Validator set

Static in CometBFT `genesis.json` for Milestone 1 (4 validators, power 1 each).
`x/authority` (dynamic set, evidence, rotation) is the next change. No gentx, no bond.

## Genesis assembly

A PowerShell script (Windows dev environment) builds a shared genesis:

1. `pokdd init` per node (creates keys, configs).
2. `pokdd keys add validator` per node.
3. `pokdd genesis add-genesis-account` for each account with a devnet-only `upokd`
   balance (used only for fees/accounting, non-transferable).
4. Validator entries are copied from each node's `priv_validator_key.json` into
   CometBFT genesis validators.
5. Genesis is distributed; peers and ports are configured; nodes start.

A cross-platform Go helper may replace the script later; the script is the M1 tool.

## Send restriction

Bank keeper is constructed with a send restriction that:

- allows transfers to/from module accounts (fees, future settlement),
- rejects user-to-user transfers of `upokd`.

This is an accounting constraint, not a currency. Exact SDK v0.55 constructor is
verified against the pinned source during implementation.

## Testing

- `go test ./...` for app-level unit tests (genesis, send restriction).
- `scripts/localnet.ps1 -Test` boots 4 nodes, waits for height ≥ 5, verifies
  `/status` and `/validators` (exactly 4, each power 1), then stops.
- Test evidence is recorded in the change.

## Security

- No staking means no economic security; documented in CONSENSUS_SPEC.md (threat C2).
- Consensus keys are devnet-only and generated locally; never reuse.
- Send restriction must be tested both for the block case and the allowed module case
  (threat: silent transferability).
