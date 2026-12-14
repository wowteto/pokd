# POKD Roadmap

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md). Status labels:

- **Implemented** — running code with tests in this repository.
- **In development** — code exists but is incomplete or unverified end-to-end.
- **Planned** — specified, not built.
- **Experimental** — built but security properties not established.
- **Research required** — open problem; no protocol commitment.

No dates are promised. A milestone closes only with reproducible evidence.

## M0 — Architecture and security audit

| Item | Status | Evidence |
| --- | --- | --- |
| Repository/architecture specs and OpenSpec changes | Implemented | `openspec/changes/`, root specs |
| Independent security audit | Planned | none performed |
| Legal classification review | Research required | matrix exists; no counsel opinion |

## M1 — PER Core

| Item | Status |
| --- | --- |
| Rights object, canonical encoding, ids, validation | Implemented |
| Lifecycle state machine | Implemented |
| Issuance authorization, revocation, delegation, suspend/resume/transfer/settle | Implemented |
| Double-exercise/settlement protections | Implemented |
| Commitment-holder exercise (selective disclosure) | Planned |

## M2 — Project Registry

| Item | Status |
| --- | --- |
| Node/project registries, disclosure hashes, support intents | Implemented (`x/nodecapital`) |
| Equipment registry as a first-class record | In development (services/region fields today) |
| Contract reference registry with legal review gates | Implemented (hashes + gates) |

## M3 — Contract-to-Settlement

| Item | Status |
| --- | --- |
| Funded work orders, evidence, acceptance, PER rights | Implemented |
| External settlement with provider confirmation | Implemented (mock provider; adapters for EVM/webhook rails) |
| Real commercial customer/provider | Planned (requires external parties) |

## M4 — Genesis Participation

| Item | Status |
| --- | --- |
| Contribution Proofs, GP, badges, eligibility | Implemented (chain side) |
| Genesis Task Board product layer | In development |
| Android client | In development — sources complete, APK builds, JVM tests pass; device/emulator verification blocked in this environment |
| Mobile verification chain protocol (tasks, attestations, PoMV, disputes) | Implemented |
| PoMV committee security | Experimental |

## M5 — Agent Economy

| Item | Status |
| --- | --- |
| Agent identity, delegation, limits, approvals, audit | Implemented (`x/agent`) |
| Agent service contracts and settlement | Planned |
| Agent runtime safety (prompt injection etc.) | Research required |

## M6 — Distributed Infrastructure

| Item | Status |
| --- | --- |
| Home Node operator daemon | Implemented (`node/home`) |
| Edge/GPU/storage service execution | Planned |
| Independent validator operators | Planned (admission process exists) |
| Network monitoring | Planned |

## M7 — Node Capital Marketplace

| Item | Status |
| --- | --- |
| Project registry, disclosure, legal gates, revenue ledger, performance | Implemented |
| Real capital-support pilots (types B/C/D) | Planned — blocked on legal review |
| Public investment features | Not planned before review; currently disabled |

## M8 — Rights Marketplace and Regulated Activation

| Item | Status |
| --- | --- |
| Transfer eligibility and PER-M code gate | Implemented (transfers disabled) |
| Read-only/sandbox marketplace | Planned |
| Jurisdiction-aware access, valuation engine | Planned |
| Regulated market integrations | Research required + legal review |

## Governance

| Item | Status |
| --- | --- |
| Bodies/members/proposals/votes/timelock/emergency | Implemented |
| Multi-party authority key ceremony | Planned |
| Public testnet operations | Planned |

## Current irreversible constraints

No token issuance, no staking, no public financial marketplace, no custody, no
claim of decentralization or audit that has not occurred.
