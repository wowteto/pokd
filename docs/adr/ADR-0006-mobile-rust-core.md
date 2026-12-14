# ADR-0006: Mobile client as Kotlin shell with a shared Rust verification core

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

Mobile verification logic (canonical encodings, hashing, Merkle proofs, light-client
checks, signature verification) must be identical on Android and later iOS, and
independently auditable. Rewriting it per platform invites consensus-critical drift.

## Decision

- **Android:** Kotlin application (UI, scheduling, Keystore integration).
- **Shared core:** Rust library exposing a stable FFI via **UniFFI**
  (`mobile/shared-rust`).
- **iOS (later):** Swift shell over the same Rust core.
- Cryptographic primitives come from established RustCrypto crates; no bespoke
  cryptography.
- The core is tested against chain-generated vectors and must reject invalid proofs
  before the app trusts data.

## Consequences

- One implementation of verification logic across platforms.
- Rust toolchain and cross-compilation (Android NDK, later iOS) are required.
- FFI boundary must be kept small and validated (no unsafe leaks, no panics across
  FFI).
- Kotlin handles platform concerns (WorkManager, foreground service, Keystore),
  never consensus-critical verification.
