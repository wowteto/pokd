# POKD Network Architecture

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md). Status labels:
**I** implemented, **D** in development, **P** planned, **X** experimental.

## 1. Layers

```text
┌────────────────────────── Clients & services ──────────────────────────┐
│ explorer (static) · Go SDK · TypeScript SDK · mobile gateway ·         │
│ Home Node daemon · settlement adapters · indexer (P)                    │
├──────────────────────────── POKD L1 ───────────────────────────────────┤
│ CometBFT consensus (validators from x/authority)                        │
│ Cosmos SDK app: auth · bank · consensus · feegrant                      │
│  authority · identity · rights · verification · sponsorship ·          │
│  settlement · economics · agent · governance · nodecapital              │
├──────────────────────────── Storage ───────────────────────────────────┤
│ IAVL KV stores (per module) · application DB · snapshots                │
└────────────────────────────────────────────────────────────────────────┘
                 ▲                                   ▲
      Android verifier (source complete,       External settlement
      device test blocked)                     providers (off-chain)
```

## 2. Chain modules (**I**)

| Module | Responsibility | Store |
| --- | --- | --- |
| authority | validator set, power cap, runtime updates, EndBlock reconciliation | validator records, applied powers |
| identity | issuer/party registry, DID controllers | issuers, parties |
| rights | PER registry, lifecycle, delegations, compositions | rights, approvals, delegations |
| verification | mobile tasks, attestations, PoMV, disputes | tasks, attestations, PoMV, disputes |
| sponsorship | sponsor budgets, epoch quotas, feegrant grants | sponsors, usage |
| settlement | provider registry, requests, confirmations, disputes | providers, settlements |
| economics | budgets, GP, proofs, service tasks, rewards, badges, reputation, eligibility | one store |
| agent | agents, delegations, approvals, audit | one store |
| governance | bodies, members, proposals, votes, emergency powers | one store |
| nodecapital | nodes, projects, intents, orders, revenue, performance | one store |

Cross-module access is through keeper interfaces only (for example rights reads
settlement status; nodecapital reads economics budgets and settlement records).

## 3. APIs

- **Chain gRPC/REST:** module Msg and Query services (AutoCLI for many).
- **CometBFT RPC:** status, validators, block, tx, abci_query.
- **Mobile gateway (`chain/cmd/mobilegw`):** RPC proxy, `/info`, `/register`,
  `/tasks`, `/tasks/next`, `/attestations`, `/pomv`, `/webhooks/{provider}`,
  `/evm/confirm` (**I**).
- **Home Node (`node/home`):** `/health`, `/metrics`, `/node`,
  `/register` (admin-key) (**I**).
- **SDKs:** `sdk/go` (status/validators/block/tx/broadcast) and
  `sdk/typescript` (same over fetch) (**I**).

## 4. Data flow

1. A client signs a Cosmos transaction; the ante handler verifies signature,
   sequence, fees (optionally sponsored by feegrant).
2. Modules execute deterministic state transitions; events are emitted.
3. CometBFT finalizes the block; IAVL commits per-module stores.
4. Off-chain services query at a height and verify proofs.
5. Mobile verifiers fetch committed inputs, verify locally, sign canonical
   attestations, and submit them via a relayer.
6. Settlement evidence is verified off-chain by adapters and confirmed on-chain
   by provider signers.

## 5. Mobile verification path

Android verifier (Kotlin) → Home Node / gateway (HTTPS) → `x/verification`.
The device holds its own Ed25519 key (keystore-wrapped); the gateway only
relays after verifying the signature. Canonical byte formats are frozen with
cross-language vectors (`mobile/protocol/`).

## 6. Settlement adapters

`services/settlement-adapters` is a separate Go module defining
`SettlementAdapter` plus an in-memory `MockAdapter` (**I**), and verification
helpers for EVM receipts and HMAC webhooks (**I**). Real provider adapters are
**P** and require provider due diligence.

## 7. Deployment

- **Devnet:** 4–5 CometBFT validators on one host, one chain id, distinct ports;
  `scripts/localnet.ps1` (**I**).
- **Public testnet:** multiple independent operators, monitoring, explorer,
  published admission process (**P**).
- **Production:** geographically distributed validators, HSM keys, multi-party
  authority accounts, incident response (**P**).

## 8. Scaling notes

CometBFT throughput is bounded by block gas; PER definitions are off-chain so
chain state grows with records, not documents. Mobile work is pull-based and
batched. No benchmark numbers are claimed here: none have been measured
publicly.
