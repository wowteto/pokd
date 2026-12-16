# POKD Reality Service (AI Network v4, Phase 2 MVP)

Off-chain application service implementing the Phase 2 MVP (§21.4): chain
adapter, Reality Object registry, signed offers, basic PER rights with gated
activation, agent discovery + spending policy, one manual/HMAC payment
adapter, proof of fulfillment, minimal marketplace. OpenSpec change:
`openspec/changes/pokd-universal-reality-economy-v4/`; Phase Zero evidence in
`openspec/handoff/` (**Profile D: POKD has no EVM** — `getCode`/`call`/
`estimateGas` return `ErrEVMNotSupported`; no contracts are deployed).

## Ecosystem architecture (decoupled)

This service is one deployable of a larger ecosystem (chain, wallets, MCP
gateway, indexer, graph, mobile, analytics). Internally it follows strict
dependency rules so modules can be replaced, tested, and deployed
independently:

```
domain/    pure types, validation, signing, event vocabulary.
           imports: standard library only.
ports/     interfaces: Store, ChainAdapter, PaymentAdapter, EventBus.
           imports: domain only.
app/       application services (all use cases) + indexer.
           imports: domain + ports only. Publishes domain events.
adapters/  concrete ecosystem implementations, swappable by config:
  store/   mem | file (JSON snapshot) | postgres (database/sql records)
  chain/   Cosmos RPC | Fake (dev)      payment/  manual HMAC webhook
  events/  in-memory bus (record + fan-out to subscribers)
api/       thin REST transport (auth, rate limit, idempotency, JSON).
cmd/       composition root: the ONLY place adapters are selected/wired.
```

Dependency direction is one-way (`domain → ports → app → api/cmd`);
adapters depend on `domain` (signatures come from `ports`). Verified by
import inspection in the Phase 2 decoupling pass. New ecosystem members
(MCP server, graph projection, notifications, Python SDK) should consume
`app.Service` or subscribe to the event bus (`GET /api/v1/events` exposes
the in-memory bus for dev inspection) — never reach into stores or call
producers directly. Publishers never call consumers.

## Chain anchoring (`adapters/anchor`)

Optional ecosystem adapter behind `ports.Anchor`. No anchor configured →
records stay `off-chain / non-final`. With an anchor, object registration
auto-anchors (best-effort: failure leaves the record off-chain with an
`object.anchor_failed` audit/event) and `POST /api/v1/objects/{id}/anchor`
anchors idempotently on demand.

- `-anchor off|fake|cosmos` — fake is deterministic dev-only; cosmos issues
  real PER rights (`x/rights` MsgIssueRight, PER-Core/PER-N `contribution`
  definitions built in `adapters/anchor/definition.go`).
- `-anchor cosmos` requires `-rpc`, `-anchor-key` (secp256k1 hex),
  `-anchor-issuer-did`. The issuer DID must be registered in `x/identity`
  with the anchor account as controller and active for `core` (genesis-seeded
  on devnets; `EnsureIssuer` best-effort registers when the anchor account
  is the identity authority).
- Signing uses the SDK's own `client/tx` stack (`SignWithPrivKey`,
  app-identical interface registry) — SDK v0.55 DIRECT sign bytes are the
  binary protobuf SignDoc; hand-rolled JSON sign docs do not verify.
  Zero-fee txs (gas limit only) require min-gas-prices=0 chain config.
- Live-verified 2026-12-16 on an isolated 4-validator devnet (ports 27657+):
  auto-anchor at height 42; TS SDK `queryRightsByHolder` independently
  returned both rights (`issued`, `core`, `contribution`).
- `-anchor-debug-txfile <path>` writes hex of the last broadcast tx (dev
  diagnostics; treat as sensitive while debugging).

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
