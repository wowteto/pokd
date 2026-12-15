# Deployment Readiness (Phase Zero)

Date: 2026-12-15 · Decision inputs: `evm-compatibility-report.md` (**Profile D**),
`rpc-capability-matrix.md`, `existing-module-map.md`.

## 1. What can deploy now (under Profile D)

| Layer | Deployable now | How |
|---|---|---|
| POKD chain (existing) | already running (single-host testnet beta) | untouched by this change; Reality uses its Msg/query interfaces |
| Reality application service | **new** off-chain service + PostgreSQL | Docker-less local stack first (matching repo style): Go service binary + Postgres via connection string; SQLite dev profile for contributors without PG |
| Indexer | new consumer of CometBFT Tx events | same pattern as `chain/cmd/evtwebhook` |
| Web dApp | extension of `apps/wallet-explorer` + TS SDK | static serve script already exists (`serve.mjs`) |
| Android | existing verifier app patterns | attestation capture only; no new signing authority |

No chain upgrade, no hard fork, no new validator software is required for the
Reality MVP. That is the point of the Profile D boundary: everything new is a
client/service of the existing chain.

## 2. Port/process isolation (mandatory, this workspace)

The original conversation's testnet occupies 26657 (node0 RPC), 8080 (mobilegw),
5173 (wallet serve) from `C:\Users\pokdt\Documents\公链项目`. Reality local
development therefore uses **separate** homes/ports (devnet nodes 27657+,
gateway 8180, service 8090, web 5174 — final values fixed in tasks.md) and its
own `POKD_HOME` trees inside the isolated worktree. Original PIDs are never
signalled. (Verified 2026-12-15: pokdd ×4, mobilegw, cloudflared ×2, node —
all from the original workspace, left running.)

## 3. Database decision

No SQL layer exists in the repo today (grep-verified). Decision:

- **PostgreSQL** is the production profile for the Reality service.
- Repository interface isolates storage; migrations are plain SQL files.
- **Dev profile**: SQLite (or in-memory) implementing the same interface —
  this is the "D1-compatible MVP profile": portable SQL only, no
  provider-specific features, so the schema could later target Cloudflare D1
  or PG interchangeably. MVP does not depend on any hosted DB.

## 4. Gates that remain closed (not blockers for this MVP, must be labelled)

| Gate | Status | Effect on Reality |
|---|---|---|
| S1/S2 independent audit | open | MVP labelled pre-audit; no security guarantees claimed |
| C1 real key ceremony | open | genesis/testnet keys are rehearsal-grade |
| C2/C3 multi-operator ops | open | public testnet = single-host beta |
| L2–L4 legal classification | open | PER-M transfers + regulated profiles stay disabled |
| L5 real PSP funds | open | settlement proofs use test providers only |

Authoritative gate matrix: `docs/operations/MAINNET_READINESS.md`.

## 5. Deployment sequence for this change

1. Local: Reality service + dev profile DB + isolated devnet → `go test` + API tests.
2. Live-check against isolated devnet (anchors via `x/rights`/`x/verification`).
3. Optional: point service at public testnet RPC (read/anchor only) when tunnel
   URLs are verified live; never assume ephemeral URLs.
4. Docs in the same change (per `openspec/config.yaml` operations rules).

## 6. Optional future: minimal EVM sidecar (NOT in this change)

If the founder later wants EVM compatibility, the minimal honest shape is a
separate proposal (sidecar chain or Ethermint fork) with its own audit/legal
review. A draft outline may be attached to this change as a non-binding
appendix; implementation requires explicit approval and a new OpenSpec change.
