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

## Reproduction

```powershell
cd chain  ; gosec -exclude-generated ./app/... ./cmd/... ./x/...   # 0 issues
cd ../node/home ; gosec -exclude-generated ./...                    # 0 issues
go test ./...   # in chain/, node/home/, per/, sdk/go/, services/settlement-adapters/
```
