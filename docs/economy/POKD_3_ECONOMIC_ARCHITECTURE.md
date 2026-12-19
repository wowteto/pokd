# POKD 3.0 Economic Architecture

Version: 3.0-draft. Status: M0 (architecture & compatibility) + incremental code.

## 1. Audit summary (existing system)

| Layer | Existing implementation | 3.0 reuse |
| --- | --- | --- |
| Consensus | CometBFT + `x/authority` (tokenless, power-capped) | Unchanged. Marketplace/performance never affect voting power. |
| PER Core | `per/` library (canonical CBOR, ids, lifecycle, composition) + `x/rights` | Extend Rights Object schema (v2 fields, backward compatible) |
| Identity | `x/identity` issuers/parties (genesis + runtime registration) | Add holder/eligibility lookups as needed |
| Verification | `x/verification` tasks + signed attestations + PoMV | Unchanged; feeds contribution proofs |
| Economics | budgets, GP, proofs, service tasks, rewards, badges, reputation | Add eligibility evaluations |
| Settlement | `x/settlement` + adapter interface/mock | Unchanged; PER settle msg already gates on it |
| Node capital | `x/nodecapital` nodes/projects/orders/revenue/performance | Add tax field to revenue waterfall |
| Governance | `x/governance` bodies/proposals/emergency | Unchanged; legal gates are genesis/params + code checks |

## 2. Logical modules (A–L) → implementation mapping

| 3.0 module | Implementation home | Permission policy |
| --- | --- | --- |
| A. PER Core Protocol | `per/` + `x/rights` | Issuer authorization (`x/identity` profiles) |
| B. PER Identity & Credentials | `x/identity` + economics badges/reputation | Authority awards; GP non-transferable |
| C. PER Service Rights | `x/economics` rewards + `x/rights` (contract profile) | Funded budget + acceptance + settlement |
| D. PER Project Rights | `x/nodecapital` projects/revenue + PER-P classification | Disclosure hashes (`LegalReviewHash` optional) |
| E. PER Governance Rights | `x/governance` + PER-G classification | Body membership; no token voting |
| F. Transfer & Eligibility Engine | `x/rights` transfer/delegate + economics eligibility | Policy & permission checks (`IssuerApproved` or `FreeWithPolicy` for PER-M) |
| G. Marketplace Infrastructure | Read APIs (queries) + transfer engine | Active (`IssuerApproved` & `FreeWithPolicy` enabled on PER-M) |
| H. Valuation & Disclosure | Project/revenue records + portfolio query | No fabricated prices; sourced fields only |
| I. Settlement Interface | `x/settlement` + `services/settlement-adapters` | Provider-signed confirmation only |
| J. Network Revenue Engine | `x/nodecapital` revenue ledger + `x/economics` budgets | Contract bps; loss floor zero; taxes explicit |
| K. Node Capital Marketplace | `x/nodecapital` projects/orders | Disclosure hashes; no custody |
| L. Genesis Contribution Economy | `x/verification` + economics proofs/badges/reputation | Proof-backed; no auto-conversion to financial rights |

## 3. Economic separation (binding)

GP ≠ Contribution Proof ≠ Genesis credential ≠ PER-N/S/P/G/M. No code path
converts one into another automatically. Service rights require a funded budget;
project rights require a registered project + agreement; market-eligible rights
require separate legal activation (disabled by default).

## 4. Compatibility

- Rights Object v2 fields are `omitempty`: v1 definitions encode identically and
  remain valid (hash stability tested).
- No existing module is removed. New chain state is additive (new record types,
  one new optional revenue field with genesis compatibility: zero tax = old math).
- Migration plan: [POKD_3_MIGRATION_PLAN.md](../architecture/POKD_3_MIGRATION_PLAN.md).
