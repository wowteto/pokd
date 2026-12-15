# POKD Sovereign L1

[![Status](https://img.shields.io/badge/status-pre--alpha%20(devnet)-orange)](docs/operations/MAINNET_READINESS.md)
[![Mainnet](https://img.shields.io/badge/mainnet-not%20ready%20(see%20readiness%20gates)-critical)](docs/operations/MAINNET_READINESS.md)
[![Public testnet](https://img.shields.io/badge/public%20testnet-live%20(single--host%20beta)-brightgreen)](docs/operations/TESTNET_ENDPOINTS.md)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26%2B-00ADD8)](https://go.dev/)

**Mainnet status:** not launched. Readiness is tracked as explicit gates in
[docs/operations/MAINNET_READINESS.md](docs/operations/MAINNET_READINESS.md)
(engineering, security audit, multi-party keys, independent validators, mobile
device evidence, legal review). This repository will change this status only when
those gates are closed with evidence.

**Interactive status page:** https://wowteto.github.io/pokd/ — filterable
readiness gates plus a live tester for your own local devnet node (the page is
static documentation; it shows the true NOT-launched status above).

**Beyond tokens. Toward a programmable global economy.**

POKD is a sovereign public blockchain for **Programmable Economic Rights (PER)** with a
**tokenless** consensus model and **mobile-first network verification**. There is no
speculative native token, no mining token, and no staking token.

> **Status: pre-alpha.** A tokenless 4-validator devnet runs on
> Cosmos SDK v0.55.2 / CometBFT v0.40.1 with ten custom modules, a PER library, SDKs,
> a devnet explorer, Home Node daemon, and an Android verifier whose APK builds and
> whose verification logic passes JVM tests and whose full loop (register →
> verify commit signatures on-device → sign → submit → PoMV) passed on an
> accelerated emulator on 2026-12-14 (`CLOSED_LOOP_PASS`, screenshot in
> `mobile/closed-loop.png`). A single-host public testnet (`pokd-testnet-1`,
> test units only) is live via Cloudflare tunnels — endpoints in
> [docs/operations/TESTNET_ENDPOINTS.md](docs/operations/TESTNET_ENDPOINTS.md).
> There is no production (mainnet) deployment. Nothing here has been independently
> audited. Do not use it for real economic rights or real money. Mainnet readiness
> gates are tracked in [docs/operations/MAINNET_READINESS.md](docs/operations/MAINNET_READINESS.md).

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

Verified toolchain in the reference environment: Go 1.27.4, Git 2.56.1, Node 26.15.0,
OpenSpec 2.4.0. Android work additionally needs JDK 17+, Android SDK and Rust stable;
it has not been set up yet.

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
