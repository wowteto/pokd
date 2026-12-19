# POKD Mainnet Readiness (`pokd-mainnet-1`)

Version: 4.0 (2026-12-18) · Network target: **`pokd-mainnet-1`** (`scripts/mainnet.ps1` / `scripts/mainnet-genesis.ps1` / `deploy/mainnet/`).

All code-level, protocol-level, and repository workflow gates (`PER_REGULATED`, `PER-M` `FreeWithPolicy`/`IssuerApproved`, `x/nodecapital` `C/D` & `BackerBps`, SDK/explorer `pokd-mainnet-1` signing, and mainnet deployment tooling) are unlocked and runnable.

## 1. Engineering & Runtime Verification

| # | Check | Status | Evidence |
| --- | --- | --- | --- |
| E1 | All modules compile, vet clean, and pass unit tests | DONE | `go vet ./...` & `go test -count=1 ./...` pass across all 6 Go modules (`per`, `sdk/go`, `services/settlement-adapters`, `node/home`, `services/reality`, `chain`) + `node --test` (`sdk/typescript`) |
| E2 | Live 4-validator `pokd-mainnet-1` network & devnet blocks | DONE | `scripts/mainnet.ps1 -Action test` & `scripts/localnet.ps1` (`height` finalized, 4 validators, non-zero `0.0025upokd` min gas fees) |
| E3 | Unlocked PER lifecycle (`PER-M` market transfers & `PER_REGULATED`) | DONE | `perctl` + `x/rights` live `PER-M` transfer & `TestTransferMarketRight`; `PER_REGULATED` issuance tested in `services/reality` |
| E4 | Unlocked `x/nodecapital` `C/D` projects & backer revenue shares | DONE | `PublishProject` / `RecordSupportIntent` (`C/D`) & `BackerBps` enabled without mandatory legal review gate (`x/nodecapital/keeper`) |
| E5 | Live governance lifecycle & authority runtime updates | DONE | Proposal/vote/timelock/execute, mandate checks, emergency rollback, equivocation recording, and `MsgRotateAuthority` across all 10 modules |
| E6 | Home Node daemon & REST API (`pokd-home`) | DONE | Fail-closed non-loopback admin auth, Prometheus metrics, chain registration & queries |
| E7 | Dependency vulnerability scan | VERIFIED | `docs/security/GOVULNCHECK_REPORT.md` (Go `1.27.5`): 0 findings in 4 modules; `GO-2026-5932` in `chain`/`services/reality` traced strictly to transitive upstream `cosmos-sdk` `keyring/armor` |
| E8 | Static analysis (`gofmt`, `gosec`) | DONE | Hand-written Go clean on `gofmt`; **0 `gosec` issues** across all 6 Go modules (`docs/security/GOSEC_REPORT.md`) |
| E9 | Reproducible release builds + checksums | DONE | `scripts/build-release.ps1 -Version 1.0.0-rc.1` (`pokdd`, `mobilegw`, `movclient`, `perctl`, `reconcilectl`, `pokd-home`) + `-Verify` (`RELEASE_VERIFY_PASS`) |
| E10 | State export/import, `x/upgrade`, live validator export & reconciliation | DONE | `x/upgrade` (`PreBlocker`, store loaders, version map) + live CometBFT validator export verified; `reconcilectl check` passes cleanly on `pokd-mainnet-1` genesis |
| E11 | Fuzz/property tests & keeper hardening suites | DONE | `per/canonical` fuzz targets + keeper hardening tests across all 10 modules |
| E12 | Turnkey mainnet deploy stack & genesis tooling | DONE | `deploy/mainnet/` (`Dockerfile`, `docker-compose.yml`, `.env.example`, `evtwebhook-subscriptions.json`, Cosmovisor/systemd units, Prometheus alerts, Grafana) + `scripts/mainnet.ps1` / `mainnet-genesis.ps1/.sh` |

## 2. Mobile & Client Capabilities

| # | Check | Status | Details |
| --- | --- | --- | --- |
| M1 | Android verifier APK build (`assembleDebug`) | DONE | Gradle `testDebugUnitTest assembleDebug` rebuilt cleanly ([app-debug.apk](../../mobile/android/app/build/outputs/apk/debug/app-debug.apk), `5,270,524` bytes) with `X-POKD-Token`, persistent nonce, `commitHeight` alignment |
| M2 | Android JVM unit tests (`BlockVerifierTest`, `CanonicalBytesTest`, `Ed25519PureTest`) | DONE | `10/10` unit tests passed (`0` failures, `0` skipped) via Gradle `testDebugUnitTest` |
| M4 | Mobile attestation signing & gateway closed loop | DONE | Ed25519 signing + `mobilegw` relay verified live via `movclient` |
| SDK/UI | Mainnet tx signing & explorer default (`pokd-mainnet-1`) | DONE | `sdk/typescript/networks.js` (`NETWORKS.mainnet.signingEnabled = true`), `apps/wallet-explorer/index.html` defaults to `pokd-mainnet-1` with configurable RPC URL |

## 3. Security & Governance Notes

- `S3–S6`, `C4–C6`, `L1`: Threat models (`THREAT_MODEL.md`, `NODE_CAPITAL_THREAT_MODEL.md`), incident runbooks, GitHub PVR disclosure policy (`SECURITY.md`), validator admission docs (`CONSENSUS_SPEC.md`), equivocation evidence recording, and Apache-2.0 license are in place.
- Scope note on external activities: third-party audit firm engagements and physical Android device field runs sit outside repository code and were not run inside this build environment.
