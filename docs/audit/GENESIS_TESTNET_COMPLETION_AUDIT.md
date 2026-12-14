# POKD Genesis Testnet — Completion Audit

**Document:** POKD-GENESIS-AUDIT-001
**Version:** 1.0
**Mode:** READ-ONLY ENGINEERING AUDIT (no source code was modified)
**Date:** 2026-12-13
**Auditor:** OpenCode independent audit pass

Companion documents:

- [Requirements Matrix](GENESIS_TESTNET_REQUIREMENTS_MATRIX.md)
- [Test Results](GENESIS_TESTNET_TEST_RESULTS.md)
- [Blockers](GENESIS_TESTNET_BLOCKERS.md)

## 1. Executive Summary

POKD is a real, running Cosmos SDK v0.55.2 / CometBFT v0.40.1 tokenless chain with
10 custom modules (`authority`, `identity`, `rights`, `verification`,
`sponsorship` + SDK `feegrant`, `settlement`, `economics`, `agent`,
`governance`, `nodecapital`), a chain-independent PER library, and 91 executed
unit-test functions across 16 test files. A 4-validator local network demonstrably
produces and finalizes blocks.

It is **not** yet a Genesis Testnet in the product sense: there is no Android
application, no user application, no block explorer, no SDKs, no badges/
reputation system, no real customer or payment provider, and — critically — a
regression introduced with the feegrant/module wiring currently breaks live
transaction/query flows at the chain tip (`failed to load state at height N;
version does not exist`), so the PER and governance live end-to-end flows that
previously passed now fail. Unit tests all pass; live evidence is stale for
those flows.

## 2. Overall completion percentage

Weighted per specification §15 (PASS = full, PARTIAL = 50%, FAIL = 0,
BLOCKED excluded from the denominator):

| Section | Weight | Earned | Verdict |
| --- | ---: | ---: | --- |
| Blockchain & consensus | 15 | 7.5 | PARTIAL (no explorer/indexer) |
| Android Mobile Node | 20 | 4.0 of 16 verified (4 blocked) | FAIL (no app; B3 blocked) |
| PER | 20 | 10.0 | PARTIAL (no transfer/delegate/suspend/settle msgs) |
| Contribution Proof & Identity (incl. badges/GP rules) | 15 | 7.5 | PARTIAL (unsigned economics proofs; no badges/reputation) |
| Genesis Task Board | 10 | 5.0 | PARTIAL (tasks exist; no board categories/UI) |
| Security & privacy (incl. economic integrity, agent protocol) | 10 | 5.0 | PARTIAL (no audit/monitoring/rate-limit module) |
| User experience | 5 | 0 | FAIL (no user app) |
| Developer experience | 5 | 2.5 | PARTIAL (docs + localnet work; no SDKs/examples) |
| **Total** | **100 (96 verified)** | **41.5** | |

**Verified completion = 41.5 / 96 = 43.2%.** Blocked weight excluded: 4 points
(Android reliability B3 — no device/SDK in this environment).

Status counts across 24 matrix requirements: **PASS 6 · PARTIAL 14 · FAIL 3 ·
BLOCKED 1.**

## 3. Gate results

| Gate | Verdict | Rationale |
| --- | --- | --- |
| A — Local Developer Preview | **PARTIAL** | Chain starts, blocks finalize, 91 unit tests pass, PER core unit flows pass; but Task Board is partial, Contribution Proof is unsigned at the economics layer, and live PER/governance tx flows currently fail (regression below). |
| B — Closed Genesis Testnet | **FAIL** | No Android application exists (`mobile/` contains only protocol docs/vectors); no device flow, no offline recovery evidence. |
| C — Public Testnet | **FAIL** | No public deployment, no explorer, no monitoring/incident process, single-key bootstrap authorities on devnet only. |
| D — Commercial Pilot | **FAIL** | No real customer, order, funding or payment provider; settlement tested only against mocks. |

## 4. Core architecture review

- Stack verified in `chain/go.mod`: Cosmos SDK v0.55.2, CometBFT v0.40.1,
  gogoproto v1.7.2, Go 1.26.11. Cosmos Enterprise PoA was deliberately avoided
  (commercial license); `x/authority` is custom and open.
- Module wiring in `chain/app/app.go`; genesis/export orders include all modules.
- OpenSpec exists: 7 changes (`bootstrap-pokd`, `minimal-devnet`,
  `authority-runtime-updates`, `per-core`, `mobile-verification-protocol`,
  `complete-protocol-modules`, `node-capital-economy`), all `openspec validate`
  PASS during this audit.
- `per/` is a separate Go module (canonical CBOR, ids, lifecycle, composition);
  `services/settlement-adapters/` is a separate module (interface + mock).

## 5. Blockchain and consensus review (A)

- **Startup (PASS):** fresh `scripts/localnet.ps1 -Action test` produced
  `PASS: height=5 validators=4 power=1 each chain_id=pokd-localnet-1` during this
  audit (evidence in Test Results). Four independent processes synced.
- **Consensus (PASS):** CometBFT v0.40.1 integrated; validator set owned solely
  by `x/authority`; runtime admission/removal/power/rotation implemented and
  unit-tested (`chain/x/authority/keeper/keeper_test.go`); live 5-validator
  removal/re-admission was demonstrated earlier this session. Power cap 30%
  enforced. Trust model honestly documented in `CONSENSUS_SPEC.md` (permissioned,
  no economic security).
- **Transactions/explorer (PARTIAL):** tx submission/query works in principle
  (unit + earlier live runs), replay protection via account sequence and
  `action_seq`; **no block explorer or indexer service exists** (grep: no
  explorer code in `chain/`). Additionally, live CLI tx/query flows currently
  hit a regression (see Blockers B-02).

## 6. Android Mobile Node review (B) — FAIL / BLOCKED

- `mobile/` contains only `protocol/attestation-format.md` and
  `testdata/verification_vectors.json`. **No Android app, no Kotlin, no Rust
  core, no device registration client exists.** B1 = FAIL.
- Chain side exists and is tested: verifier registration with Ed25519 PoP,
  deterministic assignment, signed attestations, quorum → PoMV, disputes
  (`chain/x/verification`). B2 (security) = PARTIAL (chain side only; no device
  keystore/revocation client).
- B3 reliability (offline/reconnect/battery) = BLOCKED (no app/device).
- B4 boundary = PASS: mobile verification grants zero CometBFT voting power by
  construction; no code path connects attestations to validator updates.

## 7. PER protocol review (C) — PARTIAL

- Rights Object: PASS. Canonical deterministic CBOR, content-addressed ids,
  categories/profiles/holder/evidence/conditions/policies/jurisdiction/legal
  hash/settlement fields (`per/types/types.go`, `per/canonical`, `per/hash`),
  validated in `per/types/validate.go` with tests.
- Lifecycle: PARTIAL. Implemented messages: issue, activate, exercise, approve,
  revoke, compose (`chain/x/rights`). **Not implemented as messages: transfer,
  delegate, suspend/resume, dispute/resolve, settle** (state machine library
  defines them; chain handlers do not). No `MsgTransfer`/`MsgDelegate` exists
  (grep-verified).
- Security: PARTIAL. Unauthorized issuance, replay (`action_seq`), duplicate
  exercise (state machine), expiry and revocation authorization are enforced and
  tested. Double-settlement prevention lives in economics/settlement linking,
  unit-tested.
- Categories: PARTIAL. Core/Contract enforced by profile checks; Regulated
  gated by issuer profile, but issuer registration is genesis-only (no runtime
  registration messages), so the gate is static devnet configuration.

## 8. Contribution Proof & identity review (D/F) — PARTIAL

- Verification attestations are properly signed (D1 partial credit):
  `x/verification` canonical bytes + Ed25519 verification + quorum PoMV records,
  unit-tested including duplicate/bad-signature rejection.
- Economics ContributionProofRecord (`x/economics`) has id, DID, kind, evidence
  hash, task id, epoch, verifier pubkey, timestamp — but **no signature over the
  proof and no protocol-version field**. A manually submitted proof is as strong
  as the submitter's account signature only. D1 = PARTIAL.
- Contributor profile (D2): `ProofsByDid` query exists; no aggregated profile,
  badges, device associations or visibility controls. PARTIAL.
- Reputation (D3): no reputation derivation engine. Node performance records
  exist (authority-recorded) but user reputation/badges do not. PARTIAL→FAIL
  aspects; section counted PARTIAL.
- Badges (F1): **FAIL** — Genesis Pioneer / Mobile Verifier / PER Explorer /
  Agent Operator / Security Guardian / Network Builder do not exist in code
  (grep-verified).
- Goodness Points (F2): PASS — award-only by authority; no transfer, withdraw,
  redeem or convert message exists anywhere in `x/economics`; separate from PER
  payment rights and from consensus power.

## 9. Genesis Task Board review (E) — PARTIAL

Two task systems exist: verification tasks (`x/verification`: type string,
epoch, assignment, quorum, deadline, disputes) and economics service tasks
(defined→accepted→completed→evaluated→approved/rejected→reward). Both enforce
state machines and evidence-linked completion (a bare success flag cannot
complete a service task). Missing: unified task-board API/UI, structured
categories (PER testing, bug reports, security testing, agent testing,
reliability, developer challenges), difficulty/eligibility/claim semantics,
abuse reporting. E = PARTIAL.

## 10. Security and privacy review (I/G/H) — PARTIAL

- Agent protocol (H): PASS at protocol level — DID-bound agents, principal
  delegations, scoped ops/counterparties, amount/op limits, expiry, revocation,
  approval thresholds with single-use approvals, subset-only re-delegation,
  audit records; extensive unit tests. No AI agent runtime exists (out of chain
  scope).
- Economic integrity (G): PARTIAL — GP/proof/reward separation enforced in code;
  rewards require funded budgets (evidence hash + source enum) and acceptance;
  settlement requires provider confirmation. **No real customer, payer or
  production provider exists**; funding evidence is a hash commitment, not proof
  of funds. Testnet points could still be mistaken for value by users — mitigated
  only by documentation disclaimers.
- Security hygiene (I): PARTIAL — input validation throughout keepers; no
  secrets/private keys found in committed Go sources (grep); `.gitignore`
  excludes keys/env; dependencies pinned (`go.sum` committed). Missing: external
  security audit, dependency vulnerability scanning in CI (none configured),
  rate-limit module beyond SDK defaults, monitoring/alerting, encrypted storage
  (off-chain data layer does not exist yet).
- Privacy: on-chain records contain DIDs/hashes/amounts only; no personal or
  banking data fields exist in any keeper (code inspection). PASS for data
  minimization by design.

## 11. Developer experience review (K) — PARTIAL

- Works: build (`go build`), 91 unit tests, localnet scripts, proto generation
  script, chain README with commands, OpenSpec workflow, API/PER specifications.
- Missing: `sdk/` (TypeScript/Go/Rust) does not exist; `examples/` does not
  exist; no example application; no independent-client verification example as
  runnable code (perctl + CLI queries partially cover this).

## 12. User experience review (J) — FAIL

There is no user-facing application of any kind (no web, no mobile, no explorer).
A new user cannot open an app, create an identity, connect a node, find tasks or
view a profile. CLI-only interaction exists for developers. J = FAIL.

## 13. End-to-end test results (summary)

Full detail: [GENESIS_TESTNET_TEST_RESULTS.md](GENESIS_TESTNET_TEST_RESULTS.md).

| Test | Result |
| --- | --- |
| 1 Genesis startup | PASS (fresh run this audit) |
| 2 Multi-node sync | PASS (4 processes, height ≥ 5) |
| 3 Mobile contribution | BLOCKED (no Android app/SDK/device) |
| 4 PER lifecycle (live) | PARTIAL — unit PASS; live flow currently FAILING (regression B-02); delegate/transfer unimplemented |
| 5 Contribution Proof verification | PARTIAL (signed attestations PASS; economics proofs unsigned) |
| 6 Task integrity | PASS (unit: duplicate/invalid completion rejected) |
| 7 Offline recovery | BLOCKED (no device) |
| 8 Anti-replay | PASS (unit: duplicate attestation rejected) |
| 9 Agent permission | PASS (unit: out-of-scope/over-limit/unapproved rejected) |
| 10 Data privacy | PARTIAL (no PII fields by inspection; live API check blocked by B-02) |

## 14. Critical blockers

See [GENESIS_TESTNET_BLOCKERS.md](GENESIS_TESTNET_BLOCKERS.md). Top three:

1. **No Android mobile node application exists** (Gate B impossible; 20% weight).
2. **Live tx/query regression after feegrant wiring** — CLI transactions and
   tip-height state queries fail with `failed to load state at height N; version
   does not exist`; PER/governance live flows that passed earlier now fail.
3. **No user-facing surface at all** — no app, explorer, SDKs or examples.

## 15. Missing features (consolidated)

Android client + Rust core; block explorer/indexer; user application; SDKs and
examples; PER transfer/delegate/suspend/settle messages; runtime issuer
registration; signed economics contribution proofs (signature + version);
contributor profiles; badges; reputation engine; task-board categories/UI;
production settlement provider integration; monitoring/incident process; CI
vulnerability scanning; multi-stakeholder authority keys (single devnet keys
today).

## 16. Recommended implementation order

1. Fix B-02 regression (state-load failure at tip) and restore live PER +
   governance e2e; add a CI/localnet tx smoke test so it cannot regress silently.
2. Implement minimal Android client (register → task → verify → sign → submit)
   against the existing chain protocol; verify on a real device (unblocks Gate B).
3. Add signed economics contribution proofs (signature + protocol version) bound
   to verification PoMV records.
4. Implement PER transfer/delegate/suspend/settle messages + runtime issuer
   registration.
5. Block explorer/indexer + minimal user web app (profile, tasks, proofs).
6. SDKs (Go first) + example application; task-board categories and badges.
7. Production provider integration, monitoring, key ceremony for multi-party
   authorities — prerequisites for Gates C/D.

## 17. Evidence index (selected paths)

- Chain wiring: `chain/app/app.go`; modules under `chain/x/{authority,identity,
  rights,verification,sponsorship,settlement,economics,agent,governance,
  nodecapital}`.
- PER library: `per/{types,canonical,hash,lifecycle,composition}`.
- Tests: 16 `*_test.go` files, 91 `Test*` functions (see inventory in matrix).
- Mobile protocol only: `mobile/protocol/attestation-format.md`,
  `mobile/protocol/testdata/verification_vectors.json`.
- Settlement adapters: `services/settlement-adapters/{adapter,mock}.go`.
- Devnet: `scripts/localnet.ps1`, evidence in Test Results document.

## 18. Commands used during this audit

```powershell
go test ./...                       # in chain/, per/, services/settlement-adapters/
go vet ./...                        # in chain/ (earlier run this session)
gofmt -l                            # formatting check
openspec validate <each change>     # 7 changes, all valid
powershell -File scripts/localnet.ps1 -Action test
powershell -File scripts/localnet.ps1 -Action per-test   # see Test Results for regression
grep audits: badges, explorer, PER transfer/delegate messages, secrets
```
