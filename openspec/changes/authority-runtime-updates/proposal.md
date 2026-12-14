# Proposal: authority-runtime-updates

## Why

Milestone 1 shipped a static genesis validator set. A sovereign network must be
able to admit, remove, re-power and rotate validators at runtime under governance
authority, without staking.

## What changes

- Add `Msg` service to `x/authority`: `AddValidator`, `RemoveValidator`,
  `UpdateValidatorPower`, `RotateConsensusKey`.
- Add `Params.authority` (bootstrap governance account; later a governance module).
- Add `EndBlock` reconciliation: desired set vs. applied set → CometBFT validator
  updates, including power-0 removals.
- Add AutoCLI tx commands and keeper unit tests.
- Add an end-to-end localnet test (`localnet.ps1 -Action authority-test`).

## Milestone

Milestone 1 follow-up. Out of scope: equivocation evidence handling, multi-sig
governance, validator metadata registry, per-validator history.

## Impact

- `chain/x/authority`, `chain/app`, `scripts/localnet.ps1`.
- The authority address is a single bootstrap key on devnet; this is documented and
  must be replaced by multi-stakeholder governance before any public network.
