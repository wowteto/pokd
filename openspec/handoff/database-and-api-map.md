# Database and API Map (Phase Zero, v4 addendum)

Date: 2026-12-15 · Evidence: repo-wide grep + source reads (no source modified).

## 1. Databases / storage that exist today

| Store | Technology | Evidence | Notes |
|---|---|---|---|
| Chain state | IAVL/multistore over cosmos-db (pebble primary, badger/goLevelDB indirect) | `chain/go.mod:12,51,70,209` | Authoritative for anchored commitments only |
| SQL database | **none** | grep `postgres\|sqlite\|sql.Open` over all `*.go` → no matches | Reality service must introduce storage |
| Object/media storage | **none** (references/hashes only) | PER definitions never stored on-chain (`x/rights` re-hashes CBOR) | Off-chain URIs only; provider-agnostic |
| Local JSON/state files | node homes (`config/`, `data/`), key files | localnet layout | Dev/testnet only |
| Search index / graph DB | **none** | — | New Reality service responsibility (off-chain index) |

## 2. APIs that exist today

| Surface | Location | Auth | Reality reuse |
|---|---|---|---|
| CometBFT RPC (2699/26657) | node config | none (local) / tunnel | chain status, block/tx queries, broadcast |
| gRPC queries (9090) | proto query services per module | none (local) | rights/verification/economics/settlement/agent/governance/nodecapital/sponsorship queries; identity query missing (gap G1) |
| Mobile gateway HTTP (8080) | `chain/cmd/mobilegw` | optional `X-POKD-Token`, CORS `*` | browser/mobile read+relay pattern; webhooks with per-provider HMAC |
| Outbound event webhooks | `chain/cmd/evtwebhook` | signed POSTs | indexer/notification pattern |
| Home Node HTTP | `node/home` | admin key (fail-closed when empty) | node ops only |
| TS SDK | `sdk/typescript` | client-side keys | dApp client (wallet/tx/PER queries/networks) |
| Go SDK | `sdk/go` | — | service-side client |

## 3. Identity system (existing)

- Chain accounts: secp256k1, bech32 `pokd1...`, SIGN_MODE_DIRECT.
- DIDs: `did:pokd:<hash>` for issuers/parties/holders (`x/identity`:
  RegisterIssuer/UpdateIssuerStatus/RegisterParty; `x/rights` holder DIDs).
- Verifiers: Ed25519 keys with proof-of-possession registration and signed
  attestations (`x/verification`) — the PoUC substrate.
- Agents: `x/agent` registrations with delegated limits (cascade/limits
  hardened in Round 2/3 audits).

## 4. Gaps the v4 MVP must fill (all off-chain, Profile D)

1. Relational persistence for Reality objects/offers/orders/rights/proofs/
   fulfillments → new service repository (PostgreSQL profile; portable dev
   profile). Normalized target schema is in `services/reality/migrations/`.
2. REST API `/api/v1` per spec §14.1 (subset defined in v4 design) — gateways
   above do not expose reality-resource semantics.
3. Indexer from CometBFT Tx events → service read model, with checkpoint +
   reorganization handling.
4. Agent discovery/search API over offers/objects with spending-policy checks.
5. Optional `x/identity` query service remains a chain-side gap (G1); MVP
   resolves parties via service records + existing gateway portfolio endpoints
   and does not fork the chain to fill it.

## 5. What must NOT be built

- No second chain database duplicating IAVL state as source of truth.
- No hosted-DB lock-in for MVP (no mandatory D1/S3/provider accounts).
- No raw media/PII storage layer anywhere in this inventory.
