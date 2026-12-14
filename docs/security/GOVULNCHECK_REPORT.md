# govulncheck Report (chain module)

Date: 2026-12-14 · Tool: govulncheck v1.11.0 · Local toolchain: go1.27.4

Command: `cd chain; govulncheck ./...`

## Result after remediation

`golang.org/x/net` was upgraded from v0.62.0 to v0.64.0 (and `x/crypto` to
v0.60.0), removing the two reachable x/net advisories (GO-2026-7051,
GO-2026-7052). Build and all tests still pass after the upgrade.

Remaining findings:

| ID | Package | Status | Action |
| --- | --- | --- | --- |
| GO-2026-7052 | net/http/internal/http2 (stdlib) | Fixed in go1.27.5 | Upgrade the local Go toolchain (MSI requires elevation in this session) |
| GO-2026-7051 | net/http (stdlib) | Fixed in go1.27.5 | Same |
| GO-2026-7049 | net/http (stdlib) | Fixed in go1.27.5 | Same |
| GO-2026-7039 | mime/multipart (stdlib) | Fixed in go1.27.5 | Same |
| GO-2026-7038 | encoding/json (stdlib) | Fixed in go1.27.5 | Same |
| GO-2026-7037 | net/http (stdlib) | Fixed in go1.27.5 | Same |
| GO-2026-5932 | golang.org/x/crypto/openpgp | No fix (unmaintained) | Transitive via the SDK keyring/Ledger path; no direct POKD use. Track upstream; do not use openpgp features. |

CI runs govulncheck with the latest stable Go, so stdlib findings resolve
automatically once a patched toolchain is current. A clean scan is required
before any mainnet claim (see docs/operations/MAINNET_READINESS.md E7).
