# ADR-0005: Tokenless fee model with non-transferable accounting unit and sponsorship

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

Cosmos SDK applications have a base denom and a fee mechanism. POKD must not
introduce a transferable speculative asset, yet fees and anti-spam need accounting.
Zero fees do not imply zero operating cost.

## Decision

- Keep a single internal denom `upokd` for accounting only.
- Install a **bank send restriction** that blocks user-to-user transfers; only
  module accounts and fee deduction are allowed.
- Remove staking/mint/distribution; validators earn no block rewards.
- Support sponsored execution through `x/feegrant` plus a custom `x/sponsorship`
  module with per-application/issuer budgets, quotas, rate limits, expiry and
  revocation.
- Base fees may be zero; anti-spam relies on quotas, rate limits and mempool
  priority.
- External compensation is handled by budgets and PER service reward rights, not by
  the denom.

## Consequences

- Users do not need to buy anything to transact.
- The denom cannot become a market asset through ordinary transfers.
- Sponsors fund fees from external resources.
- The send restriction and fee paths are security-critical and must be tested
  thoroughly (module account transfers must still work for settlement/escrow logic).
- "Zero fee" UX must still account for infra costs in the budget model.

## Alternatives rejected

- **No denom at all:** fights the SDK; more custom code and risk.
- **Transferable fee token:** becomes speculative by nature.
- **Pure zero-fee with no anti-spam:** vulnerable to mempool flooding.
