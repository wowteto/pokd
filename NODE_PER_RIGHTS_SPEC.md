# Node PER Rights Specification

Version: draft 1.0. Extends [PER_SPEC.md](PER_SPEC.md); does not replace it.

## 1. Rule: different rights are different instruments

Node-capital activity produces several distinct record types. They must never be
collapsed into one tradable token.

| Right / record | Economic meaning | Financial? | Transferable in MVP |
| --- | --- | --- | --- |
| Node Service Reward Right | Claim to payment for accepted node service work | Contractual payment claim | Per contract; default non-transferable |
| Equipment Lease Right | Lease/rent of equipment with payments | Contractual | Per contract only |
| Infrastructure Support Agreement | Support terms for a node project (donation, lease, procurement) | Depends on type | No (record of agreement intent) |
| Revenue Sharing Agreement | Share of distributable operating result | **Potentially regulated** | **No — gated, non-transferable** |
| Node Project Participation Record | Evidence that a supporter participated | No (record) | No |

Goodness Points and Contribution Proofs are **never** in this table: GP is social
recognition; proofs are evidence of work. Neither is a right to payment by itself.

## 2. Common fields

Every node-capital right or record carries:

| Field | Meaning |
| --- | --- |
| Issuer | DID of the issuing operator/organization |
| Holder | DID or commitment of the beneficiary |
| Counterparty | The party obligated to perform/pay |
| Legal Classification | Free-text/controlled classification per counsel (e.g. "contractual service claim", "under legal review") |
| Jurisdiction | ISO country (+ subdivision) of the governing law |
| Funding Source | Budget id / external funding reference |
| Contract Reference | Hash of the off-chain agreement |
| Calculation Formula | Reference (hash) of the payout formula document |
| Payment Conditions | Conditions list reference |
| Expiration | Time or condition after which claims expire |
| Transfer Restrictions | non-transferable / issuer-approved / restricted |
| Dispute Resolution | Forum/process reference |
| Revocation | Policy reference (who may revoke, when) |
| Settlement Status | pending → settled only via provider confirmation |

On-chain, `x/nodecapital` stores the index fields (ids, parties, amounts,
currency, states, links to economics proofs/rewards and settlements) and hashes.
Full contracts stay off-chain (`x/evidence` commitments to be wired).

## 3. Categories (PER mapping)

| Node-capital record | PER category | Profile |
| --- | --- | --- |
| Node Service Reward Right | `service` / `contractual_payment_claim` | contract |
| Equipment Lease Right | `contractual_payment_claim` | contract |
| Infrastructure Support Agreement (A/B) | `service` / `access` | core or contract per terms |
| Revenue Sharing Agreement | `revenue` | **regulated (gated)** |
| Node Project Participation Record | `contribution` | core |

Regulated-category rights require an issuer authorized for the regulated profile
in `x/identity`, valid only with the jurisdiction/legal gates in
[PER_SPEC.md](PER_SPEC.md) §3. The node-capital module additionally requires a
project `legal_review_hash` before recording any support intent of types C/D.
Neither gate is a legal opinion.

## 4. Service payments vs. investment products

A **service payment request** pays for work already accepted against a customer
order and budget. A **revenue share** pays a share of future operating results
based on support provided — economically closer to an investment. The protocol
keeps them in separate records, separate PER categories, and separate gates:

- Service reward rights: issuable from funded budgets after acceptance.
- Revenue sharing: project-level, legal-review-gated, non-transferable in MVP,
  never marketed with return promises, settled only from settled revenue.

It is prohibited to label a revenue share as a "service reward" to evade review,
and prohibited to make either freely transferable on-chain in the MVP.

## 5. Lifecycle

Rights follow the PER lifecycle (`Draft → … → Settled`, plus Revoked/Disputed/
Suspended). Revenue-backed items additionally require: order accepted → revenue
recorded → settlement confirmed before `Settled`. Double settlement is prevented
by unique settlement ids and the single accepted-result/settlement link per
revenue record.

## 6. What is implemented in the MVP

- `x/economics` service reward rights (budget-backed, settlement-gated).
- `x/nodecapital` revenue records that compute distributable amounts and link to
  settlements; support intents gated for C/D.
- PER definitions for node rights are off-chain canonical documents (contract
  profile; regulated profile only for authorized issuers).
