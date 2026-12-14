# Design: mobile-verification-protocol

## Records

- `VerifierRecord`: DID, Ed25519 key, owner account, status.
- `TaskRecord`: type, epoch, input hash, assigned keys, quorum q, deadline, status,
  tally and accepted result.
- `AttestationRecord`: task, verifier key, result enum + result hash, height, nonce,
  signature.
- `PomvRecord`: corroborated work record (task, verifier, epoch).
- `DisputeRecord`: task, opener, reason hash, evidence hash, status.

## Canonical attestation bytes

`"pokd/mov/attestation/v1"` followed by length-prefixed (uint32 BE) fields:
chain id, task id, input hash, verifier pubkey, result string, result hash, then
8-byte BE height and nonce. Registration uses
`"pokd/mov/register/v1" || did || pubkey || owner`.

The format is frozen by Go tests; a JSON test-vector file lets the future Rust core
prove byte equality.

## Task selection

`seed = SHA-256(last_block_hash || epoch || task_id)`, and each pool member is ranked
by `SHA-256(seed || pubkey)`. The seed is validator-influenceable; this is documented
and acceptable only because committees are advisory. A VRF/beacon is future work.

## Tally

After each attestation, count `(result, result_hash)`:
- any count ≥ q → task verified, accepted result recorded, PoMV for matching verifiers;
- total ≥ q without quorum → task disputed, automatic dispute record;
- otherwise open.

## Actor rules

- Register: anyone, with a valid PoP signature binding DID, key and owner account.
- Status/task/resolve: authority address only.
- Submit: any relayer; the Ed25519 signature is the authority, and the verifier must
  be assigned, active, within its height and the task deadline.
- Dispute: anyone.

## Security

- Key substitution: PoP over DID+key+owner (threat M1/M3).
- Forged results: Ed25519 verification and independent cross-check (M2).
- Replay/duplication: attestation key `(task, verifier)` and canonical chain id (M7).
- Assignment bias: documented; committees are advisory only (M9).
- Residual: sybil resistance is not solved; PoMV is a work record, not personhood.
  Task inputs are hashes; verifiers must fetch and check proofs locally.
