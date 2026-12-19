# Internal Security Review (`gosec` + Manual Hardening)

Date: 2026-12-18 · Tool: `gosec` (`-exclude-generated`) · Toolchain: `go1.27.5`

Scope: all hand-written Go across all 6 modules (`chain/app`, `chain/cmd`, `chain/x`, `per`, `sdk/go`, `services/settlement-adapters`, `node/home`, `services/reality`), generated `.pb.go` excluded.

**This is an internal self-review and static scan (`gosec` + manual hardening), not an independent third-party security audit.** Commissioned third-party audit (`S1`) is an external organizational step outside repository automation.

## Verified Scan Results (2026-12-18)

| Scope | Files | Lines | `#nosec` (justified) | Issues |
| --- | ---: | ---: | ---: | ---: |
| `per` | 6 | 983 | 0 | **0** |
| `sdk/go` | 3 | 211 | 0 | **0** |
| `services/settlement-adapters` | 5 | 664 | 0 | **0** |
| `node/home` | 4 | 547 | 2 | **0** |
| `services/reality` | 23 | 5,491 | 11 | **0** |
| `chain` (`./app/...`, `./cmd/...`, `./x/...`) | 86 | 18,511 | 39 | **0** |

CI enforces `gosec -exclude-generated` on every PR and push across all 6 modules (`.github/workflows/ci.yml`).

## Key Hardening & Remediations Completed (2026-12-18)

- **Substrate & Upgrade Safety (`chain/`)**: Wired `x/upgrade` (`PreBlocker`, store loaders, version map persistence), live CometBFT validator export in `ExportAppStateAndValidators`, non-zero default `min_gas_prices=0.0025upokd`, and cross-module reconciliation tool (`chain/cmd/reconcilectl`).
- **Consensus & Module Authorization (`chain/x/*`)**:
  - Two-part `MsgUpdateParams` (forbids silent authority mutation) paired with explicit `MsgRotateAuthority` (`new_authority == confirm_new_authority`) across all 10 modules.
  - `x/governance`: action-mandate scoping (`BodyAllowsAction`), rollback snapshots (`EmergencySnapshotRecord`) upon `RatifyEmergency(false)` or `EndBlock` expiry, `EligibleVoters` genesis persistence, `UpgradeKeeper`/`SettlementKeeper` integration.
  - `x/settlement`, `x/economics`, `x/nodecapital`, `x/rights`: enforced `IsPaused` settlement gates, identity-bound party/payment-address matching (`MatchesPartyRef`), `ERC-20` exact Transfer event verification in `services/settlement-adapters/evm.go` and `mobilegw` contract pinning.
  - `x/sponsorship`, `x/verification`, `x/agent`: account-level reservation tracking & feegrant delta sync; strict `ResolveDispute` tie rejection (never picks `"invalid"` lexicographically), monotonic per-verifier nonces, 256-block rolling hash window (`BeginBlock`), `O(expired)` deadline index (`EndBlock`); dynamic `x/identity.IsController` lookup, parent expiry checks, and `O(children)` indexed cascade revocation in `x/agent`.
- **Daemons, Reality Service, SDKs & Frontends**:
  - `mobilegw`: atomic durable JSON state file (`tasks`, `consumedEVMHashes`, bounded `seenWebhookEvents`), `txMu` sequence serialization, non-blocking `handleNextTask`, allowlisted RPC query parameters (`height`, `page`, `per_page`), strict webhook timestamp/event-id mode, and `*big.Int` precision parsing.
  - `evtwebhook`: WebSocket close detection with exponential-backoff reconnect, bounded async per-subscription queues, redirect-disabled `http.Client`, `X-POKD-Timestamp` signing header.
  - `services/reality`: eliminated client-controlled `HumanApproved` bypass (requires authenticated owner), bound `quote.OfferID == offer.ID`, closed empty-actor `ExerciseRight`/`RevokeRight`/`SettleRight` gaps, overflow-safe quantity/limit math, fail-closed non-loopback startup without API token, locked atomic `FileStore` and `ManualAdapterWithState`.
  - `services/settlement-adapters/examples/receiver`: added explicit `http.Server` timeouts (resolved `G114`).
  - `sdk/typescript` & Web UIs: full BIP-173 Bech32 checksum + mixed-case validation in `wallet.js`, `feeAmount`/`feeGranter` + new message builders in `tx.js`, zero `.innerHTML` XSS sinks in `explorer/app.js` and `apps/wallet-explorer/index.html`, `/cosmos.bank.v1beta1.MsgSend` typeUrl fix, and `path.relative` traversal guard in `apps/wallet-explorer/serve.mjs`.
  - `mobile/android`: `X-POKD-Token` support, HTTP status checks in `httpGetJson`, persistent monotonic nonces, and `last_commit` `commitHeight` alignment (`latestHeight - 1`).

## Residual Risk

Static analysis and unit/devnet testing do not replace an **independent third-party security audit** (external operational step `S1` not run inside this repository).
