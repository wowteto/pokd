# POKD Reality Service (AI Network v4, Phase 2 MVP)

Off-chain application service implementing the Phase 2 MVP (§21.4): chain
adapter, Reality Object registry, signed offers, basic PER rights with gated
activation, agent discovery + spending policy, one manual/HMAC payment
adapter, proof of fulfillment, minimal marketplace. OpenSpec change:
`openspec/changes/pokd-universal-reality-economy-v4/`; Phase Zero evidence in
`openspec/handoff/` (**Profile D: POKD has no EVM** — `getCode`/`call`/
`estimateGas` return `ErrEVMNotSupported`; no contracts are deployed).

## Isolation

Default listen `127.0.0.1:8090` — deliberately separate from the original
testnet processes (RPC 26657, gateway 8080, web 5173). Run it alongside them
safely; never point it at their homes/ports unless intentionally using the
public testnet RPC read-only.

## Run

```powershell
# dev (file store, fake chain, unsigned-webhook dev mode OFF by default)
go run ./cmd/realityd -listen 127.0.0.1:8090 -store file -file reality-store.json -fake-chain -provider-secrets manual=change-me-secret

# with a real chain RPC (read status + broadcast-ready adapter)
go run ./cmd/realityd -rpc http://127.0.0.1:26657 ...

# production-shaped store
go run ./cmd/realityd -store postgres -db "postgres://user:pass@host/db?sslmode=disable" ...
```

Local unsigned webhooks for demos only: set `REALITY_ALLOW_INSECURE_DEV=1`
(prints a warning; never in production).

## MVP loop (tested end-to-end in `reality_test.go`)

register object → publish → signed fixed-price offer → agent with policy →
rights assigned (seller = issuer) → order (policy-checked) → provider webhook
(HMAC, amount-bound) → delivery attestation matching content hash → PoF →
PER ACTIVE → receipt. Negative paths covered: tampered offer signature,
missing billing unit, over-limit agent, forged/duplicate webhook,
paid-but-undelivered rights stay inactive, delivery-hash mismatch,
dispute suspension/buyer-upheld refund reference, UNFUNDED bounty labelling,
PII payload rejection, unauthorized mutation with token configured.

## Stores

- `mem` — tests/dev only.
- `file` — JSON snapshot store for durable local development.
- `postgres` — portable records schema (`migrations/001_init.sql`); the
  normalized §14 tables are the documented production migration target. The
  repository interface (`Store`) isolates callers from the choice.

## Honesty rules enforced in code/copy

Asking price ≠ market value · hash ≠ truth/ownership · settlement receipt =
payment *evidence* (POKD does not custody funds) · unanchored records are
`off-chain / non-final` · unfunded ≠ funded · synthetic labelled synthetic.
