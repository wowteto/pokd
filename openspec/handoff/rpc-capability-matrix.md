# RPC Capability Matrix (Phase Zero)

Date: 2026-12-15 · Evidence: live probes 2026-12-15 + `chain/app/app.go` wiring +
`docs/developers/DAPP_CAPABILITY_MATRIX.md` (verified against source where marked).

## 1. CometBFT RPC — `tcp://127.0.0.1:26657` (probed live)

| Endpoint | Observed | Notes |
|---|---|---|
| `GET /status` | 200 | chain id, height, catching_up |
| `GET /health` | 200 | liveness |
| `GET /net_info` | 200 | peers |
| `GET /genesis` | 200 | genesis doc |
| `GET /validators?height=N` | 200 | validator set + power |
| `GET /block?height=N` | 200 (via TS SDK live demo) | block + txs |
| `POST /` JSON-RPC `broadcast_tx_commit` | works (TS SDK live demo) | tx inclusion + deliver code |
| `POST /` JSON-RPC `eth_chainId` | error `-32601` | **no EVM namespace** |

## 2. gRPC query — port 9090 (listening)

Query services exist for: rights, verification, settlement, economics, agent,
governance, nodecapital, sponsorship (proto files under
`chain/proto/pokd/*/v1/query.proto`). **Identity has no query service** (gap G1).
gRPC-Web/REST gateway (1317) is **not** listening.

## 3. Mobile gateway — `127.0.0.1:8080` (`chain/cmd/mobilegw`)

HTTP relay with CORS, optional shared-token auth (`X-POKD-Token`), routes for
chain info, PER portfolio/detail queries, tx relay (signed txs only), PSP
webhooks (`/webhooks/{providerID}`, per-provider HMAC secrets), EVM-receipt
confirmation for external chains. This is the browser/mobile entry point used
by `apps/wallet-explorer` and the Android app.

## 4. Ethereum JSON-RPC — absent

| Method group | Status |
|---|---|
| `eth_chainId`, `eth_blockNumber`, `eth_gasPrice` | not implemented |
| `eth_getBalance`, `eth_getTransactionCount` (nonce), `eth_getCode` | not implemented |
| `eth_call`, `eth_estimateGas` | not implemented |
| `eth_sendRawTransaction`, `eth_getTransactionReceipt`, `eth_getTransactionByHash` | not implemented |
| `eth_getLogs`, filters/subscriptions | not implemented (chain events exist via CometBFT Tx subscription in `evtwebhook`) |
| `net_version`, `web3_sha3` | not implemented |

Probing stopped at namespace level: with no `eth_` server, per-method probes
cannot yield values (see `evm-compatibility-report.md`).

## 5. Developer event surface that does exist

- CometBFT Tx-event subscription → signed outbound webhooks
  (`chain/cmd/evtwebhook`, live-verified; guide in `docs/developers/WEBHOOK_GUIDE.md`).
- Inbound PSP webhooks with HMAC verification + dedupe + consumed-registry
  replay protection in `x/settlement` + gateway.

## 6. Implication for Reality

Reality clients (web/Android/Agent) integrate via: TS/Go SDKs over CometBFT RPC
+ gRPC queries, gateway HTTP for mobile/web, signed attestations via
`x/verification`, commitments via `x/rights`. No web3/ethers provider pattern
can be used against POKD itself; any EVM wallet compatibility requires the
optional future sidecar (Profile D, not implemented here).
