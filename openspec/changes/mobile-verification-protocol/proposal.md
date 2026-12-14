# Proposal: mobile-verification-protocol

## Why

Milestone 3/4 need the chain-side protocol for mobile verification: a verifier
registry, task assignment, signed attestations, cross-checking, PoMV records and
disputes. The Android client is environment-blocked, but the protocol layer is fully
implementable and testable now.

## What changes

- New `x/verification` module:
  - verifier registration with Ed25519 proof of possession;
  - authority-gated status changes, task creation and dispute resolution;
  - deterministic committee selection from the active pool (documented bias);
  - canonical attestation bytes and Ed25519 verification;
  - assignment, duplicate, height and deadline enforcement;
  - quorum tally → PoMV records; conflicting quorum → automatic dispute;
  - gRPC query service and AutoCLI.
- App wiring, localnet parameters, unit tests.

## Milestone

Milestone 3/4 chain side. Out of scope: Android client, device attestation,
reward issuance (node economics change), VRF randomness.

## Impact

- New: `chain/x/verification`, proto package.
- `chain/app`, `scripts/localnet.ps1`.
- No change to consensus or validator power.
