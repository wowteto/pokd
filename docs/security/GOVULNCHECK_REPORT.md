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

CI runs govulncheck with the latest stable Go. Verified on GitHub Actions
(run 49228525424): with the stable toolchain the six stdlib advisories are
gone, and the only remaining advisory in `chain` is GO-2026-5932
(`x/crypto/openpgp`, no fix exists, transitive via the SDK keyring; POKD code
does not use openpgp). The CI job therefore passes only while GO-2026-5932 is
the sole finding and fails on any additional advisory. A fully clean scan is
still required before any mainnet claim (see MAINNET_READINESS.md E7).
