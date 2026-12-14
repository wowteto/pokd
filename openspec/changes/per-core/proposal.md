# Proposal: per-core

## Why

Milestone 2 requires a PER implementation that an independent client can verify
without trusting the issuer's web application: canonical definitions, content
addressing, an on-chain registry with lifecycle enforcement, and composition safety.

## What changes

- New chain-independent Go library `per/`:
  - `types`: rights definition, categories, profiles, validation;
  - `canonical`: deterministic CBOR (RFC 8949 §4.2.1);
  - `hash`: domain-separated content ids;
  - `lifecycle`: the PER state machine;
  - `composition`: DAG validation, cycle/depth caps, permission intersection,
    duplicate/conflict/exclusion checks, aggregate ids.
- New `x/identity` keeper: issuer registry, DID controllers, party controllers,
  genesis-only in this change.
- New `x/rights` module: issue/activate/exercise/approve/revoke/compose messages,
  gRPC query, genesis, keeper tests.
- Wire both modules into the app and localnet genesis.

## Milestone

Milestone 2. Out of scope: issuer registration transactions, mobile clients,
settlement execution, regulated activation, zero-knowledge disclosure.

## Impact

- New: `per/`, `chain/x/identity`, `chain/x/rights`, proto packages.
- `chain/app`, `chain/go.mod`, `scripts/localnet.ps1`.
