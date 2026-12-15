# POKD Real-Funds Attack Surface Audit — Round 3 (Funds Flow)

Independent security auditor pass (separate session, read-only with respect to
code; this report is the only file written). Method: manual attacker-side
trace of every money-moving message handler and gateway rail to its
authorization/binding checks, re-verification of the F-01..F-17 fixes from
`docs/security/AI_SECURITY_AUDIT_2026-12-14.md` specifically on money paths,
and a hunt for fake-settlement, double-claim, drain, and signing-oracle
attacks assuming real economic value. All findings below are **CONFIRMED in
code** (file:line cited); deployment-dependent consequences are labelled
hardening/residual where they are not directly exploitable as written.

> Worktree note: at audit time `chain/x/settlement` carried uncommitted
> changes adding `Params.Paused` / `MaxSettlementAmount` / `MsgUpdateParams`.
> Those were audited as present (see "Verified safe" §1). No other in-scope
> files changed during the audit.

## Verdict: BLOCK

One-line rationale: genuine single payments, single PoMV attestations, and
single settlements can still be multiplied into multiple settled rewards /
revenues / exercised rights, and revenue/budget amounts can be invented by
the recorder — the money bindings the F-13/F-07/F-02 fixes added are
incomplete on exactly the paths that move value.

## Scope checked

- `chain/x/settlement` (keeper, msg_server, types/genesis validation)
- `chain/x/economics` (budget, goodness, proofs, service tasks, rewards)
- `chain/x/nodecapital` (nodes, projects, intents, orders, revenue)
- `chain/x/sponsorship` (sponsors, feegrant grants, usage accounting)
- `chain/x/rights` (issue/activate/exercise/approve/revoke/compose/
  transfer/delegate/revoke-delegation/suspend/resume/settle) plus
  `per/{hash,types,composition,canonical}` as they bind definitions
- `chain/cmd/mobilegw` (`/webhooks/{providerID}`, `/evm/confirm`, auth
  middleware, relayer `runTx`, attestation/register relays)
- `services/settlement-adapters` (`webhook.go`, `evm.go`, `mock.go`,
  `adapter.go`)
- `chain/app/restrictions.go`; governance/authority emergency actions only
  insofar as they can reach money (they cannot — see Verified safe §9)
- Genesis export/import of the above modules (anti-replay registries)

## Findings

| ID | Severity | Title | Location | Status |
| --- | --- | --- | --- | --- |
| R3-01 | High | Revoked/suspended provider can still confirm; confirmation evidence has no uniqueness or binding on-chain | `chain/x/settlement/keeper/msg_server.go:144-167,301-317` | CONFIRMED |
| R3-02 | High | EVM txHash replay across settlements: in-memory consumed registry, restart loss, check/mark race, hash not bound to settlement/chain | `chain/cmd/mobilegw/main.go:634-670`; `services/settlement-adapters/evm.go:142` | CONFIRMED |
| R3-03 | High | EVM rail never verifies the payer (`From` vs `payer_ref`) or payment purpose | `services/settlement-adapters/evm.go:96-123`; `chain/cmd/mobilegw/main.go:625-655` | CONFIRMED |
| R3-04 | High | One settlement satisfies reward + revenue + right (cross-module double-use and re-linking) | `chain/x/economics/keeper/msg_server.go:407-416`; `chain/x/nodecapital/keeper/msg_server.go:480-493`; `chain/x/rights/keeper/msg_server.go:651-664` | CONFIRMED |
| R3-05 | High | Settlement payer/payee and obligation amount/currency are not bound at creation or linking; rights settle has no amount/currency/provider check at all | `chain/x/settlement/keeper/msg_server.go:99-107`; `chain/x/rights/keeper/msg_server.go:643-664` | CONFIRMED |
| R3-06 | High | Nodecapital revenue gross amount and operator/backer shares are invented by the recorder; order amounts never reserve or debit the budget | `chain/x/nodecapital/keeper/msg_server.go:255-277,387-423` | CONFIRMED |
| R3-07 | High | One PoMV attestation mints unlimited distinct proofs; `manual` proofs need no attestation; evaluator may equal contributor | `chain/x/economics/keeper/msg_server.go:121-175,210-222,601-618` | CONFIRMED |
| R3-08 | High | Single shared webhook secret for all providers defeats the F-17 provider binding; signed payload has no freshness/event uniqueness | `chain/cmd/mobilegw/main.go:45,709,729-732`; `services/settlement-adapters/webhook.go:32-58` | CONFIRMED |
| R3-09 | Medium | Sponsorship accounting is disconnected from real feegrant spend and from any sponsor balance; quota is post-hoc accounting only | `chain/x/sponsorship/keeper/msg_server.go:26-58,85-123,136-199` | CONFIRMED |
| R3-10 | High | Genesis export/import drops every anti-replay registry (consumed proofs, settlement-use, sponsorship outstanding/usage-tx, rights approvals) | `chain/x/economics/keeper/keeper.go:312-425`; `chain/x/nodecapital/keeper/keeper.go:259-340`; `chain/x/sponsorship/keeper/keeper.go:171-211`; `chain/x/rights/keeper/keeper.go:78-138` | CONFIRMED |
| R3-11 | Medium | PER delegation survives transfer: the former holder's delegate can still exercise a sold right | `chain/x/rights/keeper/msg_server.go:161-175,483-487` | CONFIRMED |
| R3-12 | Medium | Money premises are self-asserted 32-byte hashes: budget funding evidence and project legal review are never verified | `chain/x/economics/keeper/msg_server.go:30-58`; `chain/x/nodecapital/types/types.go:209-214`; `chain/x/nodecapital/keeper/msg_server.go:571-584` | CONFIRMED |
| R3-13 | Medium | `ComposeRights` accepts revoked/terminal/expired components and issuer-only bundling of other holders' rights; components are reusable across unlimited aggregates | `chain/x/rights/keeper/msg_server.go:361-390` | CONFIRMED |

## Per-finding detail

### R3-01 — Revoked provider can still confirm; no evidence uniqueness on-chain (High)

`SubmitConfirmation` (`msg_server.go:144-167`) requires only: signer ==
provider signer, module not paused, status `pending`, non-empty
`provider_ref`, 32-byte `confirmation_hash`. `load()` (301-317) never checks
`provider.Status`; active-provider is enforced only at creation (84-86).
The same applies to `SubmitFailure` (183-202) and `OpenDispute` (204-235).

Exploit: authority suspends/revokes a compromised provider
(`UpdateProviderStatus=revoked`) expecting its confirmations to stop. The
provider key still confirms every pending settlement it created, with any
hash/ref — e.g. `sha256("fake")` re-used as `ProviderRef`/`ConfirmationHash`
for ten different settlements. On-chain there is no uniqueness index on
either field, so one (real or invented) evidence item settles many
obligations; downstream `MarkRewardSettled`/`MarkRevenueSettled`/
`SettleRight` check only `settlement.Status == settled`.
This also means the mobilegw webhook/EVM verification can be bypassed
entirely by anyone holding the provider signer key (direct
`MsgSubmitConfirmation` via CLI) — gateway checks only guard the gateway
path, not the chain path.

Fix: in `load()`/confirm path require `provider.Status == Active`
(failure-reporting may be exempted deliberately); add on-chain registries
keyed by `(provider_id, provider_ref)` and by `confirmation_hash` rejected
on reuse; include settlement id in the accepted evidence binding (see
R3-02). Incident runbook until fixed: revoking a provider is insufficient —
set `Params.Paused=true` via `MsgUpdateParams` (blocks create+confirm).

### R3-02 — EVM replay across settlements (High)

The consumed-txHash registry is a gateway in-memory map
(`main.go:53,116`). The check at 634-641 takes the lock, releases it, then
network verification (655) and `runTx` (660) happen, and only afterwards is
the hash marked consumed (668-670) — a classic check-then-act race.
`ConfirmationHash("evm", txHash, block, amount, payee)` (`evm.go:142`)
binds neither settlement id nor chain id, and the settlement keeper stores
the hash/ref with no uniqueness (R3-01).

Exploit: one genuine EVM payment of X to payee P. (a) Restart mobilegw —
registry is empty; present the same txHash for a second pending settlement
with amount X / payee P (recurring rewards to the same payee make this
common). (b) No restart needed: fire two concurrent `/evm/confirm`
requests for two settlements; both pass the consumed check before either
marks it. Each settles a distinct reward/revenue/right for one payment.

Fix: enforce single-use on-chain (txHash as `provider_ref` unique per
provider/chain in x/settlement, atomically with confirmation); persist the
gateway registry across restarts (DB) and reserve-before-verify with
release-on-failure to close the race; bind chain id + settlement id into
the confirmation hash.

### R3-03 — EVM payer never verified (High)

`VerifyPaymentExact` (`evm.go:96-123`) checks tx hash, `To`, exact value,
receipt status/`To`, and confirmation depth. `EVMTransaction.From` and
`EVMReceipt.From` are parsed (lines 33, 40) and never compared. The gateway
handler (625-655) checks `payee_ref` is an EVM address and that the
client-supplied `expected_to` matches it — it never reads `payer_ref` from
the record and never passes a payer expectation to the verifier.

Exploit: any payment of amount X to P found on the (public) EVM chain —
a rent payment, an unrelated invoice, another customer's settlement
payment, or the payee paying *themselves* from a wallet they control that
is not the settlement's `payer_ref` (e.g. a contributor-payee settling
their own reward with a self-transfer) — confirms the POKD settlement.
Combined with R3-02 the same transfer settles repeatedly.

Fix: for the EVM rail require `payer_ref` to be an EVM address and
`tx.From == payer_ref` (receipt `From` likewise); reject if `payer_ref` is
not an address on this rail rather than silently skipping the check.

### R3-04 — Cross-module settlement double-use / re-linking (High)

F-13d made a settlement single-use *within* nodecapital revenues only.
Economics `LinkRewardSettlement` (407-416) has no consumed registry and no
reward-state check; nodecapital `LinkRevenueSettlement` (480-493) checks
only gross amount/currency plus its own use-key and ignores
`settlement.RewardId`/`RightsId`; rights `SettleRight` (651-664) checks
only `RightsId` + settled status and marks nothing used.
`CreateSettlement` explicitly allows `RightsId` **and** `RewardId` on one
record (`settlement/msg_server.go:105-107`).

Exploit: provider creates S(amount=5000, USD, reward_id=R, rights_id=RT).
One payment confirms S. Budget holder links S→R and authority marks R
settled; authority settles RT via S; if a revenue with gross=5000 USD
exists, authority links the same S to it and marks it settled. One
external payment discharges three on-chain obligations (and pays out
three times off-chain). Separately, both link handlers overwrite
`SettlementId` unconditionally, so a link can be swapped after settling.

Fix: single global settlement-consumption registry claimed atomically at
first link/settle across all three modules; require exactly one obligation
reference per settlement; add state guards (reward must be
`settlement_pending`, revenue must be `recorded`) and forbid re-linking a
linked/settled obligation.

### R3-05 — Payer/payee/obligation binding missing (High)

`CreateSettlement` (settlement 99-107) checks only amount>0, non-empty
currency/payer/payee, and that at least one of rights/reward id is set.
It does not verify the referenced reward/right exists, that amount/currency
match it, that `payee_ref` corresponds to the contributor/right holder, or
that `payer_ref` is the budget holder/order customer. Its id derivation
(114-123) does not even include payer/payee/currency.
`LinkRewardSettlement` adds amount/currency + `RewardId` equality
(economics 407-414) but never payee/payer. `LinkRevenueSettlement` checks
amount==gross only. Rights `SettleRight` discards the definition
(`record, _, err`, line 643) and checks **no amount, currency, provider
class, or payee at all** — a 1-unit settlement in any currency referencing
the right settles a valuable PER right (its `SettlementRequirements`
currency/provider_class, mandatory for contract/regulated profiles in
`per/types/validate.go:121-125`, are unenforced here).

Exploit: provider/authority creates settlement for victim reward R,
amount X, `payee_ref` = attacker's EVM/bank account. Attacker self-pays
(R3-03) or the provider forges the webhook (R3-08); link + mark-settled
then record R as paid while value went to the attacker. Rights variant
needs only a nominal settled amount.

Fix: validate obligation existence and amount/currency at creation (or at
link, in every consumer — including rights, using `def.Settlement`), bind
`payee_ref` to the contributor/right-holder payment account and
`payer_ref` to the budget holder/customer through an explicit,
verifiable mapping; reject settlements referencing unknown obligations.

### R3-06 — Nodecapital revenue terms invented; budget never debited (High)

`RecordRevenue` (nodecapital 387-423) takes `GrossAmount`,
`OperatingCost`, `Reserve`, `TaxAmount`, `OperatorBps`, `BackerBps` from
the caller (customer or authority) and computes shares from them. It never
compares `GrossAmount` to `order.Amount` (set at CreateOrder line 272),
never touches the economics budget, and the bps are not bound to any
project/intent terms. `CreateOrder` checks amount ≤ remaining budget at
creation (255) but records no reservation (266-277); completion/revenue
never debit it (`CompleteOrder` 309-341, `RecordRevenue` 366-459 contain
no budget write).

Exploit: order for 100 completes; customer/operator record gross =
1,000,000, costs 0, backerBps=9000 (gate satisfied by R3-12) → backer
share 900,000 recorded against a 100 order, linkable to a
1,000,000 settlement and markable settled. Inverse: gross genuine but
`OperatingCost=gross` or `BackerBps=0` zeroes the backer entitlement.
Budget side: N orders each pass the creation check against the same
remaining budget.

Fix: require `GrossAmount == order.Amount` (amendments via a new
explicit message); reserve budget at order creation and debit/settle the
reservation on revenue recording; snapshot share bps from the project's
support terms/intents at order creation, not from the revenue recorder.

### R3-07 — Proof cloning defeats F-07 single-use (High)

F-07's consumed-proof index (verified, §3 below) stops re-use of one
`ProofId`. But `SubmitContributionProof` (economics 129-175) for
`pomv`/`verification` kinds binds only (taskId present in PoMV list,
verifier pubkey, verifier DID == claimant): `EvidenceHash` is any 32
bytes, `Epoch` is unchecked, and
`proofID = deriveID(Did, Kind, EvidenceHash, TaskId, Epoch)` — vary the
evidence hash or epoch to mint unlimited distinct proofs from one PoMV
record (PoMV records are created per matching attestation,
`x/verification/keeper/msg_server.go:444-455`). There is no index marking
the (task, verifier) source as spent. `kind="manual"` (124-129) skips even
that binding. `DefineServiceTask` (210-222) sets contributor/evaluator
with no distinctness and no same-controller check, so one address
controlling two DIDs (identity `IsController` permits it) can
accept/complete self-attested proofs and self-approve.

Exploit: one honest attestation → proofs P1..Pn →
`CompleteServiceTask`/`CompleteOrder` (which check only the per-ProofId
consumed index, economics 266-273 / nodecapital 329-336) → n rewards /
order completions for one unit of work, draining budget records until
exhaustion. With `manual` proofs no attestation is needed at all.

Fix: derive `ProofId` from the PoMV source identity
`(taskId, verifierPubkey, resultHash)` and record source consumption at
proof *submission* (or completion) across both modules; bind `Epoch` to
the PoMV record's epoch and `EvidenceHash` to the accepted result hash;
remove or authority-gate `manual` proofs for value-bearing completions;
require evaluator controller ≠ contributor controller (and ≠).

### R3-08 — Shared webhook secret defeats provider binding (High)

mobilegw holds one `webhookSecret` for every provider
(`main.go:45`; flag/env resolution 76-96) and verifies all webhooks with
it (709). The F-17 fix binds the route `{providerID}` string to
`settlement.provider_id` (729-732) — but a legitimate provider A, who must
possess the shared secret to sign its own webhooks, can simply address
`/webhooks/{B}`, sign a payload naming B's settlement (amount/currency are
public on-chain), and forge B's confirmation. The payload type
(`webhook.go:32-38`) has no timestamp or event id, so captured
`failed`/`succeeded` webhooks replay indefinitely (chain pending-check
limits post-settlement replay, but a replayed `failed` front-running
`succeeded` kills a genuinely paid settlement). This contradicts the
design in `docs/economy/UNIVERSAL_SETTLEMENT.md:12` ("one shared secret
per provider") which the code does not implement; F-17 is therefore only
half-fixed.

Fix: per-provider secrets selected by route provider **and** re-checked
against the settlement's provider; unknown provider → reject. Add signed
timestamp + event id with a freshness window and a processed-event
registry; enforce `provider_ref` uniqueness per provider (with R3-01).

### R3-09 — Sponsorship accounting disconnected from reality (Medium)

Three compounding disconnects in x/sponsorship:
1. `RegisterSponsor` (26-58) records any `BudgetUpokd` with no balance or
   escrow check; the same account can register many SponsorIds each with a
   full budget.
2. `GrantSponsorship` sets the outstanding tracker (121) but nothing ever
   decrements it when the grantee actually spends the SDK feegrant or when
   it expires — only whole-sponsor `RevokeSponsor` zeroes it (238), and
   the module exposes no per-grantee revoke. Expired/consumed allowances
   permanently eat the budget (liveness), while `available` (98) is the
   only real cap and it is computed from this stale tracker.
3. `RecordUsage` (136-199) accepts any 32-byte hex `tx_hash` from the
   sponsor/authority (format check only, 160-162) with an arbitrary amount
   — no verification that a fee was paid, by whom, or under which grant.
   Quota/budget enforcement exists only in this post-hoc accounting; the
   actual SDK allowance spend is uncapped by `QuotaPerEpoch` at grant/use
   time. Fake usage inflates `SpentTotal` to freeze a sponsor's remaining
   budget (authority/sponsor griefing); unrecorded real spends understate
   it, and a consumed allowance can be re-granted against the same budget
   because outstanding replacement (94-99) assumes the old grant's spend
   was recorded.

No live drain beyond the sponsor's own signed allowances is claimed
(F-11's grant-time `available` cap holds within one SponsorId, §5) — this
is an accounting-integrity finding: `SpentTotal`/quota figures that
downstream relying parties read cannot be trusted in either direction.

Fix: derive usage from the feegrant keeper (allowance remaining delta) or
an ante-handler hook instead of self-reported tx hashes; decrement
outstanding on consumption/expiry with a sweep; add per-grantee revoke;
require sponsor balance ≥ budget (or escrow) at registration and enforce
quota at grant time.

### R3-10 — Export/import drops anti-replay registries (High, upgrade-conditional)

`ExportGenesis`/`InitGenesis` pairs omit the very keys the F-07/F-11/F-13
fixes added:
economics consumed proofs (`keeper.go:312-425` exports budgets/goodness/
proofs/tasks/rewards/badges/reputation/eligibility — no `ConsumedProof`);
nodecapital settlement-use (`259-340` — no `SettlementUseKey`);
sponsorship grant outstanding **and** usage-tx index (`171-211` — only
sponsors+usages; F-11's residual note understated this);
rights approvals (`78-138` — no `ApprovalKey`).

Exploit (on the export/import upgrade path, `chain/app/export.go`):
after migration a consumed proof completes a second task/order, a
settlement settles a second revenue, a usage tx_hash records twice, and a
sponsor re-grants its full budget while SDK feegrant allowances still
exist in x/feegrant state. Same class as R3-02's restart loss, but
permanent and total.

Fix: carry all four registries in genesis (new proto fields, duplicate
validation), with round-trip tests seeding consumed/used/outstanding
entries. Until then, export/import upgrades must be treated as
replay-enabling and avoided for value-bearing state.

### R3-11 — Delegation survives PER transfer (Medium)

`TransferRight` changes `HolderRef` (483-484) and touches nothing else.
`ExerciseRight` accepts the current holder **or any active delegate**
(161-175) without checking `delegation.HolderDid == record.HolderRef`.

Exploit: A delegates right to D, sells/transfers the right to B. D —
still an active delegate planted by A — exercises B's right
(Active→Exercised, auto-approved if no approval rules), burning/claiming
the value B paid for. Fix: revoke all delegations on transfer, and in
exercise require the delegation's holder to be the current holder.

### R3-12 — Self-asserted funding and legal-review hashes (Medium)

`RegisterBudget` (economics 30-58) requires only holder-DID control plus
the `BudgetRecord.Validate` shape (types 175-197): 32-byte
`FundingEvidenceHash` (any bytes), enumerated source string, any positive
`TotalAmount`. Nodecapital's C/D legal gate is likewise a length check:
`ProjectRecord.Validate` (types 209-214) and `nodeHasReviewedProject`
(msg_server 571-584) accept any 32-byte `LegalReviewHash`, including one
the project operator invented for their own node (F-13c stopped borrowing
a *victim's* node, not self-review).

Impact: fabricated budget records underpin task/reward records that
providers and authorities settle against; fabricated "legal review"
enables revenue-share (support type C/D, `BackerBps>0`) offerings with no
review ever occurring. On-chain no funds move for either (budgets are
external-funding claims), so impact materialises through every downstream
actor that trusts these records — precisely the real-funds deployment.

Fix: funding evidence and legal review must be signatures by the relevant
authority/reviewer DID over the budget/project hashes, verified in the
handlers (activation step), not length checks.

### R3-13 — ComposeRights state/ownership gaps (Medium)

`ComposeRights` (361-390) checks existence and per-component
issuer-or-holder control (the F-09a fix), but never component **state**:
revoked, settled, suspended, or expired components compose fine
`GetRight` is used directly, bypassing `loadAction`'s expiry transition).
An issuer can bundle a component it issued but no longer holds (control
of the *issuer DID* satisfies the check) into an aggregate it creates;
nothing locks a component, so the same right can appear in unlimited
aggregates and be double-counted by downstream consumers of
`CompositionRecord`. On-chain impact is limited (compositions are records;
no aggregate settle/exercise path exists), hence Medium.

Fix: require component state ∈ {Issued, Active} and unexpired at compose
time; require holder (not issuer-alone) control for components whose
current holder is not the composer; record component lock/one-active-
composition if aggregates are ever given economic effect.

## F-01..F-17 re-verification on money paths

- **F-01 (settlement dispute) — HOLDS.** Authority/provider-signer only,
  pending-only, 32-byte hex ref; settled is final; `Reconcile` returns
  disputed→pending (`settlement/msg_server.go:204-268`). Provider can
  repeatedly dispute its own pending settlement, but each time needs
  authority reconciliation — griefing bounded to a trusted party (§Residual).
- **F-02 (EVM forgery/SSRF) — HOLDS against RPC forgery, INCOMPLETE on
  replay/payer.** Client RPC ignored, endpoint disabled un-pinned, exact
  amount vs on-chain record, payee = `payee_ref`, receipt + hash binding +
  depth (`main.go:586-655`, `evm.go:96-143`) all hold. R3-02/R3-03 are the
  residual money paths; chain-ID pin remains optional and is not in the
  confirmation hash.
- **F-03 (gateway signing oracle) — HOLDS as fail-closed.** Non-loopback
  without token refuses to start (`main.go:103-105`); constant-time token
  compare (167-171); `--from` honours `-account`. Residuals: single
  shared token = any token holder can drive `/tasks`/`/register`/
  `/attestations` with the operator key; hard-coded
  `--keyring-backend test` (190, 219) must not hold a real signer.
- **F-04 (verification dispute griefing) — not a money path in this scope;
  PoMV creation spot-checked**: records are written only for attestation
  sets that reach quorum / valid resolution (`x/verification/keeper/
  msg_server.go:368-374,444-455`).
- **F-05/F-10/F-15 (agent/verifier registration) — out of Round-3 money
  scope**, not re-audited; rights delegations (distinct mechanism) are
  R3-11.
- **F-06 (emergency) — HOLDS for money.** Governance `executeAction`
  (`x/governance/keeper/msg_server.go:518-555`) can invoke only
  validator-set actions — no settlement/economics/nodecapital/sponsorship/
  rights action is reachable by proposal or emergency; emergency suspend
  is remove/decrease-only (259-295). The new settlement
  `Params.Paused` is authority-only with immutable authority
  (`settlement/msg_server.go:273-299`).
- **F-07 (self-attested proofs) — PARTIALLY HOLDS.** Same-`ProofId`
  single-use across economics tasks and nodecapital orders holds via the
  shared consumed index; `pomv`/`verification` source binding holds.
  Source-level cloning and `manual` bypass remain (R3-07).
- **F-08 (unauthenticated activation) — HOLDS** (holder or issuer
  controller, `rights/msg_server.go:111-123`).
- **F-09 (rights semantics) — PARTIALLY HOLDS.** (a) per-component control
  in compose holds as coded (state gaps are R3-13); (b) transfer/delegate
  permission checks + definition consistency hold, PER-M transfers remain
  disabled (449-451), and definitions are tamper-evident because
  `RightsID` hashes the whole canonical definition
  (`per/hash/id.go:33-39`); (c) issuer-approved same-signer liveness
  limitation remains as documented in Round 2.
- **F-11 (sponsorship allowances) — PARTIALLY HOLDS live, FAILS on
  lifecycle/migration.** Grant-time `available` cap and per-tx_hash usage
  idempotency hold within one SponsorId; R3-09/R3-10 are the residuals.
- **F-12 (governance tally/EndBlock) — HOLDS** for the money-relevant
  surface: EndBlock processes only active proposals
  (`msg_server.go:362-403`); no money actions exist to tally (F-06).
- **F-13 (cross-module bindings) — PARTIALLY HOLDS.** Reward↔settlement
  amount+currency, order budget-holder+currency, project↔node↔operator,
  and within-nodecapital settlement single-use all hold. Cross-*module*
  single-use, payer/payee binding, rights amount binding, and
  revenue↔order amount binding do not (R3-04/R3-05/R3-06).
- **F-14 (overflow) — HOLDS on the main money paths** (§6 list), with two
  hardening exceptions in Residual risks.
- **F-16 (zero-fee spam) — length caps hold** where applied (e.g.
  sponsorship IDs ≤128, `msg_server.go:31`); `MinGasPrices=0upokd`
  pre-mainnet gate unchanged. Money-relevant creation endpoints
  (settlements) are signer-gated to authority/provider, so unauthenticated
  state-bloat via settlement creation is not available.
- **F-17 (misc) — PARTIALLY HOLDS.** Distinct-controller approval counting
  (rights 213-264), delegation expiry exclusivity (`height >= expiry`
  skip, rights 167), rights-by-holder 1000-entry cap (query_server 64-66),
  and gateway `--from` account handling hold. The webhook provider binding
  is defeated by the shared secret (R3-08).

## Money paths verified safe (explicit)

1. **Settlement state machine.** Confirm/fail only by the provider signer
   and only from `pending` (`settlement/msg_server.go:144-202`); dispute
   only authority/provider from `pending`, settled final, authority
   `Reconcile` disputed→pending (204-268); provider registration/status
   authority-only with duplicate rejection (25-73); creation
   authority-or-provider with provider active (75-93); emergency pause
   blocks create+confirm and the per-settlement cap applies at creation
   (94-104, 153-161, 273-299) — note other modules' mark/settle handlers do
   not consult `Paused` (hardening, Residual).
2. **Economics reward issuance.** Approved-task only; budget active and
   unexpired; remaining-budget check at issue and `SpentAmount` debit in
   the same handler; task transitions to `reward_issued` so a task issues
   once; duplicate reward ids rejected (`economics/msg_server.go:301-376`).
   Task definition enforces budget currency match and amount ≤ remaining
   at define time (196-201) — define-time overcommit across tasks is
   backstopped by the issue-time check.
3. **Proof single-use by ProofId.** One proof completes at most one
   service task and at most one nodecapital order, cross-module
   (economics 265-273; nodecapital 328-336 via `IsProofConsumed`/
   `ConsumeProof`). (Source cloning is R3-07.)
4. **Nodecapital order/revenue state machines.** Budget holder ==
   customer, currency == budget currency, node active, amount ≤ remaining
   at order creation (219-287); accept/complete/delivery signer and state
   discipline (289-364); exactly one revenue per order via
   `customer_accepted → revenue_recorded` (366-459); revenue link checks
   amount == gross + currency and single-use within nodecapital
   (461-494); mark-settled authority-only with settled-status check
   (496-521).
5. **Sponsorship live caps.** Sponsor-account signer for
   register/grant, app-id match, height expiry, `available = budget −
   spent − (outstanding − existing)` grant cap, usage idempotent per
   `tx_hash`, overflow-safe quota/budget comparisons in `RecordUsage`
   (61-200). (Accounting realism is R3-09.)
6. **Rights lifecycle authorisation.** Issue: issuer controller + active
   issuer profile (33-67). Activate: holder/issuer (103-138). Exercise:
   state + permission + current holder or active delegate (140-198;
   delegate-after-transfer is R3-11). Approve: distinct-controller
   counting (200-284). Transfer: holder + transfer permission +
   non-transferable and PER-M gates (439-493). Delegate:
   holder + delegate permission + future expiry (495-546). Settle:
   authority + rights-id match + settled status (634-672; amount binding
   is R3-05). Definition substitution is prevented by content-hash ids
   (`per/hash/id.go:33-39`, deterministic CBOR `per/canonical`).
7. **Gateway/EVM/webhook rails (forgery resistance, excl. R3-02/03/08).**
   Operator-pinned EVM RPC only, client `rpc_url` ignored, endpoint
   disabled when unpinned (`main.go:586-589`); amount must equal the
   on-chain settlement amount as `big.Int` (595-624); `payee_ref` must be
   a 0x address and equal `expected_to` (625-633); adapter verifies tx
   hash binding, exact value, receipt success and `to`, and confirmation
   depth (default 12) (`evm.go:96-143`); chain-id checked when pinned
   (644-654). Webhook: `hmac.Equal` verify, empty secret fails closed,
   amount/currency cross-checked against chain state before relay
   (`webhook.go:41-58`, `main.go:702-770`); no hard-coded secret (random
   ephemeral fallback, 83-96). Attestations: gateway verifies Ed25519
   over store-side task input hash before relaying and the chain
   re-verifies (512-552). Auth: fail-closed non-loopback-without-token
   (103-105), constant-time compare (167-171).
8. **Mock adapter unreachable.** `NewMockAdapter` is referenced only by
   `services/settlement-adapters/*_test.go`; neither mobilegw nor any chain
   module instantiates it. (Deployments must still never register a
   `mock` provider with a real signer — Residual.)
9. **Emergency/governance cannot move money.** `executeAction` reaches
   only authority validator add/remove/power/rotate
   (`x/governance/keeper/msg_server.go:518-555`); emergency suspend cannot
   add validators or rotate keys and power updates must strictly decrease
   (259-295). No governance path calls settlement/economics/nodecapital/
   sponsorship/rights handlers.
10. **Send restrictions.** `NonTransferableSendRestriction`
    (`chain/app/restrictions.go:20-31`) blocks user→user sends; exemptions
    are empty-address mint/burn and genuine module accounts only — a user
    cannot claim a module address. Direction is fail-safe for upokd
    (it ignores the coin set and blocks all denoms user→user).
11. **Overflow-safe money arithmetic (main paths).** Goodness balance
    pre-check (`economics:99-102`); budget `Total−Spent` comparisons under
    the `Spent ≤ Total` invariant maintained by `BudgetRecord.Validate`
    and the issue path; sponsorship quota/budget comparisons formed
    without `Spent+Amount` (sponsorship 175-180); nodecapital stepwise
    distributable clamp + `(d/10000)*bps + (d%10000)*bps/10000` shares in the
    msg path (412-423); EVM amounts compared as `big.Int` end-to-end;
    settlement amount `>0` plus new authority cap. Tests: `go test` for
    x/settlement, x/economics, x/nodecapital, x/sponsorship, x/rights,
    app (chain) and settlement-adapters all pass; `go vet` clean on the
    same packages — the findings above are logic/binding gaps, not
    crashes the suite catches.

## Residual risks / hardening (not separate findings)

## Remediation addendum (2026-12-15)

All High findings remediated in code with regression tests; live drills in
`webhook-test` (bad-sig, amount mismatch, per-provider isolation, emergency
pause) and `e2e-test` (PoMV-bound proof → reward → webhook-settled) pass.

| ID | Disposition |
| --- | --- |
| R3-01 | **Fixed.** Confirm requires provider Active (failure: not Revoked; dispute by provider: not Revoked). Confirmation hash + (provider, provider_ref) uniqueness indexes enforced in `SubmitConfirmation` and rebuilt on genesis import via `setSettlement`. |
| R3-02 | **Fixed.** Chain-side uniqueness (above) is the durable single-use enforcement; gateway reserves txHash before verification (race closed in-process) and submits a settlement+chain-bound confirmation hash. |
| R3-03 | **Fixed.** EVM rail requires `payer_ref` to be an EVM address and verifies `tx.From` (and receipt `From` when present) equals it (`VerifyPaymentExact` expectedFrom). Purpose/memo binding remains impossible on native transfers — accepted residual; payer binding + uniqueness prevent the described replay/self-pay attacks. |
| R3-04 | **Fixed.** Global consumption registry: `SettlementRecord.consumed_by` claimed atomically via `ConsumeSettlement` from economics link, nodecapital link, and rights settle (namespaced refs, idempotent same-consumer, cross-consumer rejected). Exactly-one obligation reference enforced at creation; link state guards (pending reward / recorded revenue) and no re-linking to a different settlement. |
| R3-05 | **Fixed (bounded).** Creation: exactly one obligation ref. Link paths bind amount+currency (pre-existing) plus payer (`payer_ref` == budget holder / order customer DID convention). Rights settle binds definition currency, provider class (provider id or adapter kind), and payee (`payee_ref` == current holder DID). Residual: PER definitions carry no numeric obligation amount (hash-committed terms), so rights amount binding is structural (currency/provider/payee), not numeric — documented, not hidden. |
| R3-06 | **Fixed.** `GrossAmount == order.Amount` enforced; budget actually debited via `SpendBudget` at revenue recording (active/expiry/remaining checked). Cost/bps remain recorder-reported within those bounds (customer/authority co-signature required) — residual recorded-revenue honesty still rests on recorder + customer acceptance. |
| R3-07 | **Fixed.** PoMV source index: one (did, task, verifier) source mints at most one proof; epoch bound to PoMV record. `manual` proofs can no longer complete tasks, award badges, or count for eligibility/reputation. Evaluator must differ from contributor (DID and controller). |
| R3-08 | **Fixed.** Per-provider webhook secrets (`-webhook-secrets` JSON / `POKD_WEBHOOK_SECRETS_JSON`), unknown provider rejected, verified live (cross-provider forgery 401). Optional signed timestamp freshness (±5 min) + event-id dedupe in gateway; chain-side provider_ref uniqueness covers restart replay for settlements. |
| R3-09 | **Partially fixed.** Outstanding allowances now derived live from x/feegrant state (expiry-aware; survives import), per-grantee `RevokeGrant` added, sponsor balance ≥ budget enforced at registration. Residual: `RecordUsage` still trusts sponsor/authority-reported tx hashes (format + idempotency only) — deriving usage from feegrant spend deltas is future work; quota remains accounting-layer, actual spend is capped by the real allowances themselves. |
| R3-10 | **Fixed (except usage-tx index history).** Genesis rebuilds: settlement evidence indexes (via setSettlement), economics consumed-proof + proof-source indexes (from tasks/proofs), nodecapital settlement-use (from revenues), rights approvals (now genesis-carried records), sponsorship usage-tx index (tx hashes now persisted on UsageRecord). Sponsorship grant KV is rebuilt best-effort at import; caps derive live from feegrant regardless. |
| R3-11 | **Fixed.** Transfer revokes all active delegations; exercise requires delegation.HolderDid == current holder. |
| R3-12 | **Documented residual.** Funding-evidence/legal-review hashes remain self-asserted 32-byte commitments; signature-bound activation by funder/reviewer DIDs is designed future work (architecture §6), not silently claimed as verified. |
| R3-13 | **Fixed.** Compose requires Issued/Active + unexpired components and current-holder control for every component (issuer-alone bundling rejected). Component locking/one-active-aggregate remains future work if aggregates gain economic effect. |

Live verification after remediation: `webhook-test` PASS (incl. per-provider
isolation + pause drill), `e2e-test` PASS (movclient PoMV → pomv proof →
reward → webhook-settled → reward settled), full chain + adapters test
suites pass, gosec 0 findings.

- **Trusted-key concentration.** Module authority keys (register provider,
  issue reward as alternate signer, link/mark/settle, record sponsorship
  usage/revoke, pause) and the provider signer key are each single keys
  whose holder can falsify the records they attest (R3-01). Before real
  funds: HSM/KMS or multisig for every authority + provider signer,
  separation between the PSP webhook-signing identity and the chain
  signer, and alerting on confirm/link/mark sequences. mobilegw currently
  hard-codes `--keyring-backend test` (`main.go:190,219`) — the operator/
  provider key must never live in a test keyring at real value.
- **Gateway client credential.** One shared token for all mobile clients
  (`main.go:154-174`); any holder can create tasks/registrations under the
  operator key. Per-client tokens, scoping, and rate limits remain future
  work (F-03 residual). Empty-token loopback mode must not sit behind a
  reverse proxy. `/webhooks/` prefix exemption is safe only because the
  mux has no other handler under that prefix.
- **Pause completeness.** `Params.Paused` blocks settlement create/confirm
  but economics/nodecapital/rights mark/settle handlers still act on
  already-settled records while paused; decide whether pause must also
  freeze marking, and note again that provider *revocation* alone does not
  stop confirmations (R3-01).
- **EVM RPC trust and configuration floor.** A compromised pinned RPC can
  invent receipts that pass every adapter check; chain pin is optional
  (644-654) and `-evm-confirmations 0` silently disables depth checking
  (`evm.go:128`). Require a pin and a minimum depth in the gateway, and
  consider header/light-client verification for high value. Also: native
  transfers carry no memo, so purpose binding (R3-03) cannot be fully
  solved on this rail — unique-amount or invoice-reference schemes should
  be documented as accepted risk if retained.
- **Relinking/state guards.** Add state checks to both link handlers
  (R3-04 fix) independent of the global registry.
- **Overflow hardening.** `RevenueRecord.Validate` still computes
  `distributable * bps` directly (`nodecapital/types/types.go:241-245`):
  for distributable ≳9.2×10¹⁴ minor units at 10000 bps this wraps and the
  (correct, stepwise) msg-path shares then fail validation — a
  safe-reject/DoS for very large revenues, not a theft. Use the stepwise
  formula in `Validate` too. `totalOutstanding` sums unchecked
  (`sponsorship/keeper/keeper.go:140-145`); safe under the live grant-cap
  invariant, but make it overflow-checked before relying on it near
  `MaxInt64` budgets.
- **Known documented limitations carried over.** F-09c issuer-approved
  transfers need holder+issuer same-signer (liveness); `MinGasPrices=0`
  spam gate (F-16) still open pre-mainnet; sponsorship allowance expiry
  vs sponsor height expiry use different clocks (bounded by the
  outstanding cap live, but see R3-09); genesis itself is trusted-init —
  crafted genesis state is out of model for every module.
- **Minor binding hygiene.** Settlement ids exclude payer/payee/currency
  (`settlement/types/types.go:64-79`) — predictable and field-insensitive
  (nonce loop prevents overwrite, so impact is limited to predictability);
  currency strings are compared case-sensitively (`USD` ≠ `usd` → DoS
  only); gateway `settlementAmount` has a `float64` fallback
  (`main.go:686-697`) that would truncate amounts >2⁵³ if a JSON number
  ever appears instead of the normal proto string form — prefer
  string/`json.Number` only.
- **Dispute extortion surface after F-01.** Only authority/provider can
  dispute a settlement and only from `pending`; the residual wedge is a
  provider disputing its own settlement until authority reconciles —
  bounded, trusted-party, and now always resolvable.
