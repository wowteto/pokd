# POKD Home Node Daemon

A PC-side node operator daemon (`pokd-home`) for Home Nodes in the POKD Node
Capital Economy.

## What it does

- Registers this machine as a typed node (`home`, `validator`, `edge` or
  `mobile`) in `x/nodecapital`, signed by the operator account.
- Reports chain health (height, catching up, chain id) through its own HTTP API.
- Exposes Prometheus metrics for operator monitoring.
- Is idempotent: it never re-registers an existing node and refuses to touch a
  node owned by a different operator.

It does **not** custody funds, mint rewards, or influence consensus. It is an
operator utility, not a validator.

## Build and test

```powershell
cd node\home
go test ./...
go build -o build\pokd-home.exe .\cmd\pokd-home
```

## Configuration (`home-node.json`)

```json
{
  "node_id": "home-1",
  "operator_did": "did:pokd:local-issuer",
  "cli_path": "C:\\Users\\you\\Documents\\公链项目\\chain\\build\\pokdd.exe",
  "chain_home": "C:\\Users\\you\\Documents\\公链项目\\chain\\build\\localnet\\node0",
  "chain_id": "pokd-localnet-1",
  "node": "tcp://127.0.0.1:26657",
  "account": "validator",
  "keyring_backend": "test",
  "rpc_url": "http://127.0.0.1:26657",
  "listen": "127.0.0.1:9099",
  "services": ["rpc", "availability"],
  "region": "local",
  "node_type": "home",
  "admin_api_key": "change-me",
  "register_on_start": false
}
```

`operator_did` must be a DID whose controller is the configured account
(`x/identity`). `admin_api_key` protects the state-changing `POST /register`
endpoint; use a strong value outside devnet.

## Endpoints

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/health` | none | Chain height, chain id, catching-up flag (503 if RPC unreachable) |
| GET | `/metrics` | none | Prometheus text: height, catching-up, uptime, registered |
| GET | `/node` | none | On-chain node record (404 if unregistered) |
| POST | `/register` | `X-Admin-Key` | Idempotent on-chain registration |

## Run

```powershell
.\build\pokd-home.exe -config home-node.json
# register (first time)
curl.exe -X POST -H "X-Admin-Key: change-me" http://127.0.0.1:9099/register
# inspect
curl.exe http://127.0.0.1:9099/health
curl.exe http://127.0.0.1:9099/node
```

## Security notes

- The keyring lives in `chain_home`; protect it like any validator key.
- The daemon makes no consensus decisions and holds no funds.
- Performance metrics are recorded by the authority only (see
  `x/nodecapital`); this daemon never self-reports quality scores.
- Devnet keys are throwaway. Do not reuse them on a public network.
