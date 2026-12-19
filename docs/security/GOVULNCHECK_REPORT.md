# govulncheck Report (all Go modules)

Date: 2026-12-18 · Tool: `govulncheck` · Local toolchain: `go1.27.5 windows/amd64`

Scope: `per/`, `sdk/go/`, `services/settlement-adapters/`, `node/home/`, `services/reality/`, `chain/`

## Results

| Module | Exit / Result | Findings |
| --- | --- | --- |
| `per` | Clean | No vulnerabilities found |
| `sdk/go` | Clean | No vulnerabilities found |
| `services/settlement-adapters` | Clean | No vulnerabilities found |
| `node/home` | Clean | No vulnerabilities found |
| `services/reality` | 1 upstream advisory | `GO-2026-5932` (`golang.org/x/crypto/openpgp@v0.1.0-deprecated`, transitive via Cosmos SDK) |
| `chain` | 1 upstream advisory | `GO-2026-5932` (`golang.org/x/crypto/openpgp@v0.1.0-deprecated`, transitive via Cosmos SDK keyring) |

All six Go stdlib advisories previously reported against Go 1.27.4 (`GO-2026-7052`, `GO-2026-7051`, `GO-2026-7049`, `GO-2026-7039`, `GO-2026-7038`, `GO-2026-7037`) are resolved on Go `1.27.5`.

Only one unfixable upstream advisory remains:

| ID | Package | Status | Disposition |
| --- | --- | --- | --- |
| `GO-2026-5932` | `golang.org/x/crypto/openpgp` | Upstream deprecated (`Fixed in: N/A`) | Transitive via `cosmos-sdk/client/tx` & `cosmos-sdk/crypto/keyring` -> `golang.org/x/crypto/openpgp/armor` (`chain` & `services/reality/adapters/anchor/cosmos.go`); POKD application code never imports or calls `openpgp` directly. Tracked in `.github/workflows/ci.yml` `vulncheck` job across all 6 Go modules; any additional advisory fails CI immediately. |
