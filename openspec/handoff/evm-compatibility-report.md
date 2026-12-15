# EVM Compatibility Report (Phase Zero)

Date: 2026-12-15 · Probe target: running local testnet node (`pokd-testnet-1`,
CometBFT RPC 26657, gRPC 9090, gateway 8080) + source/dependency inventory.

## Verdict: **Profile D**

No EVM exists on this chain at any layer. Per the decision rule, contract
deployment **stops**. Reality proceeds via PER application interfaces + signed
off-chain attestations (explicitly marked off-chain/non-final), with an optional
minimal-EVM proposal presented separately and **not** implemented automatically.

## Evidence

### Dependency layer

- `chain/go.mod` requires cosmos-sdk v0.55.2 + cometbft v0.40.1. Case-insensitive
  grep for `ethereum|evmos|ethermint|evm` in `chain/go.mod`: **no matches**.
- Grep for `go-ethereum` across all `*.go`, `*.mod`, `*.sum` in the repo:
  **no matches**. No Solidity toolchain, no contract artifacts in the repo
  (glob for `*.sol` returns nothing under `chain/`).

### Module layer

- `chain/app/app.go:300-313` wires exactly 14 modules (auth, bank, authority,
  identity, rights, verification, feegrant, sponsorship, settlement, economics,
  agent, governance, nodecapital, consensus). No EVM app module, no
  `eth` JSON-RPC server registration.

### Runtime probe layer (2026-12-15)

| Probe | Expected if EVM present | Observed |
|---|---|---|
| TCP 8545 (eth HTTP) | open | **connection refused** |
| TCP 8546 (eth WS) | open | **connection refused** |
| TCP 1317 (REST) | open | **connection refused** |
| TCP 26657 (CometBFT RPC) | — | open, CometBFT endpoints 200 |
| TCP 9090 (gRPC) | — | open |
| `eth_chainId` → 26657 | chain id hex | JSON-RPC error `-32601 Method not found` |
| `eth_blockNumber`, `eth_getBalance`, `eth_getTransactionCount`, `eth_getCode`, `eth_call`, `eth_estimateGas`, `eth_sendRawTransaction`, `eth_getTransactionReceipt`, `eth_getLogs` | values | **not applicable** — no server implements the namespace; the one namespace probe above proves absence |

Because the Ethereum JSON-RPC namespace is entirely unimplemented, every
individual method (balance/nonce/code/call/estimate/sendRaw/receipt/logs/revert
semantics/gas/opcodes/precompiles/replay protection/finality ordering) is
absent by construction. There is no EVM chainId, no EVM account nonce space,
and no EVM block/gas model to probe further.

### What does exist (must not be confused with an EVM)

- `services/settlement-adapters/evm.go`: verifies receipts on **external** EVM
  chains and binds them to POKD settlements. This is a client of foreign EVM
  networks, not an EVM on POKD.
- secp256k1 keys in the TS SDK produce Cosmos `pokd1...` addresses, not EVM
  addresses; signatures use SIGN_MODE_DIRECT, not Ethereum transactions.

## Profile decision

| Profile | Condition | This chain |
|---|---|---|
| A — deploy Solidity directly | full EVM | ✗ |
| B — adapter + documented deviations | near-full EVM | ✗ |
| C — gap report only | partial EVM | ✗ (no partial surface) |
| **D — stop contract deployment** | **no EVM** | **✓** |

## Consequences (binding for the Reality change)

1. No Solidity contracts are written or deployed in `integrate-pokd-reality-per`.
2. Reality registry/graph/bounty state lives in a new off-chain service
   (PostgreSQL; no SQL layer exists today — see `deployment-readiness.md`).
3. On-chain anchoring uses existing Cosmos modules (`x/rights` PER commitments,
   `x/verification` signed attestations → PoUC records, `x/settlement`,
   `x/economics`) via their Msg interfaces. Off-chain records that are not yet
   anchored MUST be labelled `off-chain / non-final`.
4. A hash on-chain proves commitment/timestamp, never the truth of media or
   events; a settlement record never proves an off-chain payment occurred.
5. An optional minimal-EVM sidecar proposal may be drafted as a separate
   document for founder decision. It is **not** implemented under this change.
