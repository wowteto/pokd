# Genesis Testnet Test Results

Executed by the auditor on 2026-12-13 in the project's Windows environment
(Go 1.27.4, Git, Node 26). No results were copied from documentation claims;
every PASS below was produced by a command run during this audit session
(including earlier same-day runs noted as such).

## Unit / integration test suites

```text
$ go test ./...        (chain/)
ok  chain/app, x/agent, x/authority, x/economics, x/governance,
    x/identity, x/nodecapital, x/rights, x/settlement, x/sponsorship,
    x/verification            (all packages ok, exit 0)

$ go test ./...        (per/)
ok  per/composition, per/hash, per/lifecycle, per/types   (exit 0)

$ go test ./...        (services/settlement-adapters/)
ok  services/settlement-adapters                          (exit 0)

Inventory: 16 *_test.go files, 91 Test* functions.
go vet ./... (chain/): clean (run earlier this session).
openspec validate: bootstrap-pokd, minimal-devnet, authority-runtime-updates,
per-core, mobile-verification-protocol, complete-protocol-modules,
node-capital-economy — all valid.
```

Coverage highlights (by file): authority (cap, rotation, EndBlock diffs),
rights (authz, replay, approvals, revocation, composition), verification
(PoP, quorum/PoMV, duplicates, deadlines, disputes), economics (funded flow,
settlement gating, GP), agent (scope/limits/approvals/revocation/epochs),
governance (tally, timelock, emergency), settlement, sponsorship (feegrant
mock), nodecapital (legal gate, revenue math, performance), per library
(validation, canonical ids, lifecycle, composition safety).

## End-to-end tests (spec §13)

### TEST 1 — Genesis startup: PASS

Fresh run this audit:

```text
$ powershell -File scripts/localnet.ps1 -Action test
PASS: height=5 validators=4 power=1 each chain_id=pokd-localnet-1
```

### TEST 2 — Multi-node sync: PASS

Same run: 4 independent `pokdd` processes, full-mesh peers, committed blocks,
node0 `catching_up=false`, validator set exactly the 4 genesis validators.

### TEST 3 — Mobile contribution: BLOCKED

No Android application exists in the repository (`mobile/` = protocol docs +
vectors only) and this environment has no Android SDK, emulator or device.
Reproducible procedure when available: build the Android client, register a
device key (MsgRegisterVerifier with PoP), create a task (authority), run the
device through header/proof verification, submit MsgSubmitAttestation, query
`verification task` + `verification pomv`, then `economics` proof submission.

### TEST 4 — PER lifecycle: PARTIAL

- Unit: PASS (issue/activate/exercise/approve/revoke/compose, unauthorized
  issuance, replay, approvals — `chain/x/rights/keeper/keeper_test.go`).
- Live: the scripted flow (`localnet.ps1 -Action per-test`: issue → activate →
  exercise → approved) **passed twice earlier today**, before the
  feegrant/nodecapital wiring. On fresh audit runs it now fails at the first
  transaction with
  `failed to load state at height 3; version does not exist (latest height: 3)`.
  Verdict: live e2e currently FAILING (regression B-02); delegate/transfer are
  not implemented at all.

### TEST 5 — Contribution Proof verification: PARTIAL

Signed verification attestations verify independently (Ed25519 canonical bytes,
cross-language vectors in `mobile/protocol/testdata/`); quorum creates PoMV —
unit PASS. Economics contribution proofs lack a signature over the proof and a
protocol-version field, so independent verification is weaker. PARTIAL.

### TEST 6 — Task integrity: PASS (unit level)

Duplicate attestation, duplicate completion paths, invalid transitions and
unassigned-verifier submissions are rejected (verification/economics tests).

### TEST 7 — Offline recovery: BLOCKED

Requires the Android client + a real device/emulator (absent). Procedure:
start a verification task, kill connectivity mid-execution, restore, confirm
the attestation is queued/submitted once and no duplicate PoMV is created.

### TEST 8 — Anti-replay: PASS (unit level)

Resubmitting an accepted attestation fails (duplicate key); cross-chain/height
bindings are in the signed bytes (`chain/x/verification` tests).

### TEST 9 — Agent permission: PASS (unit level)

Out-of-scope op/counterparty, over-limit, unapproved high-value, expired and
revoked-delegation actions are rejected (`chain/x/agent` tests).

### TEST 10 — Data privacy: PARTIAL

Code inspection: no personal/bank/secret fields exist in any on-chain record;
only DIDs, hashes, amounts and states. Grep of Go sources found no private keys
or mnemonics. Live API response inspection is currently blocked by the same
state-load regression (B-02), hence PARTIAL rather than PASS.

## Additional live evidence from this session (honest timestamps)

- `localnet.ps1 -Action authority-test` (5 validators): PASS earlier today
  (pre-feegrant wiring) — removal 5→4 and re-admission 4→5 via signed txs.
- `localnet.ps1 -Action gov-test`: FAILING (same state-load error at first
  governance tx; retries with fixed gas also failed). Governance unit tests PASS.
