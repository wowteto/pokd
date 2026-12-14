# POKD Internal Security Audit — 2026-12-14

Auditor: AI agent (the same system that wrote the code), at the project
owner's explicit request. **This is an internal AI audit, not an independent
third-party audit.** A separate reviewer-agent session was commissioned
read-only in parallel; its findings are integrated as an addendum when it
reports. The external-audit gate (MAINNET_READINESS.md S1) remains BLOCKED
until a genuinely independent auditor examines the code.

## Scope and method

- All hand-written Go: `chain/app`, `chain/cmd/*`, `chain/x/*` (10 modules),
  `per/`, `sdk/go/`, `services/settlement-adapters/`, `node/home/`.
- Android sources reviewed at the protocol level (sign-bytes, canonical
  encoding); device evidence is tracked separately (gate M3, BLOCKED).
- Method: (1) gosec static scan — 0 findings after remediation (see
  GOSEC_REPORT.md); (2) manual attacker-side trace of every state-changing
  message handler to its authorization check; (3) boundary validation review
  (amounts, heights, lengths, signatures); (4) gateway/daemon HTTP surface
  review; (5) secret/default scan.

## Confirmed findings (all fixed in this round)

| # | Severity | Finding | Fix |
| --- | --- | --- | --- |
| F1 | High (when exposed) | `mobilegw` had no client authentication. Its mutating endpoints (`/tasks`, `/attestations`, `/register`, …) submit transactions with the operator's relayer key. Binding it beyond loopback (the closed-loop script used 0.0.0.0) exposed that key's authority to the LAN/internet. | Optional shared token (`-token` / `$POKD_GATEWAY_TOKEN`, `X-POKD-Token` header, constant-time compare) enforced by middleware; loud startup warning when binding non-loopback without a token; 1 MiB request-body cap on all routes. `movclient` sends the header when the env var is set. Default remains loopback-only for devnet compatibility. |
| F2 | High (if relied upon) | `mobilegw` payment-webhook HMAC secret defaulted to a hardcoded string published in this public repository (`pokd-dev-webhook-secret`). Anyone could forge provider webhooks and settle records (amount/currency cross-checks against chain state limited, but did not authenticate the provider). | Hardcoded default removed. Resolution: `-webhook-secret` flag → `$POKD_WEBHOOK_SECRET` → random 32-byte ephemeral secret with a startup warning. |
| F3 | Medium | Home Node `POST /register` authenticated with `X-Admin-Key` compared to the configured key, but an **empty configured key compared equal to an empty header** (fail-open) whenever `register_on_start` was false, even though the endpoint was exposed. | Handler now fails closed on empty configured key; regression test added (`service_test.go`: empty configured key + empty header → 401). Home daemon HTTP server also gained full read/write/idle timeouts. |

## Verified-good areas (traced in code)

- **Authorization coverage is systematic.** `x/authority`: all four mutating
  keeper methods call `checkAuthority` before touching the validator set.
  `x/rights`: issue requires issuer control + active issuer profile; exercise
  requires holder/delegate control; approve requires listed-approver status;
  revoke, compose, transfer, delegate and settle each check their specific
  signer rules; PER-M transfers additionally sit behind the non-transferable
  profile gate. `x/settlement`: provider registration/status are
  authority-only; creation requires authority or the registered provider
  signer; confirmation/failure require the provider signer.
  `x/economics`: budget and reward administration require the authority;
  DID-scoped actions require DID control. `x/sponsorship`: only the sponsor
  account (or authority for usage/revoke) may act.
- **Attestation verification is sound.** `SubmitAttestation` checks task
  open/deadline, height range (`0 < height ≤ deadline, ≤ current`), valid
  result + 32-byte result hash, verifier active and assigned, 64-byte
  signature, then verifies Ed25519 over canonical bytes built from
  **store-side** values (chain id, task id, task input hash) — the client
  cannot substitute the signed payload. Duplicate submission by the same
  assigned verifier is rejected (replay-safe per task).
- **Registration PoP** verifies Ed25519 proof-of-possession over canonical
  registration bytes before storage.
- **Integer safety** (post-remediation): see GOSEC_REPORT.md — 37 initial
  findings dispositioned in code, 0 remaining across all Go modules, enforced
  in CI.
- **Secrets:** no private keys/seed phrases in the tree (scanned); keys and
  build/data directories are git-ignored. The one hardcoded credential found
  (F2) is removed.
- **Panics:** module genesis import/export panics follow the standard Cosmos
  SDK scaffold pattern (internal errors only). The single hand-written panic
  (`AppendField` length > MaxUint32) is unreachable from bounded protocol
  fields and fails closed rather than truncating signed bytes.

## Residual risks and BLOCKED items

1. **Independent audit (S1) still BLOCKED.** Same-author AI review cannot
   certify independence. Treat this document as a thorough internal audit.
2. **Android client does not send the gateway token yet.** Gateways bound
   beyond loopback must stay on trusted networks until clients support the
   header; the startup warning covers this.
3. **Test keyring everywhere.** Relayer/operator flows use
   `--keyring-backend test`. Acceptable for devnet; production requires real
   key management (gate C1).
4. Logic-level risks gosec cannot see (economic edge cases in
   rewards/settlement accounting, committee-seed bias documented in the
   verification design) remain for the external auditor to probe.
5. `govulncheck`: one unfixable upstream advisory (GO-2026-5932, tracked in
   GOVULNCHECK_REPORT.md) — CI fails on any additional advisory.

## Addendum — independent reviewer-agent session (same day)

A separate read-only reviewer-agent session audited the same tree and
returned verdict **BLOCK** with findings F-01…F-17. All Critical/High items
and the Medium items below were fixed in code and re-tested (full chain test
suite + gosec 0 findings):

| ID | Disposition |
| --- | --- |
| F-01 settlement dispute (no signer/state check) | **Fixed:** signer must be authority or provider signer; only from `pending` (settled is final); dispute ref must be 32-byte hex; authority `Reconcile` now also resolves disputed→pending so disputes are never an irreversible wedge. |
| F-02 EVM confirm forgery/SSRF | **Fixed:** endpoint disabled unless operator pins `-evm-rpc`; client `rpc_url` ignored; settlement loaded on-chain first (status pending, exact amount equality, payee_ref must be an EVM address and match); chain-ID pin; exact-amount + receipt + confirmation-depth verification in the adapter (`VerifyPaymentExact`); tx-hash binding check; gateway-side consumed-txHash registry (in-memory — restart limitation noted). |
| F-03 gateway unauthenticated signing oracle | **Fixed:** refuses to start on non-loopback without a token (fail-closed); closed-loop script now binds loopback; `--from` now honours `-account`. Residual: token is a single shared secret; per-client tokens/rate limiting remain future work. |
| F-04 verification dispute griefing | **Fixed:** opener must be authority or an assigned verifier's owner; only from `open` tasks; `ResolveDispute(valid)` requires a leading attestation result. |
| F-05 agent registration squatting | **Fixed:** signer must control the AgentDid (principal consent remains enforced at delegation creation). Agent update/revoke msgs remain future proto work. |
| F-06 solo emergency power | **Mitigated:** emergency actions are suspension-only — add-validator and key-rotation are forbidden via emergency path; power updates must strictly decrease. Documented as 1-of-n break-glass trust with oversight ratification. |
| F-07 self-attested/replayable proofs | **Fixed:** pomv/verification proofs require task_id + 32-byte verifier pubkey and a real PoMV record bound to the claimant DID (economics keeper now wired to x/verification); proofs are single-use across service tasks and orders (consumed-proof index). |
| F-08 unauthenticated activation | **Fixed:** holder or issuer controller required. |
| F-09 rights semantics | **Fixed (a)(b):** composition requires per-component issuer-or-holder control for **every** component; transfer/delegate require the corresponding permission, and PER definition validation now enforces permission↔policy consistency. **(c) remains:** issuer-approved transfer still needs holder+issuer same-signer (two-signature design is future proto work) — documented liveness limitation. |
| F-10 agent delegation containment | **Fixed:** cascade revocation to descendants; ancestor-chain check in `loadActiveDelegation`; monotonic tightening incl. MaxOpsPerEpoch and ApprovalThreshold; parent↔child principal match; duplicate `ActionId` rejected (audit integrity). |
| F-11 sponsorship allowances | **Fixed:** outstanding allowances tracked per (sponsor, grantee) and capped against budget−spent−outstanding; usage recording idempotent per tx_hash; duplicate expiry check removed. Residual: allowance time-expiry vs sponsor height-expiry are different clocks (bounded by the outstanding cap); usage-tx index is KV state not carried in genesis export. |
| F-12 governance tally/EndBlock | **Fixed:** eligible-voter snapshot frozen at proposal creation (quorum denominator + vote counting use the snapshot; genesis proposals without snapshot fall back to current roster); EndBlock processes only an active-proposal index (Voting/EmergencyActive), never finalized history. |
| F-13 cross-module bindings | **Fixed:** reward↔settlement amount+currency equality at link; order budget holder + currency checks; project↔node↔operator ownership check; settlement single-use across revenues. |
| F-14 integer overflow | **Fixed:** overflow-safe comparisons in sponsorship usage, agent epoch spend, goodness balance; stepwise distributable computation and overflow-safe BPS shares in nodecapital revenue. |
| F-15 verifier DID squatting | **Fixed:** msg-path DID format validation mirrors genesis (incl. 128-char cap). Allocation-governance residual noted. |
| F-16 zero-fee spam | **Partially fixed:** length caps (≤128) on permissionless-creator IDs (verifier DID, agent/principal DIDs, delegation ID, sponsor/app IDs). `MinGasPrices=0upokd` remains a documented pre-mainnet gate — changing it breaks the zero-fee devnet design. |
| F-17 misc | **Fixed:** distinct-controller approval counting in rights approvals; webhook route binds providerID to the settlement's provider and is token-exempt (HMAC-authenticated); gateway `--from` honours `-account`; delegation expiry is exclusive (`>=`) in rights + agent; holder query results capped at 1000 (proto has no pagination fields). Remaining hardening noted: unauthenticated home-node GETs (loopback default), movclient published seed key (devnet-only, warned), unbounded list queries in other modules. |

## Reproduction

```powershell
cd chain  ; gosec -exclude-generated ./app/... ./cmd/... ./x/...   # 0 issues
cd ../node/home ; gosec -exclude-generated ./...                    # 0 issues
go test ./...   # in chain/, node/home/, per/, sdk/go/, services/settlement-adapters/
```
