# Tasks: Integrate POKD Reality + PER

Isolation reminder: all work in worktree `pokd-reality` on branch
`feat/integrate-pokd-reality-per`. Reality devnet/service use dedicated ports
(nodes 27657+, gateway 8180, service 8090, web 5174). Never signal the original
testnet processes (26657/8080/5173).

## 1. Phase Zero (blocking gate) — DONE 2026-12-15

- [x] 1.1 Baseline tests with no source changes (chain, per, adapters, sdk/go,
      node/home, TS SDK) — all PASS; recorded in `openspec/handoff/pokd-chain-audit.md`
- [x] 1.2 Runtime capability probes (CometBFT RPC, gRPC, ports, `eth_*` absence)
      in `rpc-capability-matrix.md` + `evm-compatibility-report.md`
- [x] 1.3 Module map and risk register (`existing-module-map.md`,
      `integration-risk-register.md`)
- [x] 1.4 EVM profile decision: **D** (stop contracts; PER interfaces + signed
      off-chain attestations; optional sidecar proposal only)
- [x] 1.5 Deployment readiness + DB decision (`deployment-readiness.md`:
      PostgreSQL profile, repository interface, SQLite dev profile)

Validation: `openspec validate integrate-pokd-reality-per` — see §8 gate.

## 2. PER reality profiles (per/ library)

- [ ] 2.1 Add reality profile types (media reference, event claim, bounty
      claim, licence) to `per/types` with validation; PER-M/regulated profiles
      remain disabled and fail validation
- [ ] 2.2 Unit tests: deterministic encoding, id stability, mutation changes
      id, forbidden-field rejection
- [ ] 2.3 Build + `go test ./...` in `per/`; update PER docs in same change

## 3. Reality service foundation (services/reality/)

- [ ] 3.1 Module skeleton: config (ports above), health endpoint, structured
      logging, graceful shutdown, full HTTP timeouts
- [ ] 3.2 Repository interface + PostgreSQL implementation + plain-SQL
      migrations; SQLite dev profile with identical semantics
- [ ] 3.3 Chain client: typed Msg/query wrappers over existing modules via
      CometBFT RPC/gRPC (rights, verification, economics, settlement, agent,
      identity); idempotent anchoring with height/tx capture
- [ ] 3.4 Build + unit tests (`go test ./...`), lint clean

## 4. Registry + graph

- [ ] 4.1 Registry API: create/list/get/revoke/supersede references
      (hash+URI only), finality labels, forbidden-payload rejection
- [ ] 4.2 Graph index writes (composition edges, holder links) + bounded
      neighbourhood/traversal reads with provenance
- [ ] 4.3 Indexer: CometBFT Tx-event consumer projecting anchored state;
      rebuild command
- [ ] 4.4 Build + tests incl. rebuild-after-drop scenario; API docs updated

## 5. PoUC verification + bounties

- [ ] 5.1 PoUC bundles: evidence references, bundle hash, task creation via
      `x/verification`, attestation collection, quorum/dispute handling
- [ ] 5.2 Bounties over `x/economics` budgets/service tasks: funded-only
      creation, proof-gated single-use rewards, evaluator separation,
      lifecycle queries with chain refs
- [ ] 5.3 Live-check on isolated devnet: register → verify (quorum) →
      bounty reward → settled, mirroring `e2e-test` evidence strings
- [ ] 5.4 Build + tests; negative tests (idle/fabricated proof, double claim,
      dispute blocks payout); docs updated

## 6. Settlement + agent commerce

- [ ] 6.1 Settlement binding through existing adapters/registry; evidence
      wording in API responses; single-consumption enforced
- [ ] 6.2 Agent mandates via `x/agent`/`x/identity`: scoped writes, limit
      checks, no self-approval, audit trail queries
- [ ] 6.3 Build + tests incl. replay/cross-provider/mandate-exceeded cases;
      webhook guide reference updated

## 7. dApp + SDK

- [ ] 7.1 TS SDK Reality helpers (registry/graph/bounty/PoUC queries via
      service API + chain queries), networks remain the only endpoint source
- [ ] 7.2 dApp pages (registry, graph, bounty board, PoUC viewer, PER
      portfolio) extending Wallet/Explorer patterns; finality labels verbatim;
      mainnet signing stays disabled
- [ ] 7.3 Browser verification (desktop + mobile viewport), console-error
      check, screenshots archived; TS unit tests green (existing 12 + new)

## 8. Verification, docs, release hygiene

- [ ] 8.1 `openspec validate integrate-pokd-reality-per` passes; delta specs
      match implemented behaviour (fix specs or code, never both silently)
- [ ] 8.2 Full regression: chain/per/adapters/sdk-go/home tests, TS tests,
      isolated-devnet Reality E2E; record exact evidence strings
- [ ] 8.3 Docs in same change: `docs/developers/` Reality guide, capability
      matrix update, MAINNET_READINESS delta (gates unchanged, honestly)
- [ ] 8.4 Independent review pass (reviewer agent) before merge; findings
      fixed or explicitly deferred with risk-register entries
- [ ] 8.5 Commit on `feat/integrate-pokd-reality-per` and push **branch only**
      (never force-push or rewrite `main` from this worktree)
