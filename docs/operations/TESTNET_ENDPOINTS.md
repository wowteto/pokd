# POKD Public Testnet — Endpoints (single-host beta)

Live since 2026-12-15. This is a **public testnet** for evaluation: test
units only, no real funds, no economic rights. It runs on a single host
(the founder's PC) with 4 local validators behind Cloudflare quick tunnels.

## Endpoints

| Service | URL | Notes |
|---|---|---|
| CometBFT RPC | https://accept-she-supporting-forbes.trycloudflare.com | `/status`, `/validators`, `/block`, `/abci_query` etc. |
| Mobile gateway | https://biology-resolution-venture-orchestra.trycloudflare.com | `/info`, `/status` proxy, `/register`, `/tasks/next`, `/attestations`, `/pomv`, PER queries. Android app: paste this URL into the gateway field. |

- Chain ID: `pokd-testnet-1`
- Validators: 4 (power 1 each), block time ~6s (devnet timeout_commit)
- **Quick-tunnel URLs are ephemeral**: they change whenever the tunnel
  restarts (host reboot, process kill, network change). A stable domain
  requires a named Cloudflare Tunnel (free Cloudflare account) — pending.

## Using it

```bash
curl https://accept-she-supporting-forbes.trycloudflare.com/status
curl https://biology-resolution-venture-orchestra.trycloudflare.com/info
```

Android: install the debug APK from the v1.0-rc.1 release assets, set the
gateway field to the gateway URL above, run the verification loop.

## Joining as a validator (early access)

P2P (26656) is **not** tunnelled (quick tunnels are HTTP). To peer with this
host, the host router must forward TCP 26656 to this PC, and you need the
genesis + bootnode peer entry. Genesis file: export from node0
(`pokdd export --home chain/build/localnet/node0`, strip log preamble to the
first `{"app_name"`). Validator admission is by governance decision per
`GENESIS_PLAN.md` — contact the maintainers via GitHub issues. Until P2P
forwarding is set up, external validators cannot join; RPC-only access is
the supported public surface.

## Security notes

- RPC broadcast is open (standard for testnets); units have no value.
- The public gateway relay submits transactions with the testnet operator
  key — this is a testnet-only convenience. Never expose a mainnet gateway
  without per-client tokens (audit F-03/R3 residual).
- Abuse/rate limits are handled at the Cloudflare edge; there is no SLA.
