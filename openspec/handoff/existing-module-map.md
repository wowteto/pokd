# Existing Module Map → Reality Mapping (Phase Zero)

Date: 2026-12-15 · Rule: **extend, never rebuild** chain / consensus / validator /
node / account / block / network software. Evidence: proto files + `chain/app/app.go`.

## 1. On-chain modules (Cosmos, in `chain/x/`)

| Module | Msg surface (evidence) | Reality role | Disposition |
|---|---|---|---|
| `x/authority` | validator set add/remove/power/rotate, equivocation evidence | governance-assigned BFT power; unchanged | reuse as-is |
| `x/identity` | `RegisterIssuer`, `UpdateIssuerStatus`, `RegisterParty` (no query svc — gap G1) | issuer/party DIDs for Reality publishers & bounty sponsors | reuse; add query service only if Reality UI needs it (small extension) |
| `x/rights` | Issue/Activate/Exercise/Approve/Revoke/Transfer/Delegate/RevokeDelegation/Suspend/Resume/Settle/Compose (`rights/v1/tx.proto:14-25`) | PER commitments: reality asset rights, bounty claims, licence grants. Definitions are canonical CBOR, re-hashed on-chain, never stored | reuse as-is; Reality profiles added in `per/` types, not by forking the module |
| `x/verification` | RegisterVerifier (PoP), CreateTask, SubmitAttestation (Ed25519-signed, relayer untrusted), Open/ResolveDispute (`verification/v1/tx.proto:13-18`) | **PoUC substrate**: verifier attestations over reality evidence hashes; quorum → PoMV record → dispute window | reuse; PoUC task types/profiles are application data, not new consensus |
| `x/settlement` | RegisterProvider, CreateSettlement, SubmitConfirmation/Failure, OpenDispute, Reconcile (`settlement/v1/tx.proto:14-21`) | bounty/reward payout evidence binding to external PSP/EVM receipts; consumed-registry replay protection | reuse as-is |
| `x/economics` | RegisterBudget/RevokeBudget, AwardGoodnessPoints, SubmitContributionProof, Define/Accept/Complete/EvaluateServiceTask, IssueServiceReward, LinkRewardSettlement, MarkRewardSettled, badges, reputation, eligibility (15 Msgs) | Reality bounty funding (budgets), service tasks (verification work), GP rewards | reuse as-is |
| `x/sponsorship` | feegrant allowances + outstanding caps | fee sponsorship for mobile verifiers | reuse as-is |
| `x/agent` | agent registration + delegated authority limits | Agent Commerce identity/limits | reuse; Reality agent flows are app-layer usage |
| `x/governance` | proposals/votes with snapshot rules | parameter changes (quorums, caps) | reuse as-is |
| `x/nodecapital` | nodes/projects/intents/orders | out of Reality scope except shared reporting | untouched |

## 2. PER library (`per/`)

`per/canonical` (deterministic CBOR + fuzz-proven decode), `per/hash` (content
ids), `per/types` (profiles incl. PER-M market transfers **disabled** pending
legal review), `per/lifecycle`, `per/composition`. Reality definitions must be
encoded here; chain re-hashes and compares. No PII/raw media on-chain, ever.

## 3. Off-chain components that already exist

| Component | Path | Reality relevance |
|---|---|---|
| Settlement adapters | `services/settlement-adapters` (EVM receipt verify, HMAC webhook, mock) | external payment evidence; mock only in tests |
| Mobile gateway | `chain/cmd/mobilegw` | read/relay entry for web + Android; CORS + optional token |
| Chain-event webhooks | `chain/cmd/evtwebhook` | outbound notifications |
| TS SDK | `sdk/typescript` (wallet, tx builder, PER queries, networks) | browser Reality dApp client |
|Go SDK | `sdk/go` | service-side client |
| Wallet/Explorer MVP | `apps/wallet-explorer` | dApp shell to extend |
| Android verifier app | `mobile/android` + gateway | mobile attestation capture (verify/attest only, no BFT power) |
| Home Node daemon | `node/home` | local node ops, out of scope |

## 4. What does NOT exist (must be built new, off-chain, under Profile D)

1. **Reality application service** — media/event registry (hashes + URIs only),
   reality graph index/query, PoUC evidence bundles, bounty lifecycle UI/API.
   No SQL layer exists today (grep `postgres|sqlite|sql.Open` → no matches), so
   this service introduces PostgreSQL behind a repository interface
   (SQLite/in-memory dev profile; D1-compatible semantics = portable SQL subset,
   no provider-specific features in MVP).
2. **Indexer** — CometBFT Tx subscription → service DB (pattern exists in
   `evtwebhook`; Reality indexer is a new consumer, not a chain change).
3. **Reality dApp pages** — registry browse, graph view, bounty board, PoUC
   evidence viewer (extends `apps/wallet-explorer` patterns + TS SDK).

## 5. Explicit non-goals (from spec + repo constraints)

- No new native token, staking, mining, or token governance.
- No mobile CometBFT voting power.
- No custody of user funds; no PER-Core → regulated conversion automation.
- No GP for invitations/idle/empty GPU/fabricated contributions.
- No claim that a hash proves truth, or a settlement record proves payment.
