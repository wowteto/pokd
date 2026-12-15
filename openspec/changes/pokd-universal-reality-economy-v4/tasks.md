# Tasks: POKD Universal Reality Economy v4 — through Phase 2

Isolation: worktree `pokd-reality`, branch `feat/integrate-pokd-reality-per`.
Reality dev ports separate from original testnet (26657/8080/5173 untouched):
service 8090. Phase 0 = 2026-12-15 audit (7 handoff reports). This file covers
Phase 1 (below, done) and Phase 2 MVP (§21.4) + tests (§21.5). Expansion
(§21.6) is explicitly NOT in this pass.

## 1. Phase 1 — OpenSpec design

- [x] 1.1 proposal.md / design.md with Profile D deviation and security section
- [x] 1.2 All 17 capability delta specs (reality-object … chain-integration)
- [x] 1.3 `openspec validate pokd-universal-reality-economy-v4` passes
- [x] 1.4 Baseline tests re-run before modifications (chain/per/adapters/sdk-go/
      home/TS all PASS, 2026-12-15)

## 2. Chain adapter + indexer

- [x] 2.1 `services/reality/chain.go`: Cosmos RPC adapter (status, broadcast,
      tx search); EVM methods return `ErrEVMNotSupported`
- [x] 2.2 `indexer.go`: checkpointed block applier with reorg rollback + events
- [x] 2.3 Tests: fake-transport adapter, EVM-method errors, reorg rollback
- [x] 2.4 Build + `go test ./...` for the module

## 3. Stores

- [x] 3.1 Repository interface + MemStore (complete) + FileStore snapshot
- [x] 3.2 SQLStore (database/sql, portable schema) + `migrations/001_init.sql`
- [x] 3.3 Tests: CRUD, idempotency records, checkpoint persistence (mem/file)

## 4. Reality Object registry (RO-1)

- [x] 4.1 Object create/list/get + versions/supersede; taxonomy A–I validation;
      synthetic labelling; coarse location reduction; PII/raw-media rejection
- [x] 4.2 Tests: registration, versioning, privacy rejection, synthetic label
- [x] 4.3 Docs: RO-1 field mapping in service README

## 5. Offers + pricing

- [x] 5.1 Offer create/list/get/withdraw + quote; FIXED/PER_UNIT; billing-unit
      and rights-scope validation; Ed25519 signature verification per version
- [x] 5.2 Tests: signature tamper rejection, missing unit, withdraw, expired
      quote, price-field separation on orders
- [x] 5.3 Docs updated in same change

## 6. Basic PER rights + activation gates

- [x] 6.1 Rights create/get/assign/authorize/revoke; lifecycle states;
      regulated class disabled; activation requires authority+payment+
      fulfillment conditions
- [x] 6.2 Tests: paid-but-not-delivered stays inactive; all-conditions activates;
      unauthorized assign rejected
- [x] 6.3 Docs updated

## 7. Agents + discovery

- [x] 7.1 Agent register/get/policy/revoke; search objects/offers endpoints;
      spending-policy enforcement on orders (single/daily, currency, category)
- [x] 7.2 Tests: over-limit rejection, self-escalation rejection, discovery parity
- [x] 7.3 Docs updated

## 8. Payment adapter + orders + receipts

- [x] 8.1 Manual/HMAC adapter (reuses settlement-adapters signature scheme);
      order create → payment request → verify → settle; duplicate/replay
      rejection; receipt retrieval; refund reference recording
- [x] 8.2 Tests: valid callback, forged callback, amount mismatch, duplicate
      claim, replay, refund reference
- [x] 8.3 Docs updated (evidence-not-custody wording)

## 9. PoF + disputes + proofs/bounties (MVP records)

- [x] 9.1 Fulfillment create/get with models AUTOMATIC / BUYER_ACKNOWLEDGED /
      INDEPENDENTLY_VERIFIED / MILESTONE / USAGE_METERED; delivery-hash checks
- [x] 9.2 Proof records (PoUC types incl. PoUC-Pricing scope) + dispute create
      on fulfillment/order suspending linked rights
- [x] 9.3 Bounty records: funded/unfunded honesty, minimal lifecycle
- [x] 9.4 Tests: fulfillment failure blocks activation, dispute suspension,
      unfunded labelling, duplicate submission rejection

## 10. Minimal marketplace + API hardening

- [x] 10.1 Server-rendered listing + object detail from same data as API;
      asking-price labelling rules; no fabricated stats
- [x] 10.2 Auth (optional token like gateway), rate limiting, idempotency on
      all mutations, audit log writes, error envelopes
- [x] 10.3 Tests: unauthorized mutation rejected, idempotent retry, privacy
      class visibility in listings

## 11. Phase 2 verification + report

- [x] 11.1 Full module test suite green; `gofmt` clean; existing suites
      (chain/per) still pass
- [x] 11.2 MVP user-story E2E test: register → signed offer → agent discovery
      → policy → order → payment → delivery → PoF → PER ACTIVE → receipt
- [x] 11.3 Live smoke (optional, isolated devnet only): service health +
      chain adapter status against a Reality-port devnet; record evidence
- [x] 11.4 Final engineering report (§21.7) in commit/PR text; commit + push
      branch only
