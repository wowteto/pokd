# ADR-0002: Tokenless validator authority via a custom module

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

CometBFT needs a validator set with voting power. Cosmos SDK's default source of
that set is `x/staking`, which requires a bonded token. POKD must not have a
speculative native token, staking, or token-based rewards. Cosmos Enterprise's PoA
module solves this, but it is released under a Source Available Evaluation License
and production use requires a commercial license.

## Decision

Implement an open-source **`x/authority`** module that:

- stores validator records (operator DID, consensus key, explicit power, status);
- emits `abci.ValidatorUpdate` from EndBlocker;
- applies governance-approved admissions, removals, power changes and key rotations;
- records equivocation evidence and jailing;
- enforces a per-operator power cap.

Remove `x/staking`, `x/mint` and `x/distribution` from the application.

## Consequences

- The chain is tokenless at the consensus layer.
- There is **no economic slashing**; security depends on permissioned admission,
  organizational accountability, power caps, transparency and BFT thresholds.
- Validator set changes require governance (slower, but auditable).
- Early validator sets are small and permissioned; this limitation is documented.

## Alternatives rejected

- **Enterprise PoA:** commercial license; POKD is open infrastructure.
- **Staking with a non-transferable token:** still creates validator power from
  capital and rewards; violates the tokenless premise.
- **Fixed genesis validator set forever:** no path to add independent operators.
