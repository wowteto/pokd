# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- Whitepaper 1.0 and six companion documents under `whitepaper/`.
- Apache License 2.0 (`LICENSE`).

- Milestone 0 architecture documentation: README, ARCHITECTURE, CONSENSUS_SPEC,
  PER_SPEC, MOBILE_VERIFICATION_SPEC, NODE_ECONOMICS, GOVERNANCE_SPEC, API_SPEC,
  DATA_MODEL, ROADMAP, SECURITY, THREAT_MODEL, CONTRIBUTING.
- ADR-0001 … ADR-0006 under `docs/adr/`.
- OpenSpec project configuration and change `bootstrap-pokd` with spec deltas for
  consensus, PER, mobile verification, sponsorship, node economics,
  agent authorization and security.
- Upstream baseline verified: Cosmos SDK v0.55.2, CometBFT v0.40.1, OpenSpec 2.x.

### Added (Milestone 1, 2026-12-13)

- `chain/`: Cosmos SDK v0.55.2 / CometBFT v0.40.1 application (`pokdd`) with
  auth, bank, consensus and the custom `x/authority` module.
- `x/authority`: genesis validator set, per-operator power cap, export, unit tests.
- Bank send restriction making `upokd` non-transferable between users.
- `scripts/localnet.ps1`: 4-validator tokenless localnet with an automated
  acceptance test (`height ≥ 5`, 4 validators, power 1 each).
- `scripts/proto-gen.ps1` and buf configuration.
- Toolchain verified: Go 1.27.4, Git 2.56.1, Node 26.15.0, OpenSpec 2.4.0.

### Added (authority runtime updates)

- `x/authority` Msg service: validator admission, removal, power update and
  consensus key rotation, gated by `Params.authority`.
- EndBlock reconciliation of the desired set against the applied powers, including
  power-0 removals.
- AutoCLI tx commands (`pokdd tx authority ...`).
- Keeper unit tests for authorization, duplicates, cap enforcement, rotation and
  applied-set diffs.
- End-to-end proof on a 5-validator devnet: live removal (5 → 4) and re-admission
  (4 → 5) via signed transactions.

### Added (PER Core, Milestone 2)

- `per/` Go module: rights definition types, deterministic CBOR, content ids
  (multibase), lifecycle state machine and composition safety (DAG, depth cap,
  permission intersection, duplicate/conflict/exclusion checks), fully unit-tested.
- `x/identity`: genesis issuer registry with profiles, controller addresses and
  party (holder) controllers.
- `x/rights`: issue, activate, exercise, approve, revoke and compose messages;
  sequence replay protection; approval quorums; query service; AutoCLI.
- `perctl` developer tool for canonical definitions and rights ids.
- Live end-to-end verification: issue → activate → exercise → approved on a
  4-validator devnet (`localnet.ps1 -Action per-test`).

### Added (mobile verification protocol)

- `x/verification`: verifier registry with Ed25519 proof of possession,
  authority-gated tasks/status/disputes, deterministic committee selection,
  canonical attestation bytes, signed attestation verification, quorum tally,
  PoMV records, automatic conflict disputes, query service and AutoCLI.
- Unit tests for registration, assignment, signatures, duplicates, quorum, PoMV,
  conflicts, deadlines, disputes and genesis round trips.
- `mobile/protocol/attestation-format.md` and generated cross-language test
  vectors (`chain/cmd/movctl`).

### Added (complete protocol modules)

- `x/feegrant` wired into the app and ante handler for real sponsored fees.
- `x/sponsorship`: sponsor budgets, epoch quotas, real feegrant allowances,
  usage accounting and propagation of revocation into allowances.
- `x/settlement`: authorized providers, settlement requests, provider-signed
  confirmation/failure, disputes and reconciliation. No custody.
- `x/economics`: externally funded budgets, Goodness Points (no transfer or
  redemption path), contribution proofs, service task lifecycle, and service
  reward rights that settle only via provider-confirmed settlements.
- `x/agent`: principal-bound agents, scoped delegations with amount/op limits,
  approval thresholds with single-use approvals, subset-only re-delegation,
  revocation and audit records.
- `x/governance`: stakeholder bodies, disclosed members, proposals and votes,
  quorum/threshold tally, timelocked execution into `x/authority`, and emergency
  powers with sunset plus oversight ratification.
- Live-network governance test (`localnet.ps1 -Action gov-test`).

### Added (POKD 3.0 / 4.0 increments)

- PER schema 2.0: optional classification and project/entitlement/policy fields
  (byte-identical encoding for legacy definitions), PER-N/S/P/G/M validation.
- `x/rights`: transfer, delegate, revoke-delegation, suspend, resume and settle
  messages; delegation records; RightsByHolder portfolio query; PER-M transfer
  gate (marketplace disabled until legal activation).
- `x/identity`: runtime issuer/party registration and status messages.
- `x/economics`: badges (six Genesis types, proof-gated), authority-recorded
  reputation, and eligibility evaluations (proof-count based).
- `x/nodecapital`: explicit tax/obligation field in the revenue waterfall.
- Universal settlement (no designated payment provider): EVM receipt
  verification over public JSON-RPC, generic HMAC webhook verification, uniform
  confirmation-evidence hashing, gateway endpoints `/evm/confirm` and
  `/webhooks/{providerID}`.
- Go SDK (`sdk/go`) and TypeScript SDK (`sdk/typescript`) for CometBFT RPC; static
  devnet explorer (`explorer/`).
- Android verifier sources (Kotlin, keystore-wrapped Ed25519, on-device commit
  verification, attestation signing) with JVM unit tests; APK builds successfully.
- `chain/cmd/mobilegw` (PC relay gateway), `chain/cmd/movclient` (reference mobile
  client), `scripts/closed-loop.ps1`.
- `node/home`: PC-side Home Node operator daemon (`pokd-home`) with idempotent
  operator-bound on-chain registration, admin-key-protected state changes,
  health and Prometheus metrics endpoints, and unit + live devnet tests.

### Notes

- No audits. No releases. Devnet only. Bootstrap authority keys are still single
  devnet keys and must be replaced by multi-stakeholder governance accounts
  before a public network.
- Android emulator execution is blocked in this environment (no hypervisor
  acceleration and no elevation); the APK builds and its verification logic is
  covered by JVM tests. Physical-device evidence remains pending.
- Known open regression: fee-grant state is not queryable at historical heights
  (see docs/audit blockers B-02).
