# POKD Chain Audit (Phase Zero)

Date: 2026-12-15 · Branch: `feat/integrate-pokd-reality-per` · Base commit: `08642c3`
Method: source inspection + dependency inventory + live runtime probes + baseline tests.
No source was modified for this audit. The original workspace (`main`) and its running
testnet processes were not touched; all Reality work happens in an isolated worktree.

## 1. Stack (evidence: `chain/go.mod`)

| Component | Version | Source |
|---|---|---|
| Cosmos SDK | v0.55.2 | `chain/go.mod:13` |
| CometBFT | v0.40.1 | `chain/go.mod:11` |
| Go | 1.26.11 | `chain/go.mod:3` |
| State DB | IAVL over cosmos-db (pebble/badger indirect) | `chain/go.mod:12,51,70` |
| EVM / ethermint / evmos / go-ethereum | **absent** | grep `ethereum\|evmos\|ethermint\|evm` over `chain/go.mod` → no matches; grep `go-ethereum` over all `*.go/*.mod/*.sum` → no matches |

## 2. Module wiring (evidence: `chain/app/app.go:300-360`)

14 modules in `InitChainer`/app wiring: `auth`, `bank`, `authority`, `identity`,
`rights`, `verification`, `feegrant`, `sponsorship`, `settlement`, `economics`,
`agent`, `governance`, `nodecapital`, `consensus`. There is no EVM module and no
JSON-RPC Ethereum namespace registered anywhere in `chain/app`.

## 3. Accounts, fees, signing

- Accounts are Cosmos SDK accounts (secp256k1 `pokd1...` bech32). Mobile verifiers
  additionally hold Ed25519 keys whose *signatures* are the authority for
  attestations (`chain/proto/pokd/verification/v1/tx.proto:56-67`); the relayer
  signer is not trusted.
- `upokd` is a non-transferable internal accounting unit: user-to-user `MsgSend`
  is rejected by design (`chain/app/restrictions.go`). Fees/sponsorship flow
  through SDK feegrant + `x/sponsorship`.
- Tx construction/broadcast proven live from the TS SDK against the public
  testnet (signed MsgSend included in a block, rejected by restriction logic —
  honest rejection, not a signing failure).

## 4. Baseline tests (run 2026-12-15, this branch, no source changes)

| Suite | Command | Result |
|---|---|---|
| chain | `go test ./...` in `chain/` | PASS (exit 0), all keeper packages ok |
| per library | `go test ./...` in `per/` | PASS (5 packages ok) |
| settlement adapters | `go test ./...` | PASS |
| Go SDK | `go test ./...` in `sdk/go` | PASS |
| Home Node | `go test ./...` in `node/home` | PASS |
| TS SDK | `node --test test/*.test.js` | 12 pass / 0 fail |

## 5. Live runtime state (read-only probes, original testnet processes)

- CometBFT RPC `127.0.0.1:26657`: `/status`, `/health`, `/net_info`, `/genesis`,
  `/validators` all HTTP 200.
- gRPC query port 9090 listening. Mobile gateway 8080 listening.
- EVM JSON-RPC ports 8545/8546: connection refused. Port 1317 (REST): refused.
- `eth_chainId` POSTed to 26657 → JSON-RPC error `-32601 Method not found`.
  Full probe table in `evm-compatibility-report.md`.

## 6. Known workarounds / caveats found in source

- **B-02**: `InitChainer` writes a marker into the feegrant store so an empty
  IAVL store has a non-empty root (`chain/app/app.go`). Remove after upstream fix.
- Testnet is a **single-host beta** (4 local validators on the founder PC,
  Cloudflare quick tunnels, ephemeral URLs). It is not a multi-operator
  production network. See `docs/operations/MAINNET_READINESS.md` for gate status.
- `x/identity` has no query service (matrix gap G1 in
  `docs/developers/DAPP_CAPABILITY_MATRIX.md`); there is no faucet (G2).

## 7. Conclusion for Reality integration

The chain is a Cosmos SDK/CometBFT L1 with rich custom modules and **zero EVM
surface**. Reality must integrate through (a) existing Cosmos modules as the
trust/commitment anchor and (b) a new off-chain application service for graph,
media references, scoring and bounty workflows. See `existing-module-map.md`.
