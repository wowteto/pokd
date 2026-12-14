# Proposal: complete-protocol-modules

## Why

The remaining protocol modules from the master specification — sponsorship, node
economics, agent authorization, external settlement and pluralistic governance —
were specified but not implemented. This change implements all five with unit tests
and live-network evidence where practical.

## What changes

- `x/feegrant` wired into the app and ante handler.
- `x/sponsorship`: sponsor registration, real feegrant allowances, budget/epoch
  quota accounting, revocation.
- `x/settlement`: provider registry, settlement requests, provider-signed
  confirmation/failure, disputes, reconciliation. No custody.
- `x/economics`: funded budgets, Goodness Points (recognition only), contribution
  proofs, service tasks, service reward rights settled only via confirmed
  settlements.
- `x/agent`: agents, scoped delegations, limits, approval thresholds, principal
  decisions, non-transitive-by-default re-delegation, audit records.
- `x/governance`: bodies, members with conflict disclosures, proposals, votes,
  quorum/threshold tally, timelocks, execution into `x/authority`, emergency
  powers with sunset and oversight ratification, EndBlock tally/expiry.

## Milestone

Milestones 5 (economics/agents) and governance groundwork for Milestone 6.
Out of scope: Android client, public testnet operations, IBC, EVM, mainnet.

## Impact

- New modules under `chain/x/`, app wiring, localnet genesis parameters.
- No token introduced; no custody; no consensus power from non-validator modules.
