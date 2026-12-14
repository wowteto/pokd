# Node Economics Specification

Version: draft 0.1 (Milestone 0). Modules: `x/economics`, `x/sponsorship`.

## 1. Principles

1. **No native speculative token.** No emissions, no staking rewards, no tradable
   chain asset.
2. **No unfunded promises.** Compensation exists only from a funded budget.
3. **Contribution is evidenced.** Work is recorded as verifiable proofs.
4. **Payment is contractual.** Reward rights are issued under service agreements and
   settled externally with confirmation.
5. **Security and payments are separate.** Service scores never become consensus power.

## 2. Internal accounting unit

The chain uses `upokd` (base units) strictly for internal accounting: fee metering,
module balances, budget pots. It is **not transferable between users**: bank send
restrictions permit only module-account movements and fee deduction. There is no
market, no redemption promise, and no monetary policy. This is an implementation
constraint of the SDK, not a currency.

## 3. Three separate records

| Record | Purpose | Transferable? | Financial? |
| --- | --- | --- | --- |
| **Goodness Points** | Social recognition, badges, participation history | No | No |
| **Contribution Proof** | Verifiable evidence of completed network work | No | No (evidence only) |
| **Service Reward Right** | Contractual/grant-backed compensation (a PER right) | Per agreement | Yes, if funded |

Goodness Points cannot be redeemed, converted, or used for governance or consensus.
They never create payment obligations.

## 4. Budgets

```text
Budget {
  budget_id
  holder            DID (authorized budget holder)
  funding_source    enum: enterprise_subscription | infrastructure_contract |
                    foundation_grant | research_grant | application_fee | sponsorship
  funding_evidence  hash + attestation (off-chain document, on-chain commitment)
  denomination      external currency metadata (no on-chain custody)
  total_amount      committed amount
  spent_amount
  expiry
  audit_contact
}
```

Rules:

- A budget must be registered with funding evidence before any reward right is issued.
- Per-budget caps are enforced on-chain; overspending is rejected.
- Budget holders are authorized issuers with limited scope.
- Funding is off-chain; the chain records commitments and authorizations, never
  custodies funds.

## 5. Service tasks

```text
ServiceTask {
  task_id
  budget_id
  description_hash
  acceptance_criteria[]
  reward_right_template (PER contract profile)
  slots
  deadline
  evaluator        DID or committee
}
```

Lifecycle: `Defined → Accepted → Completed → Evaluated → Approved → RewardIssued →
Settled → Reconciled` with `Rejected | Disputed | Cancelled` alternatives.

- **Acceptance** binds a contributor DID (or mobile verifier key) to a slot.
- **Completion** submits a Contribution Proof (PoMV records, verification logs,
  development artifacts, etc.).
- **Evaluation** applies published criteria; results are recorded with rationale.
- **Approval** issues a Service Reward Right (PER) referencing the agreement.
- **Settlement** is executed by `x/settlement` with authenticated provider
  confirmation; the chain never marks a payment settled because a contract emitted
  an event.
- **Reconciliation** matches external statements to reward rights; discrepancies are
  disputed, not silently overwritten.

## 6. Validator compensation

Validators receive no block rewards or inflation. Their compensation is an
infrastructure service contract funded by a budget (grants, enterprise subscriptions,
foundation support). Validator economics are therefore a real operating cost, not a
token subsidy. No fixed return is promised for running infrastructure.

## 7. Fees, sponsorship and anti-spam

- Base fees can be zero. Zero fees do **not** mean zero operating cost.
- `x/sponsorship` manages sponsor accounts with per-application and per-issuer
  budgets, quotas, rate limits, expiry, and revocation.
- `x/feegrant` (SDK) provides per-account allowances where appropriate, funded by
  sponsor module accounts.
- Anti-spam: quotas, per-sender rate limits, mempool priority, minimum proof-of-work
  only if researched (not assumed), and issuer-level policies.
- Sponsors cannot mint value; they only pay fees from pre-funded internal pots.
- Users never need to buy a token to transact.

## 8. Prohibited reward designs

- Referral-count-based cash or security rewards.
- Fixed-return promises for phone nodes.
- Automatic cash rewards without a funded budget.
- Rewards convertible into governance or consensus power.
- Goodness Points redeemed for money or financial rights.

## 9. Auditability

Every budget, task, evaluation, reward and settlement has an append-only audit trail:
actor DIDs, timestamps, document hashes, and decisions. Reports are public unless they
contain personal data, which stays off-chain with hashed references.

## 10. Sustainability

The network must account for real costs: hosting, bandwidth, security reviews, legal
review, and contributor time. A budget dashboard and public spending reports are
required for any public testnet. "Tokenless" is an economic constraint, not a claim
that the project is free to operate.

## 11. Open questions

1. Which external settlement providers are acceptable for the MVP simulation.
2. Evaluator incentives (paying evaluators is itself a budget).
3. Dispute resolution for reward rights.
4. How service scores remain useful without becoming de facto power.

## 12. Node Capital Economy

Budgets, contribution proofs and service reward rights defined here are the
funding and evidence layer for node infrastructure orders. The node-capital
layer (`x/nodecapital`) adds node/project registries, service orders, revenue
records (gross → costs → reserve → distributable → operator/backer shares per
contract) and authority-recorded performance scores. Revenue is booked on
acceptance and settled only via provider-confirmed settlements; backer shares
require legal review. See [NODE_CAPITAL_ECONOMY.md](NODE_CAPITAL_ECONOMY.md) and
[NODE_REVENUE_MODEL.md](NODE_REVENUE_MODEL.md).
