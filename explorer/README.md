# POKD Explorer (devnet)

A dependency-free static explorer that talks to a POKD node's CometBFT RPC:

- network status (chain id, latest height, sync state)
- validator set (address, voting power, moniker)
- block lookup by height
- transaction lookup by hash

## Run

```powershell
# 1. start a devnet (from repo root)
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action start

# 2. serve this directory statically, e.g.:
cd explorer
python -m http.server 8080
# open http://localhost:8080
```

Notes:

- This is a devnet inspection tool, not a production explorer. It has no index
  database; lookups go straight to the node RPC you configure in the page.
- Testnet only. Nothing shown here has monetary value.
