# Design: home-node-daemon

## Architecture

```text
pokd-home (HTTP :9099)
├── /health   → RPCHealth → CometBFT RPC /status
├── /metrics  → Prometheus text (height, catching_up, uptime, registered)
├── /node     → PokddCLI query nodecapital node <id>
└── /register → admin key → EnsureRegistered → PokddCLI tx nodecapital register-node
```

The daemon never signs consensus votes and never holds funds. It only relays an
operator-signed registration transaction.

## Idempotency and ownership

`EnsureRegistered` first queries the node. If present with the same operator it
returns `created=false`; if present under another operator it errors and sends no
transaction. Only a missing node triggers one `register-node` tx.

## Security

- Admin key compared in constant time; required for all state-changing calls.
- Registration is bound to the operator DID controller by `x/nodecapital`.
- No self-reported performance: quality metrics remain authority-recorded.
- The daemon exposes no key material; the keyring stays in `chain_home`.

## Testing

Unit tests cover config validation, transaction argument construction, health
success/failure, metrics content, node lookup 200/404, admin authorization,
idempotency and foreign-operator rejection. A live devnet check registers a real
node and reads it back through the chain.
