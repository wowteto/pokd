# POKD Mainnet Readiness

Version: 1.0 · Honest status: **NOT mainnet ready**. This document is the gate
checklist that must be satisfied before any mainnet claim.

Legend: **DONE** (evidence in repo) · **PARTIAL** · **BLOCKED** (external party,
hardware or legal review required) · **NOT STARTED**. POKD never marks a gate
done by documentation alone.

## 1. Engineering gates

| # | Gate | Status | Evidence / remaining work |
| --- | --- | --- | --- |
| E1 | All modules compile and unit tests pass | DONE | `go test ./...` in `chain/`, `per/`, `sdk/go/`, `services/settlement-adapters/`, `node/home/` |
| E2 | Local 4-validator network produces finalized blocks | DONE | `scripts/localnet.ps1 -Action test` |
| E3 | Live PER lifecycle | DONE (devnet) | `-Action per-test` |
| E4 | Live governance lifecycle | DONE (devnet) | `-Action gov-test` |
| E5 | Authority runtime updates | DONE (devnet) | `-Nodes 5 -Action authority-test` |
| E6 | Home Node registers and is queryable | DONE | `-Action home-test` |
| E7 | Dependency vulnerability scan | PARTIAL | `docs/security/GOVULNCHECK_REPORT.md`: x/net advisories fixed by upgrade; 6 stdlib advisories need Go ≥1.27.5 (local MSI needs elevation); 1 unfixable upstream openpgp advisory tracked |
| E8 | CI pipeline (format, vet, tests, vuln scan, gosec) | DONE | `.github/workflows/ci.yml` (gosec job: hand-written Go must scan at 0 unexplained findings) |
| E9 | Reproducible release builds + checksums | DONE | `scripts/build-release.ps1` (CGO_ENABLED=0, -trimpath, -buildvcs=false, -s -w) emits SHA256SUMS + manifest; identical hashes across rebuild verified locally (2026-12-14); CI `release-build` job builds and uploads artifacts. Scope: same OS/arch/Go toolchain. Code signing still future work. |
| E10 | State export/import and upgrade migration tests | DONE | `localnet.ps1 -Action export-test` rehearsal PASS (2026-12-14): state created → genesis exported at height ≥13 → fresh homes imported → chain continued to 16 with budget intact (7777 USD). In-place binary rolling upgrade not covered by this rehearsal. |
| E11 | Fuzz/property tests for PER canonicalization and keepers | DONE | `per/canonical` fuzz targets (CBOR decode of RightsDefinition + round-trip determinism, generic decode): 6.64M execs/45s + 2.29M/20s, no crashes (2026-12-14). Keeper property tests remain unit-level. |
| E12 | Load/soak test and published measurements | DONE | `localnet.ps1 -Action load-test` (2026-12-14): block rate 0.167/s (devnet timeout_commit ~6s-bound), RPC /status avg 16.6ms p95 17ms, sequential CLI tx 20/20 at 0.137/s wall (spacing/CLI-bound). Single-host devnet numbers in `chain/build/load-test-result.json` — explicitly not mainnet performance claims. |

## 2. Security gates

| # | Gate | Status | Notes |
| --- | --- | --- | --- |
| S1 | Independent security audit | BLOCKED | Requires an external auditor. Must not be self-certified. Internal AI audit completed 2026-12-14 (`docs/security/AI_SECURITY_AUDIT_2026-12-14.md`, gosec 0 findings, 3 confirmed findings fixed) — this does **not** close S1. |
| S2 | Audit findings fixed and re-tested | NOT STARTED | follows S1 |
| S3 | Threat model current | DONE | `THREAT_MODEL.md`, `NODE_CAPITAL_THREAT_MODEL.md` |
| S4 | Secret scanning + key hygiene | DONE | no key material committed; `.gitignore` covers keys/builds |
| S5 | Incident response runbook | DONE | `docs/operations/TESTNET_RUNBOOK.md` |
| S6 | Bug bounty / disclosure channel | DONE | GitHub Private Vulnerability Reporting enabled 2026-12-14 (verified via API); policy + response targets in `SECURITY.md` |

## 3. Consensus and operations gates

| # | Gate | Status | Notes |
| --- | --- | --- | --- |
| C1 | Multi-party authority keys (no single dev key) | BLOCKED | Requires a real key ceremony with independent holders. Local rehearsal executed 2026-12-14 (`scripts/key-ceremony-rehearsal.ps1`: 3 holders, 2-of-3 multisig address derived + determinism check, PASS) — rehearsal only, does not close this gate. |
| C2 | Independent validator operators admitted | BLOCKED | Requires external participants |
| C3 | Public testnet with monitoring/explorer | PARTIAL | Single-host public testnet live since 2026-12-15 (`pokd-testnet-1`, 4 validators, public RPC + gateway via Cloudflare quick tunnels; endpoints in `TESTNET_ENDPOINTS.md`). Remaining: multi-operator deployment, stable tunnel domain, P2P validator joining (needs port forwarding/hosting), production monitoring/alerting. |
| C4 | Validator admission process published | DONE | `CONSENSUS_SPEC.md` §4 (permissioned, documented) |
| C5 | Honest decentralization statement | DONE | permissioned set, no economic security claimed |
| C6 | Equivocation evidence handling in `x/authority` | DONE | `MsgRecordEquivocationEvidence`: authority-only recording of double-sign evidence (deterministic id, duplicate/identical-hash rejection), genesis-persisted, event-emitted; removal follows via existing authority remove path citing the evidence id. Unit tests + live `authority-test` step PASS (2026-12-14). Automatic slashing does not exist by design (tokenless: no economic slash; removal is governance/authority action). |

## 4. Mobile gates

| # | Gate | Status | Notes |
| --- | --- | --- | --- |
| M1 | Android verifier sources + APK build | DONE | Gradle `assembleDebug` succeeded in an ASCII path |
| M2 | JVM tests for canonical bytes, vote sign bytes, commit verification | DONE | `mobile/android/app/src/test` |
| M3 | Real device/emulator end-to-end | DONE | 2026-12-14: WHPX enabled by the owner (admin-approved); accelerated emulator boot ~2 min; full loop passed — device registered, task fetched, block commit verified on-device (**valid=true, power=4/4, votes=4**), attestation signed and submitted, PoMV recorded (`CLOSED_LOOP_PASS`, screenshot `mobile/closed-loop.png`). Physical-device confirmation still recommended before public launch. (TCG software emulation does not execute guests on this host — probed across 4 variants — hence WHPX.) |
| M4 | Attestation submission from device | DONE | Device signs canonical attestation bytes in-app; submission relayed via PC gateway by design (Ed25519 signature is the authority; chain re-verifies). Proven in the M3 loop. |
| M5 | Offline/recovery tests on device | DONE | 2026-12-14 via `scripts/offline-recovery.ps1`: online loop PASS → airplane mode ON → app relaunched offline without crash (screenshot `mobile/offline-recovery.png`) → airplane OFF → same DID (`did:pokd:android-d2ab054926af7c52`) reused after force-stop, fresh loop reaches PoMV again (`OFFLINE_RECOVERY_PASS`). Emulator-based; physical-device offline behaviour recommended before launch. |

## 5. Legal and economic gates

| # | Gate | Status | Notes |
| --- | --- | --- | --- |
| L1 | License | DONE | Apache-2.0 |
| L2 | PER legal classification per jurisdiction | BLOCKED | requires counsel; matrix exists, no opinions |
| L3 | Regulated-profile activation policy | NOT STARTED | deliberately disabled |
| L4 | PER-M marketplace activation | NOT STARTED | code gate keeps transfers disabled |
| L5 | Real customer, order, payment provider | BLOCKED | external parties; no invented revenue. Universal webhook rail is proven end-to-end (HMAC verify, amount/currency/provider binding, settlement confirmed on-chain) via `scripts/localnet.ps1 -Action webhook-test` (2026-12-14 PASS), and the full compensation loop (budget→task→proof→evaluator→reward→webhook-settled→reward settled) via `-Action e2e-test` (PASS); what remains blocked is a real PSP account/customer and real funds, not the rail. |
| L6 | Tax/accounting treatment | BLOCKED | counsel/accountant required |

## 6. What "usable now" means

Fully usable today for developers and researchers on a local devnet: chain,
modules, PER library, SDKs, explorer, mobile protocol, Home Node, whitepaper and
audit documents. Not usable for real economic rights, real money, public
participation or investment.

## 7. Definition of mainnet-ready

All engineering gates DONE, S1/S2 closed with a published audit report, C1/C2/C3
complete with independent operators and public monitoring, M3/M5 complete on
real hardware, and L2/L5/L6 reviewed in the launch jurisdictions. Until then,
POKD documentation must keep the pre-alpha, devnet-only status.
