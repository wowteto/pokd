# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [1.0.0-rc.1] - 2026-12-18

### Added & Hardened (Mainnet Engineering Release Candidate)

- **Upgradeability & Consensus Export (`chain/app/`, `chain/cmd/pokdd/`)**: Wired `x/upgrade` (`PreBlocker`, store loaders, version map persistence), live CometBFT validator export in `ExportAppStateAndValidators`, and non-zero default minimum gas prices (`0.0025upokd`).
- **Module Authorization, Rotation & Rollback (`chain/x/*`)**: Added explicit `MsgRotateAuthority` (`new_authority == confirm_new_authority`) and `Query/Params` across all 10 modules while preventing silent authority overrides in `MsgUpdateParams`; added `x/identity` payment-address binding (`MsgBindPaymentAddress` + `Query/PartyByPaymentAddress`); enforced action mandates, voter snapshots, and emergency rollback on expiration/rejection in `x/governance`.
- **Settlement & Economics Hardening**: Enforced `IsPaused` across settlement/economics/nodecapital/rights settlement flows; verified party identity binding (`MatchesPartyRef`) on payees & payers; added exact ERC-20 `Transfer` event log + confirmation verification in `services/settlement-adapters/evm.go` and pinned-contract checks in `mobilegw`.
- **Scalability & Replay Resistance**: Fixed `x/sponsorship` account-level budget reservation accounting & `x/feegrant` delta sync; hardened `x/verification` (reject conflicting 1-1 dispute ties, monotonic verifier nonces, 256-block rolling hash window, indexed `EndBlock` task expiry) and `x/agent` (dynamic `x/identity.IsController`, ancestor expiration checks, `O(children)` cascade revocation).
- **Daemons, Reality, SDKs & Frontends**: Added durable atomic state + `txMu` serialization + non-blocking `/tasks/next` + strict webhook mode to `mobilegw`; added reconnect backoff, bounded async per-subscription queues, and redirect-disabled `http.Client` to `evtwebhook`; failed closed on non-loopback `pokd-home` and `realityd` startup without auth keys; eliminated `HumanApproved` bypass, cross-offer quote substitution, empty-actor bypasses, and lock races in `services/reality`; fixed Bech32 checksum validation in `sdk/typescript/wallet.js`, fee/granter/new msg builders in `sdk/typescript/tx.js`, `.innerHTML` XSS sinks in `explorer/app.js` and `apps/wallet-explorer/index.html`, `/cosmos.bank.v1beta1.MsgSend`, `serve.mjs` `path.relative` guard, and Android `X-POKD-Token`, nonce persistence, and `last_commit` height alignment.
- **Mainnet Operations & Reconciliation**: Added `chain/cmd/reconcilectl` cross-module audit CLI, `deploy/mainnet/` (Dockerfile, compose/Postgres, Cosmovisor/systemd units, Prometheus alerts, Grafana dashboard), and `scripts/mainnet-genesis.ps1` / `.sh`.
- **Feature & Signing Unlocks + Turnkey Mainnet Launch (`pokd-mainnet-1`)**: Unlocked `PER_REGULATED` issuance (`services/reality`), `PER-M` (`IssuerApproved` & `FreeWithPolicy`) marketplace transfers (`per/types` + `chain/x/rights`), `x/nodecapital` `C/D` projects & backer revenue splits without mandatory `LegalReviewHash` gating, and `pokd-mainnet-1` default signing in `sdk/typescript`, `apps/wallet-explorer`, and `explorer`; fixed `deploy/mainnet/docker-compose.yml` RPC binding + added `.env.example` / `evtwebhook-subscriptions.json` and turnkey 4-validator `scripts/mainnet.ps1` launcher; rebuilt & verified `mobile/android` (`testDebugUnitTest` 10/10 + `assembleDebug`) on JDK 17 / Android SDK 34.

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
