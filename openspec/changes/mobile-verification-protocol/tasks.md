# Tasks: mobile-verification-protocol

## 1. Protocol types

- [x] 1.1 Proto: verifier, task, attestation, PoMV, dispute, genesis, Msg, Query
- [x] 1.2 Canonical attestation/registration byte encoding
- [x] 1.3 Task/dispute id derivation and domain separation
- [x] 1.4 Genesis validation

## 2. Keeper

- [x] 2.1 Stores, indexes and generic helpers
- [x] 2.2 Init/export genesis
- [x] 2.3 Register verifier with Ed25519 PoP
- [x] 2.4 Authority-gated status, task creation, dispute resolution
- [x] 2.5 Deterministic selection from active pool (documented bias)
- [x] 2.6 Attestation verification: assignment, active key, height, deadline, signature, duplicate
- [x] 2.7 Quorum tally → PoMV; conflict → automatic dispute
- [x] 2.8 Query server + AutoCLI

## 3. App

- [x] 3.1 Wire keeper, store, module, genesis order
- [x] 3.2 Localnet verification params
- [x] 3.3 `localnet.ps1 -Action test` passes with the module

## 4. Tests

- [x] 4.1 Registration PoP (valid/invalid/duplicate)
- [x] 4.2 Authority gating and selection
- [x] 4.3 Quorum creates PoMV
- [x] 4.4 Unassigned, bad signature, duplicate
- [x] 4.5 Conflict dispute
- [x] 4.6 Deadline expiry
- [x] 4.7 Dispute open/resolve
- [x] 4.8 Genesis round trip

## 5. Documentation

- [x] 5.1 MOBILE_VERIFICATION_SPEC implementation status
- [x] 5.2 chain/README verification commands
- [x] 5.3 CHANGELOG/ROADMAP
- [x] 5.4 Cross-language test-vector JSON for the Rust core
      (`mobile/protocol/testdata/verification_vectors.json`)
- [ ] 5.5 Android client (environment-blocked)
