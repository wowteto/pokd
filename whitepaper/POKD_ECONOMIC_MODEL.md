# POKD Economic Model

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md). Status labels:
**I** implemented, **D** in development, **P** planned, **X** experimental.

## 1. No native speculative asset

POKD has no transferable native token, no inflation, no staking rewards and no
token-based governance. The internal unit `upokd` exists for fee and module
accounting; a bank send restriction rejects user-to-user transfers (**I**).
Fees may be zero; sponsorship and quotas provide anti-spam (**I** for feegrant
allowances, epoch quotas and revocation).

Zero fees do not mean zero operating cost: hosting, bandwidth, security, legal
review and contributor time are real and must be funded externally.

## 2. Separation of records

| Record | Nature | Crypto/economic role |
| --- | --- | --- |
| Goodness Points | Social recognition | non-transferable, non-redeemable (**I**) |
| Contribution Proof | Evidence of work | not an asset (**I**; economics proofs lack a proof signature — **D**) |
| Genesis badge | Credential | requires a proof (**I**) |
| PER-S Service Reward Right | Funded contractual claim | settlement-gated (**I**) |
| PER-P Project Right | Project agreement | disclosure + legal gates (**I**) |
| PER-M Market Right | Regulated instrument | transfers disabled (**I** gate) |

No code path converts one record into another automatically.

## 3. Budgets and service tasks

Budgets record a holder DID, funding source enum, funding evidence hash,
currency and amounts (**I**). Service tasks move Defined → Accepted →
Completed (requires a contribution proof owned by the contributor) → Approved/
Rejected → Reward issued (**I**). Rewards require a funded budget with remaining
balance. Backer shares require a legally reviewed project (**I**).

## 4. Revenue waterfall (node capital)

```text
Gross revenue
− operating cost
− taxes & obligations
− reserves
= distributable profit (floor 0)
→ operator share = distributable × operator_bps
→ backer share   = distributable × backer_bps  (legal review required)
→ remainder retained
```

`operator_bps + backer_bps ≤ 10000` is enforced. Losses produce zero shares, not
negative payouts. Revenue is *booked* on acceptance but *settled* only after a
provider-confirmed settlement (**I**, unit-tested).

## 5. External settlement

The chain never custodies funds. Settlement confirmation comes from an
authorized provider signer with a reference and a 32-byte confirmation hash.
Provider-agnostic rails exist in the adapter library: EVM receipt verification
via public RPC, generic HMAC webhooks, and provider attestation (**I** for the
library and gateway handlers; production provider integration **P**).

## 6. Anti-Ponzi rules (binding)

No guaranteed APR or fixed returns; no referral-based cash income; no payouts
funded by later participants; no unfunded claims; no fabricated or circular
revenue; no GP conversion to financial assets; no pre-distribution of unsettled
profit. Enforcement is layered (code gates, append-only records, authority
metrics, governance, audits).

## 6.1 Cold-start funding

Early work is funded by external budgets (grants, service contracts,
subscriptions). The chain records commitments and authorizations; it does not
generate money. Validators are paid only from funded infrastructure contracts,
never block rewards (**no block rewards exist in code**).

## 7. What is deliberately absent

Emissions, staking, yield-bearing deposit products, node-seat sales, a
transferable fee token, and any automatic cash reward for participation.

## 8. Honest limits

Funding evidence is a hash commitment, not proof of funds. No real customer or
production payment provider exists in this repository's history. Economic
security of validators is organizational, not slashing-based. Legal and tax
treatment of every right category requires jurisdiction-specific review.
