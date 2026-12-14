# Proposal: minimal-devnet

## Why

Milestone 1 of ROADMAP.md: prove that a sovereign POKD chain can produce finalized
blocks with a **tokenless** validator set. No staking, no native asset purchase, no
inflationary rewards.

## What changes

- Scaffold `chain/` as a Cosmos SDK v0.55.2 + CometBFT v0.40.1 application.
- Include only the modules needed for a devnet: auth, bank, consensus.
- Exclude staking, mint, distribution, slashing, gov and genutil from the app.
- Install a bank send restriction so `upokd` is non-transferable between users.
- Configure `pokd` bech32 prefixes and zero minimum gas prices.
- Add a 4-validator localnet script that creates genesis without gentx/staking.
- Add an integration test that boots the network, asserts block production and
  finality, and asserts the validator set is exactly the 4 genesis validators.

## Milestone

Milestone 1. Out of scope: `x/authority` runtime updates, PER modules, mobile
client, sponsorship, governance module, IBC, EVM.

## Impact

- New: `chain/`, `scripts/localnet.ps1`, devnet docs.
- No existing code affected.
