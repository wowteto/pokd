# POKD Mainnet Launch Checklist (`pokd-mainnet-1`)

Version: 5.0 (2026-12-18) · Architecture:
`docs/architecture/REAL_FUNDS_MAINNET_ARCHITECTURE.md` · Deploy & Genesis:
`deploy/mainnet/README.md` · Verification Record: `MAINNET_READINESS.md`.

## Verified Mainnet Software & Launch Readiness (2026-12-18)

- [x] **Code & feature locks removed**: `PER_REGULATED` right creation (`services/reality`), `PER-M` (`IssuerApproved` & `FreeWithPolicy`) marketplace transfers (`per/types` + `chain/x/rights`), `x/nodecapital` `C/D` projects & backer revenue splits without legal-review blocking, flexible ceremony generator (`scripts/mainnet-genesis.ps1/.sh`), and `pokd-mainnet-1` signing/default UI (`sdk/typescript`, `apps/wallet-explorer`, `explorer`)
- [x] **Full test & security baseline (`go1.27.5`)**: `gofmt`, `go vet`, `go test -count=1` across all 6 Go modules (`chain`, `per`, `sdk/go`, `services/settlement-adapters`, `node/home`, `services/reality`), `gosec` (**0 issues**), `govulncheck` (0 stdlib advisories; `GO-2026-5932` upstream `cosmos-sdk` transitive only), and `sdk/typescript` (`node --test`)
- [x] **Android verifier APK & JVM tests**: Gradle `testDebugUnitTest` (`10/10`) and `assembleDebug` (`app-debug.apk`) verified
- [x] **Reproducible release binaries**: `scripts/build-release.ps1 -Version 1.0.0-rc.1` + `-Verify` (`RELEASE_VERIFY_PASS`)
- [x] **Turnkey `pokd-mainnet-1` network boot & live tx verification**: `scripts/mainnet.ps1 -Action test` (4 validators, `0.0025upokd` min gas fees, live `PER-M` transfer, unlocked `C/D` project publish + intent, `reconcilectl check`, state export)
- [x] **Docker & systemd deployment assets**: `deploy/mainnet/` (`docker-compose.yml` with `--rpc.laddr tcp://0.0.0.0:26657`, `.env.example`, `evtwebhook-subscriptions.json`, Cosmovisor/systemd units, Prometheus alerts, Grafana dashboard)

## Launch Commands

1. **Quick local 4-validator mainnet (`pokd-mainnet-1`)**:
   - Init + start: `powershell -ExecutionPolicy Bypass -File scripts/mainnet.ps1 -Action init` then `-Action start` (or end-to-end `-Action test`)
2. **Custom ceremony genesis (`scripts/mainnet-genesis.ps1` / `.sh`)**:
   - Build & verify genesis: `powershell -ExecutionPolicy Bypass -File scripts/mainnet-genesis.ps1 -Manifest <manifest.json> -OutDir deploy/mainnet/out`
3. **Production Docker Compose (`deploy/mainnet/`)**:
   - Copy `deploy/mainnet/.env.example` -> `deploy/mainnet/.env`, mount initialized chain home into `/var/lib/pokd/chain`, run `docker compose up -d`
