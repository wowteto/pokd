# POKD DApp Capability Matrix

Ground truth from chain code at v1.0-rc.1 (autocli declarations in
`chain/x/*/module.go`, gateway routes in `chain/cmd/mobilegw`, CometBFT
v0.40.1 JSON-RPC). Status keys: **YES** implemented · **PARTIAL** implemented
with constraints · **NO** missing (minimal fix noted).

## Transports

| Transport | Status | Notes |
|---|---|---|
| CometBFT JSON-RPC (public testnet via Cloudflare tunnel) | YES | `status`, `block`, `blockchain`, `validators`, `tx`, `tx_search`, `broadcast_tx_sync/commit/async`, `abci_query`, `health` |
| WebSocket events (`/websocket`, `tm.event='Tx'`) | YES | Used by `cmd/evtwebhook`; explorer can subscribe live |
| gRPC query services via `abci_query` | YES (per module below) | Proto-encoded requests; responses are proto bytes in `response.value` (base64) |
| Gateway HTTP (`mobilegw`) | YES | `/info /status /validators /block /register /tasks /tasks/next /attestations /pomv /query/rights /query/right /query/delegation /webhooks/{providerID} /evm/confirm`. Pièce: tx relay + PER reads + payment rails |
| Outbound event webhooks (chain → developer) | YES | `cmd/evtwebhook` + signed delivery (see WEBHOOK_GUIDE.md) |

## Per-module interfaces (Msg = tx, Q = query)

| Module | Tx (Msg) | Query | Notes |
|---|---|---|---|
| authority | add/remove/update-power/rotate-key/record-equivocation-evidence | — (no query service) | Validator set readable via CometBFT `/validators` |
| identity | register-issuer/update-issuer-status/register-party | **NO query service** | Parties/issuers not queryable on-chain (gap G1) |
| rights (PER) | issue/activate/exercise/approve/revoke/compose/transfer/delegate/revoke-delegation/suspend/resume/settle | right/composition/delegation/rights-by-holder | Full PER lifecycle implemented incl. `PER-M` (`IssuerApproved` & `FreeWithPolicy`) |
| verification | register-verifier/update-verifier-status/create-task/submit-attestation/open-dispute/resolve-dispute | task/attestations/verifier/pomv/dispute | Mobile PoMV network |
| sponsorship | register-sponsor/grant-sponsorship/record-usage/revoke-sponsor/revoke-grant | sponsor/usage | Real x/feegrant allowances; upokd fee unit |
| settlement | register-provider/update-provider-status/create-settlement/submit-confirmation/submit-failure/open-dispute/reconcile/update-params (pause+caps) | settlement/provider | Universal payment rail incl. emergency pause |
| economics | register-budget/revoke-budget/award-goodness/submit-proof/define-task/accept/complete/evaluate/issue-reward/link-settlement/mark-settled/award-badge/revoke-badge/update-reputation/evaluate-eligibility | budget/task/reward/proofs-by-did/goodness/badges-by-did/reputation/eligibility | Compensation loop complete (e2e-verified) |
| agent | register-agent/create-delegation/revoke-delegation/request-approval/decide-approval/execute-action | agent/delegation/audit-by-agent | Delegated signing with limits/approvals |
| governance | create-body/add-member/update-member-status/submit-proposal/vote/execute-proposal/emergency-suspend/ratify-emergency | body/member/proposal/votes | Timelocked; emergency suspend-only |
| nodecapital | register-node/update-node-status/publish-project/close-project/record-support-intent/create-order/accept-order/complete-order/accept-delivery/record-revenue/link-revenue-settlement/mark-revenue-settled/update-performance | node/project/order/revenue/performance | Node economy + revenue shares |
| bank/auth (SDK) | MsgSend (upokd **user→user blocked by send restriction**), feegrant msgs | Balance/Account via abci_query | Module-account sends exempt (fees/faucet path) |

## Gaps & minimal fixes

| Gap | Impact | Minimal fix |
|---|---|---|
| G1 identity has no query service | Wallet/DApp cannot verify party/issuer existence or controllers on-chain | Add `pokd/identity/v1` Query service (Party/Issuer by DID) + handlers + autocli (proto regen, small) |
| G2 no faucet | New testnet wallets have 0 balance; most txs need 0 fee (`0upokd` accepted) but confusing UX | Genesis-funded faucet account registered as module account (send-restriction exempt) + tiny faucet service/CLI; or sponsor-grant demo flow |
| G3 HD mnemonic wallet | Wallet MVP uses private-key import/export + encrypted keystore; no BIP39 yet | Vendor BIP39 wordlists as data files + PBKDF2 seed derivation (next Wallet iteration) |
| G4 rights-by-holder only via gateway or abci_query with proto encoding | Explorer needs gateway URL or manual proto | SDK `per.ts` abci_query helpers (this delivery); gateway endpoint exists for app convenience |
| G5 no tx history API per account | Explorer history = `tx_search` by sender event (CometBFT indexes txs; sender is inside tx bytes) | Use gateway/evtwebhook indexer or tx_search on message sender events where emitted (best-effort; document limits) |
| G6 mainnet network config | Must not hardcode testnet | SDK `networks.js`: local/testnet/mainnet(placeholder, disabled until launch gates) — this delivery |

## Security invariants for DApps

- Keys stay client-side; signing happens in wallet only; gateway/servers never see private keys (attestation signatures are verified, keys are not submitted).
- Every tx requires explicit user approval in the wallet UI; no background signing.
- Testnet and mainnet keys/accounts are isolated by chain-id + network config; mainnet config ships disabled until launch gates close.
- Money-moving actions surface exactly what will be signed (type, amount, counterparty) before approval.
