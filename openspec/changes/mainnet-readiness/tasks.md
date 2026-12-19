# Tasks: mainnet-readiness

## 1. Toolchain, Cleanup & Baseline
- [x] Verify Go 1.27.5 (`per`, `sdk/go`, `services/settlement-adapters`, `node/home`, `chain`, `services/reality`) and TS SDK baseline suites
- [x] Install `buf`, `protoc-gen-gocosmos`, `gosec`, `govulncheck`; create branch `feat/mainnet-readiness` from `origin/feat/integrate-pokd-reality-per`; remove tracked `*.log` artifacts

## 2. Substrate, Upgradeability, Export & Spam Resistance
- [x] Wire `cosmossdk.io/x/upgrade` (`upgradetypes.StoreKey`, store loader, `PreBlocker`, handler) into `POKDApp`
- [x] Implement live validator export from `AuthorityKeeper` in `ExportAppStateAndValidators` + test
- [x] Add production fee/anti-spam config defaults (`0.0025upokd`) & flags in `pokdd` and module queries

## 3. Protos, Authority Rotation, Query APIs & Governance Rollback
- [x] Update proto definitions (`authority/v1/query.proto`, `identity/v1/query.proto`, `MsgUpdateParams` + `MsgRotateAuthority` across modules, `MsgBindPaymentAddress`, two-step transfer msgs, `EmergencySnapshotRecord`, `governance` `eligible_voters`, `sponsorship` `UsageTxRecord`, query pagination fields) and regenerate via `scripts/proto-gen.ps1`
- [x] Implement `authority` & `identity` Query servers + `AutoCLIOptions`
- [x] Implement explicit authority rotation via `MsgRotateAuthority` across all 10 modules while rejecting sneaky authority overrides in `MsgUpdateParams`
- [x] Implement `x/governance` mandate validation, `EmergencySuspend` rollback snapshots (`EndBlock` & `RatifyEmergency`), upgrade/param execution, and genesis voter persistence

## 4. Settlement, Payment Binding, Sponsorship & Rights
- [x] Implement `x/identity` verified payment address bindings & cross-module `MatchesPartyRef` (`economics`, `nodecapital`, `rights`), payee/payer checks, global pause propagation, currency normalization, and reconcile lock
- [x] Upgrade `services/settlement-adapters/evm.go` with ERC-20 `Transfer` logs, exact `big.Int` parsing, status/size bounds, and confirmation/chainID validation
- [x] Fix `x/sponsorship` per-account budget reservation, `feegrant` spend delta sync (R3-09), bounded `UsageTxKey` index, and `ExpiresHeight` enforcement
- [x] Fix `x/rights` secondary indexes, two-step `IssuerApproved` transfer, preserved `ActionSeq`, `"court"` authorization, and paginated queries

## 5. Verification, Agent & Query Bounds
- [x] Fix `x/verification` dispute tie-breaker, 256-block hash buffer, monotonic verifier nonce, deadline index `EndBlock`, `MaxTasksPerBlock` check, and pagination
- [x] Fix `x/agent` dynamic controller check, ancestor expiry walk, `ChildDelegationKey` revocation index, and pagination
- [x] Add pagination caps across `economics`, `nodecapital`, `governance`

## 6. Daemons, Reality Service, SDKs, Web & Mobile
- [x] Harden `mobilegw` (durable atomic state file, `txMu`, configurable keyring/fees/fee-granter, ERC-20 contract pinning, release `g.mu` around queries, HTTP timeouts + RPC param allowlist, `*big.Int` minor-unit parsing, strict webhook timestamp/event_id mode, unit tests)
- [x] Harden `evtwebhook` (WebSocket close detection + backoff reconnect, bounded async delivery queues, redirect block, `X-POKD-Timestamp` header, unit tests)
- [x] Harden `node/home` (context timeout, fee/gas/granter config, fail-closed non-loopback auth)
- [x] Harden `services/reality` (locked atomic `FileStore`, `ManualAdapterWithState`, `quote.OfferID` check, fail-closed `HumanApproved`/empty actor/non-loopback auth, checked arithmetic, `gosec` 0 findings)
- [x] Harden `sdk/typescript` (`wallet.js` bech32 checksum & hex checks, `tx.js` fee/granter options & new msg helpers), `apps/wallet-explorer` (DOM XSS removal, `MsgSend` v1beta1 fix, `serve.mjs` `path.relative` guard), `explorer/app.js` (DOM XSS removal), and Android verifier (`X-POKD-Token`, HTTP error checks, persistent nonce, `last_commit` `commitHeight` alignment)

## 7. Production Mainnet Infrastructure & Reconciliation
- [x] Add `chain/cmd/reconcilectl` CLI + tests
- [x] Add `deploy/mainnet/` (Dockerfile, docker-compose with Postgres, systemd + Cosmovisor + reconcile timer units, Prometheus + alerts, Grafana dashboard) & zero-mock `scripts/mainnet-genesis.ps1` / `.sh`

## 8. Final Verification & Doc Sync
- [x] Run `gofmt`, `go vet`, all Go unit test suites, `gosec`, `govulncheck`, TS SDK tests, Android Gradle (`testDebugUnitTest` + `assembleDebug`), live `localnet.ps1` scenarios, turnkey `scripts/mainnet.ps1 -Action test` (`pokd-mainnet-1`), and `build-release.ps1`
- [x] Unlock code-level gates (`PER_REGULATED`, `PER-M` `IssuerApproved` & `FreeWithPolicy` transfers, `x/nodecapital` `C/D` & `BackerBps`, `sdk/typescript` + `apps/wallet-explorer` + `explorer` `pokd-mainnet-1` default signing), fix `deploy/mainnet/docker-compose.yml` RPC bindings + manifests, and update readiness docs (`MAINNET_READINESS.md`, `MAINNET_LAUNCH_CHECKLIST.md`, `GOVULNCHECK_REPORT.md`, `GOSEC_REPORT.md`, `docs/index.html`, `README.md`, `CHANGELOG.md`)
