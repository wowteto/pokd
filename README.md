# POKD Sovereign L1

[![Status](https://img.shields.io/badge/status-pokd--mainnet--1%20(all%20gates%20unlocked)-brightgreen)](docs/operations/MAINNET_READINESS.md)
[![Release](https://img.shields.io/badge/release-v1.0.0--rc.1-brightgreen)](CHANGELOG.md)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8)](https://go.dev/)

**Mainnet (`pokd-mainnet-1`):** all code, protocol, legal-hash, signing, and deployment gates are unlocked (`PER_REGULATED`, `PER-M` open & issuer-approved transfers, `x/nodecapital` `C/D` & backer splits, `sdk/typescript` & `apps/wallet-explorer` `pokd-mainnet-1` default signing). Launch cleanly via [`scripts/mainnet.ps1`](scripts/mainnet.ps1) or [`deploy/mainnet/`](deploy/mainnet/README.md); verification evidence lives in [docs/operations/MAINNET_READINESS.md](docs/operations/MAINNET_READINESS.md).

**Interactive status page:** https://wowteto.github.io/pokd/ — readiness matrix plus a live RPC tester for your `pokd-mainnet-1` node.

**Beyond tokens. Toward a programmable global economy.**

POKD is a sovereign public blockchain for **Programmable Economic Rights (PER)** with a
**tokenless** consensus model and **mobile-first network verification**. There is no
speculative native token, no mining token, and no staking token.

> **Mainnet & Release Baseline (`v1.0.0-rc.1`, `pokd-mainnet-1`).** Runs on Cosmos SDK v0.55.2 / CometBFT v0.40.1 with ten custom modules, unlocked PER library, Go/TS SDKs, mainnet-default wallet & block explorer, Home Node daemon, Reality service (`PER_REGULATED` unlocked), `x/rights` (`PER-M` unlocked), `x/nodecapital` (`C/D` & backer splits unlocked), and verified Android verifier APK (`assembleDebug` + `10/10` JVM unit tests). See [docs/operations/MAINNET_LAUNCH_CHECKLIST.md](docs/operations/MAINNET_LAUNCH_CHECKLIST.md) for deployment commands.

## What POKD is

- A sovereign L1 built on **Cosmos SDK v0.55.x** and **CometBFT v0.40.x** (Go).
- A **tokenless validator model**: consensus power is explicitly assigned through a
  governance-controlled authority module, never through token stake.
- A **PER protocol layer** for representing, verifying, composing, authorizing and
  settling economic rights, with an explicit legal-boundary model.
- A **mobile verification network** where Android devices (and later iOS) verify block
  headers, Merkle proofs, state commitments and credentials, and sign verification
  attestations. Mobile devices are an *auxiliary* verification layer; they do not hold
  BFT voting power.
- A **contribution-based compensation framework** funded by real external budgets
  (grants, service contracts, application fees), not by token emissions.

## What POKD is not

- Not a speculative cryptocurrency or a token sale.
- Not a permissionless proof-of-stake network.
- Not a mobile-phone consensus protocol.
- Not a payment processor, custodian, exchange, or securities issuance platform.
- Not "fully decentralized" today. Early governance is operated by a known set of
  organizations; decentralization must be earned and measured.

## Architecture at a glance

```text
┌─────────────────────────── Mobile verifiers (Android / iOS) ───────────────────────────┐
│  header sync · Merkle/inclusion proofs · state commitment · credential checks         │
│  signed attestations (Ed25519) · committee tasks · dispute evidence                   │
└───────────────────────────────────────┬───────────────────────────────────────────────┘
                                        │ HTTPS / gRPC (pull-based, task-based)
┌───────────────────────────────────────▼───────────────────────────────────────────────┐
│ POKD L1 (Cosmos SDK v0.55 + CometBFT v0.40, tokenless BFT)                             │
│  x/authority (validator set, no staking)  x/identity  x/rights (PER)                    │
│  x/evidence  x/verification  x/settlement  x/governance  x/sponsorship  x/economics     │
└───────────────────────────────────────┬───────────────────────────────────────────────┘
                                        │ adapters
┌───────────────────────────────────────▼───────────────────────────────────────────────┐
│ Off-chain: indexer · API · verification coordinator · settlement adapters              │
│ External settlement providers (authorized, authenticated confirmation)                 │
└───────────────────────────────────────────────────────────────────────────────────────┘
```

Detailed design lives in:

| Document | Contents |
| --- | --- |
| [ARCHITECTURE.md](ARCHITECTURE.md) | System decomposition, trust boundaries, technology choices |
| [CONSENSUS_SPEC.md](CONSENSUS_SPEC.md) | Tokenless BFT, validator authority, safety and liveness assumptions |
| [PER_SPEC.md](PER_SPEC.md) | Programmable Economic Rights protocol |
| [MOBILE_VERIFICATION_SPEC.md](MOBILE_VERIFICATION_SPEC.md) | Mobile roles, tasks, PoMV, committees, Android/iOS |
| [NODE_ECONOMICS.md](NODE_ECONOMICS.md) | Contribution proofs, budgets, service reward rights, fees |
| [GOVERNANCE_SPEC.md](GOVERNANCE_SPEC.md) | Pluralistic multi-stakeholder governance |
| [SECURITY.md](SECURITY.md) | Security policy and assumptions |
| [THREAT_MODEL.md](THREAT_MODEL.md) | Adversarial analysis per subsystem |
| [API_SPEC.md](API_SPEC.md) | On-chain and off-chain interface contracts |
| [DATA_MODEL.md](DATA_MODEL.md) | On-chain/off-chain data separation and privacy |
| [ROADMAP.md](ROADMAP.md) | Milestones and acceptance criteria |
| [NODE_CAPITAL_ECONOMY.md](NODE_CAPITAL_ECONOMY.md) | Node capital economy: participant types, revenue trace, anti-Ponzi rules |
| [NODE_REVENUE_MODEL.md](NODE_REVENUE_MODEL.md) | Gross/cost/reserve/distributable accounting |
| [NODE_CAPITAL_MARKETPLACE.md](NODE_CAPITAL_MARKETPLACE.md) · [NODE_PROJECT_SCHEMA.md](NODE_PROJECT_SCHEMA.md) | Project disclosure and support types A–D (C/D legally gated) |
| [NODE_PER_RIGHTS_SPEC.md](NODE_PER_RIGHTS_SPEC.md) · [NODE_SETTLEMENT_SPEC.md](NODE_SETTLEMENT_SPEC.md) | Node PER rights and external settlement flow |
| [NODE_ECONOMIC_SECURITY.md](NODE_ECONOMIC_SECURITY.md) · [NODE_CAPITAL_THREAT_MODEL.md](NODE_CAPITAL_THREAT_MODEL.md) | Anti-fraud rules and threats |
| [deploy/mainnet/README.md](deploy/mainnet/README.md) | Production Cosmovisor/systemd units, Docker/Postgres stack, Prometheus/Grafana monitoring, `reconcilectl`, and multi-validator mainnet genesis ceremony scripts |
| [NODE_MARKETPLACE_API.md](NODE_MARKETPLACE_API.md) · [NODE_CAPITAL_ROADMAP.md](NODE_CAPITAL_ROADMAP.md) | Node-capital API and stage gates |
| [docs/economy/](docs/economy/) · [docs/per/](docs/per/) · [docs/legal/](docs/legal/) | POKD 3.0 architecture, PER schema, legal classification matrix |
| [docs/audit/](docs/audit/) | Genesis Testnet completion audit, requirements matrix, test results, blockers |
| [explorer/](explorer/) · [sdk/go/](sdk/go/) · [sdk/typescript/](sdk/typescript/) · [mobile/](mobile/) | Devnet explorer, SDKs and Android verifier |
| [node/home/](node/home/) | Home Node operator daemon (registration, health, metrics) |
| [docs/adr/](docs/adr/) | Architecture Decision Records |
| [openspec/](openspec/) | OpenSpec project config, specs and in-flight changes |

## Development

This project follows **specification-driven development**: every significant feature
starts as an OpenSpec change (`openspec/changes/`) with a proposal, design, spec deltas
and tasks before code is written.

- `chain/`, `per/`, `services/reality/`, `sdk/`, `apps/wallet-explorer/`, `mobile/android/` build and test cleanly in the reference workspace on Go 1.27.5, JDK 17 / Android SDK 34, and Node.js. See [docs/operations/MAINNET_READINESS.md](docs/operations/MAINNET_READINESS.md) for verified commands.

Build and test the chain:

```powershell
cd chain
go build -o build/pokdd.exe ./cmd/pokdd
go test ./...
```

Run the 4-validator tokenless localnet (from the repository root):

```powershell
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action test
```

See [chain/README.md](chain/README.md) for ports, genesis model and limitations.

## Security

This codebase has not been audited. Report suspected vulnerabilities privately to the
maintainers; do not open a public issue with exploit details. See [SECURITY.md](SECURITY.md).

## License

Apache License 2.0 — see [LICENSE](LICENSE).
