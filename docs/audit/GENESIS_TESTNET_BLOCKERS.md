# Genesis Testnet Blockers

Ordered by severity. No fixes were applied during this audit (read-only mode).

## B-01 · CRITICAL — No Android mobile node application

- **Evidence:** `mobile/` contains only `protocol/attestation-format.md` and
  `testdata/verification_vectors.json`. No Kotlin/Gradle/Rust/Android sources.
- **Impact:** Gate B impossible; Android weight (20%) scores 4/16 verified.
  Tests 3 and 7 BLOCKED.
- **Unblock:** Install JDK 17+, Android SDK/build-tools, Rust + NDK, provide a
  device/emulator; implement register → task → verify → sign → submit against
  the existing `x/verification` protocol (vectors already frozen).

## B-02 · RESOLVED (2026-12-14) — Live tx/query regression after feegrant wiring

**Resolution:** root cause was an entirely empty IAVL store. `x/feegrant` has no
genesis entries, so its IAVL tree stayed empty and every version stored an empty
root value; historical/versioned queries against it failed with
`version does not exist`. Fixed in `chain/app/app.go` `InitChainer` by writing one
namespaced marker byte into the feegrant store at genesis (documented compatibility
workaround). Evidence after the fix: auth account query succeeds, and
`localnet.ps1 -Action per-test` and `-Action gov-test` both PASS end-to-end.
Original report follows.

- **Evidence:** Fresh audit runs: `localnet.ps1 -Action per-test` and
  `-Action gov-test` fail at the first transaction with
  `failed to load state at height N; version does not exist (latest height: N)`.
  The same flows passed earlier today, before `x/feegrant` + sponsorship wiring
  (`chain/app/app.go` ante/feegrant keeper integration). Unit tests all pass;
  block production is unaffected.
- **Bisection (2026-12-13/14):** failure reproduced with ONLY the feegrant store
  mounted and its keeper constructed (feegrant module removed from the module
  manager still fails); removing feegrant restores queries. Debug instrumentation
  in a local store copy showed the failing store is exactly `feegrant`, and that
  its root key exists but resolves to a missing IAVL root node
  (`lastCommit` version = chain height, non-empty hash). A DB-level test showed
  cosmos-db returns non-nil empty values, ruling out the "empty root value" theory.
  Root-cause investigation is in progress (IAVL GetRoot instrumentation).
- **Impact:** Live evidence for PER lifecycle and governance execution is stale;
  Test 4 live portion and Test 10 live inspection cannot pass today. Any
  "live-verified" claim for those flows is currently inaccurate.
- **Unblock (next task, not done in this audit):** reproduce with a minimal tx,
  bisect the feegrant wiring (keeper schema/genesis order/ante), fix, and add a
  localnet tx smoke test to CI/scripts.

## B-03 · HIGH — No user-facing surface

- **Evidence:** No web app, explorer, indexer service or UI code in the repo
  (grep: no explorer implementation in `chain/`).
- **Impact:** UX = FAIL; Gate C lacks a public explorer; users cannot inspect
  profiles/tasks/proofs except via CLI.

## B-04 · HIGH — No SDKs or examples

- **Evidence:** `sdk/` and `examples/` directories do not exist.
- **Impact:** Developer onboarding beyond CLI scripts is not possible; K1 PARTIAL.

## B-05 · HIGH — PER surface incomplete

- **Evidence:** `chain/x/rights` exposes issue/activate/exercise/approve/
  revoke/compose only. Grep confirms no transfer/delegate/suspend/settle
  messages. Issuer registration is genesis-only (`x/identity` has no msgs).
- **Impact:** Lifecycle acceptance (transfer/delegate/settle) cannot pass;
  regulated-profile activation is static devnet config.

## B-06 · MEDIUM — Contribution proof strength & profiles/badges

- **Evidence:** `x/economics` ContributionProofRecord has no signature or
  protocol-version field; no badge entities exist (grep: Genesis Pioneer etc.
  absent); no reputation derivation.
- **Impact:** D1/D3/F1 PARTIAL/FAIL.

## B-07 · MEDIUM — No task-board product layer

- **Evidence:** Two kernel task systems (verification, economics service tasks)
  with free-form type strings; no categories, board API, claiming UX, abuse
  reporting.
- **Impact:** E1–E3 PARTIAL; Gate A task-board requirement not fully met.

## B-08 · MEDIUM — No real economic counterparties

- **Evidence:** Settlement tested against `MockAdapter` and unit mocks only;
  budgets reference evidence hashes, not verified funds; no customer exists.
- **Impact:** Gate D FAIL; G1 PARTIAL. Any revenue/yield claim would be false.

## B-09 · MEDIUM — Security operations immature

- **Evidence:** Single bootstrap authority keys (devnet genesis); no external
  audit; no CI dependency scanning; no monitoring/alerting; rate limiting is
  SDK-default only.
- **Impact:** Gates B/C security requirements unmet; I1 PARTIAL.

## B-10 · LOW — Flaky early-height CLI simulation

- **Evidence:** `--gas auto` simulation races at heights 3–5
  (`failed to load state at height N`), compounding B-02 for scripted flows.
- **Impact:** Live test scripts need retries/fixed gas and height waits; noted
  in Test Results Test 4.
