# POKD Android Mobile Verifier

Kotlin Android client for the mobile verification protocol. Requires JDK 17,
Android SDK 34, and Android API 33+ (Ed25519).

## What it does

- Creates/loads a device Ed25519 identity; private-key bytes are AES-GCM
  wrapped with an AndroidKeyStore key and never leave app storage unencrypted
  (`VerifierIdentity.kt`).
- Produces byte-exact canonical registration/attestation messages
  (`CanonicalBytes.kt`) matching `chain/x/verification/types` and
  `mobile/protocol/testdata/verification_vectors.json`.
- Checks node status over CometBFT RPC (`VerifierClient.kt`).
- Signs a sample attestation in-app for operator-supplied task ids.

## Build (when toolchain is available)

```powershell
cd mobile\android
gradlew.bat assembleDebug
```

## Status (honest)

The sources are complete, but **not compiled in the current environment**
(no JDK/Android SDK here). The identical signing flow is exercised on the
chain side by `chain/x/verification` keeper tests (registration PoP, task
creation, signed attestation, quorum/PoMV). Wiring the signed attestation
into a Cosmos SDK transaction submission from Android is the remaining
integration step; until then the app demonstrates identity + signing +
status, not end-to-end submission. Do not claim Gate B device evidence from
this code alone.
