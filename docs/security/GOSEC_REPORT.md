# Internal Security Review (gosec + manual checks)

Date: 2026-12-14 · Tool: gosec (latest) · Scope: all hand-written Go
(`chain/app`, `chain/cmd`, `chain/x`, `per`, `sdk/go`,
`services/settlement-adapters`, `node/home`), generated protobuf excluded.

**This is an internal self-review, not an independent security audit.** The
developer cannot certify the security of their own code; an external audit
remains BLOCKED (see docs/operations/MAINNET_READINESS.md S1). Nothing here
should be read as "secure" in absolute terms.

## Results (final, after remediation)

| Scope | Files | Issues |
| --- | ---: | ---: |
| `chain` hand-written (app/cmd/x) | 79 | **0** |
| `per` | 6 | **0** |
| `sdk/go` | 3 | **0** |
| `services/settlement-adapters` | 4 | **0** |
| `node/home` | 4 | **0** |

CI now runs the same scan (`.github/workflows/ci.yml`, job `gosec`) and fails
on any unexplained finding.

## Round 1 findings and dispositions

Initial triaged scan of `chain` hand-written code had 37 findings. All were
dispositioned in code, not just documented:

| Count | Rule | Disposition |
| ---: | --- | --- |
| 11 | G104 unhandled errors | **Fixed in code.** Iterator `Close()` errors are now explicitly assigned (original error takes precedence); `fmt.Sscanf` results in `movclient`/`mobilegw` are checked and returned/handled. |
| 8+6+3+1 | G115 integer conversions | **Fixed in code or bounded.** Byte-encoding loops replaced with `binary.BigEndian` (identical bytes). Length comparisons rewritten as `int64` comparisons. Counts guarded by `MaxUint32` checks; negative block heights rejected before `uint64` conversion. Remaining conversions carry narrow `#nosec G115` notes citing the exact upstream validation (e.g. attestation heights > 0 are enforced in the msg server before signature verification; validator power is validated to [1, 10^9] via `GenesisState.Validate` in `validateSet`). |
| 3 | G107 / G704 variable URL | **Justified, documented.** URLs are built only from operator-configured startup values (`rpcHTTP`, hardcoded localhost `gatewayBase`). Remote clients cannot set them. `#nosec` notes record this at each site. |
| 1 | G204 / G702 subprocess | **Justified, documented.** `exec.Command` runs the operator-configured `pokdd` binary with internally built argv arrays — no shell. Client input reaches argv only as single entries after hex decoding and length checks. |
| 1 | G112 HTTP server without timeouts | **Fixed in code.** `mobilegw` now uses an `http.Server` with header/read/write/idle timeouts. |

`node/home` initially had 2 findings (G204, G304); both are operator-local
inputs (the operator's own config path and pokdd binary path) and are now
annotated with those justifications at the call sites.

## Manual review notes (attacker-side pass)

- **Secrets:** repository scan found no private keys or seed phrases in
  committed files; `.gitignore` excludes keys and build/data directories.
- **Input validation:** gateway handlers hex-decode and length-check pubkeys
  and signatures before any chain interaction (32-byte pubkey, 64-byte
  signature). Chain msg servers validate heights, amounts, quorum counts and
  statuses at the boundary.
- **AuthZ:** state-changing messages check the configured authority or the
  relevant signer server-side in each keeper; mobile devices hold no BFT
  voting power and cannot authorize validator-set changes.
- **SSRF surface:** the PC gateway proxies only fixed paths on its
  operator-configured RPC endpoint. It must never be deployed with a
  client-controlled RPC URL, and must not be exposed to untrusted networks
  without authentication — it is a devnet relay, not a public service.
- **Error handling:** iterator-close and parse errors no longer silently
  discard state-bearing failures (see G104 above).

## Residual risk and required follow-up

1. gosec is a static checker, not a proof. Logic bugs, consensus issues and
   cryptographic misuse need an **independent external audit** (S1, BLOCKED).
2. Keep CI green: new `#nosec` annotations require the justification comment
   pattern used here (exact upstream check cited).
3. `govulncheck` results are tracked separately in
   `docs/security/GOVULNCHECK_REPORT.md`; a clean scan there is also required
   before any mainnet claim.

Commands:

```powershell
cd chain
gosec -exclude-generated ./app/... ./cmd/... ./x/...
```
