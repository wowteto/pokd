# POKD Sovereign L1 Mainnet Deployment & Ceremony Guide

This directory contains production deployment manifests, monitoring rules, systemd units, and multi-party genesis tooling for `pokd-mainnet-1`.

## Architecture Invariants (Verified Against Chain Rules)

- **Tokenless L1**: `x/bank` blocks user-to-user `upokd` transfers; `upokd` exists only for deterministic fee/gas anti-spam (`--minimum-gas-prices=0.0025upokd`) and `x/sponsorship` FeeGrant budgets.
- **No Single-Key Custody**: Mainnet genesis must bind `Params.Authority` across modules to an audited multi-sig / `x/governance` council authority, never to a single hot operator key or `localnet` test account.
- **Cosmovisor Upgrades**: `pokdd` integrates `x/upgrade` (`PreBlocker` + version map persistence). Deploy under `cosmovisor` with `DAEMON_ALLOW_DOWNLOAD_BINARIES=false` so operators always audit and build reproducible binaries (`scripts/build-release.ps1`).
- **Fail-Closed Gateways**: `mobilegw`, `pokd-home`, and `realityd` all refuse non-loopback bindings unless client auth tokens are set. `mobilegw` enforces `-strict-webhooks` and durable `mobilegw-state.json` replay dedupe.
- **PostgreSQL + Non-Custodial Reality**: `realityd` uses Postgres (`-store=postgres`) in compose deployments, never in-memory/dev mocks.

## Genesis Ceremony (`scripts/mainnet-genesis.ps1` / `.sh`)

1. Collect independent validator public keys, operator DIDs, funded gas/sponsorship addresses, and multi-party governance body/member allocations into a signed ceremony manifest JSON (`validators >= 4`, `max_power_bps <= 3000`).
2. Run the ceremony builder:
   - Windows: `powershell -ExecutionPolicy Bypass -File scripts/mainnet-genesis.ps1 -Manifest ceremony.json -OutDir deploy/mainnet/out`
   - Linux/macOS: `bash scripts/mainnet-genesis.sh --manifest ceremony.json --out-dir deploy/mainnet/out`
3. Each validator independently verifies the printed `SHA-256` hash of `genesis.json`, confirms `pokdd genesis validate` + `reconcilectl check` passed with zero findings, and launches `pokdd` via Cosmovisor (`deploy/mainnet/systemd/pokdd-cosmovisor.service`).

## Quick Launch (Turnkey Mainnet / Docker Compose)

- **Multi-validator local/host mainnet (`pokd-mainnet-1`)**: run `powershell -ExecutionPolicy Bypass -File scripts/mainnet.ps1 -Action init` followed by `-Action start` (or `-Action test` to verify blocks, `PER-M` transfers, unlocked `nodecapital` `C/D` flows, and `reconcilectl check`).
- **Docker Compose stack (`deploy/mainnet/`)**:
  1. Copy `deploy/mainnet/.env.example` to `deploy/mainnet/.env` and replace placeholder tokens/passwords.
  2. Customize `deploy/mainnet/evtwebhook-subscriptions.json` as needed.
  3. Mount your initialized `pokd-mainnet-1` `config/genesis.json` & validator keys into `/var/lib/pokd/chain` and run `docker compose up -d` (`pokdd` exposes CometBFT RPC on `0.0.0.0:26657` for internal services `mobilegw`, `evtwebhook`, and `realityd`).
