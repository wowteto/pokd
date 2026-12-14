# Mobile Verification Network & PoMV Specification

Version: draft 0.1 (Milestone 0). Module: `x/verification`. Client:
`mobile/android` (Kotlin + Rust core).

## 1. Purpose and non-claims

Mobile devices perform **real, independent verification** of chain data and sign the
results. This creates a distributed audit layer and gives ordinary users a
meaningful role without requiring them to run a validator.

Non-claims, stated up front:

- Mobile verification **does not replace CometBFT consensus**.
- A device signature proves **who signed**, not that the computation was correct.
- Device attestation does **not** prove a unique human.
- Uptime alone is **not** useful work.
- MoV rewards are not promised and no cash reward is automatic.

## 2. Roles as capabilities

A device may hold several capabilities depending on hardware, availability and
protocol eligibility. This is not a hierarchy.

| Capability | Requirements | Work |
| --- | --- | --- |
| Participation node | Any supported device | Header sync, basic checks, health reports |
| Mobile verification node | Secure key + proof engine | Independent proof verification, signed results |
| Mobile verification committee member | Selected per epoch + eligibility policy | Assigned tasks, cross-checks, dispute evidence |
| Institutional validator | Server-class infrastructure | CometBFT consensus (separate role, see CONSENSUS_SPEC) |

Eligibility policies are defined by issuers or the protocol (e.g. attestation class,
reputation, DID binding, rate limits). They never grant consensus power.

## 3. Trust model

| Assumption | Reality | Consequence |
| --- | --- | --- |
| Device may be offline | Normal | Tasks have generous deadlines; no liveness assumption |
| Device may be rooted/emulated | Possible | Attestation is one signal among many; results are cross-checked |
| Key may be compromised | Possible | Rotation, revocation, fraud detection, dispute |
| Client may be modified | Possible | Independent recheck by other verifiers; reproducible builds |
| Network may lie | Possible | Proofs are verified locally against trusted headers |
| Device clock may be wrong | Common | Chain height is the only trusted time reference for tasks |

## 4. Task types

| # | Task | Input | Expected proof | Verification |
| --- | --- | --- | --- | --- |
| 1 | Block header verification | Header chain | Validator signatures + commit | Light-client rules, trusting period |
| 2 | Transaction inclusion | Tx hash + height | IAVL/ABCI proof against app hash | Merkle path, key/value match |
| 3 | Merkle proof verification | Root + leaf + path | Proof | Path length bound, ordering, root match |
| 4 | State commitment verification | Header + key + value | Store proof | App hash binding, proof validity |
| 5 | Credential verification | VC + status ref | Signature + status | Issuer key, status list, expiry |
| 6 | PER state verification | rights_id + expected state | Registry proof | State matches proof, issuer auth |
| 7 | Data availability sampling | Block data references | Sample shares | Research only, not in MVP |
| 8 | Cross-validator comparison | Results from N validators | Comparison | Disagreement → dispute evidence |

Every task definition contains: `task_id`, type, assignment method, input commitment
(hash of canonical input bytes), expected proof, verification procedure reference,
deadline (height-based), signature requirements, duplicate-detection key, result
status enum, and audit metadata.

## 5. Task lifecycle

```text
Assigned → Fetched → Verified → Signed → Submitted → CrossChecked → Accepted | Disputed
```

- **Assignment:** per epoch (e.g. 100 blocks), deterministic from a randomness seed
  (§6) over eligible verifiers, with per-device caps.
- **Fetch:** the client pulls task inputs and proofs from any node; it verifies
  locally and does not trust the serving node.
- **Sign:** Ed25519 over a domain-separated attestation (§7) using a key held in
  Android Keystore / Secure Enclave where available.
- **Submit:** batched to reduce bandwidth; idempotent by `(task_id, verifier_key)`.
- **Cross-check:** each task is assigned to `k` independent verifiers (initial
  proposal `k = 3`); agreement creates a quorum record.
- **Accept / Dispute:** disagreement opens a dispute window with evidence; a human or
  committee review resolves it. Appeals are possible.

Duplicates are rejected by the on-chain `(task_id, verifier_key)` key.

## 6. Randomness and committee selection

- **MVP:** epoch seed = `SHA-256(block_hash(epoch_start) || epoch_number)`. This is
  validator-influenceable and is documented as such; it is acceptable only for
  non-adversarial assignment and is mitigated by audit sampling.
- **Research:** commit-reveal from verifiers, threshold VRF, or an external threshold
  beacon (e.g. drand). Requirements: unbiasable, verifiable, unavailable-tolerant,
  and cheap to verify on mobile.
- Committee selection: weighted by eligibility class (not device count), capped per
  operator, with rotation each epoch. Selection is verifiable from the seed and the
  eligible set.

No cryptographic guarantee is claimed for the MVP seed.

## 7. Attestation format

```text
MobileAttestation {
  version        "mov/1"
  chain_id
  task_id        32 bytes
  inputs_hash    32 bytes   // canonical task input commitment
  result_hash    32 bytes   // canonical result
  result_enum    valid | invalid | malformed | unavailable
  verifier_key   Ed25519 public key
  key_epoch      uint32     // rotation epoch
  height         uint64     // chain height at execution
  nonce          uint64
  device_claims  optional   // privacy-preserving class, never raw fingerprint
  signature      Ed25519(domain || fields)
}
```

Domain separation: `"pokd/mov/attestation/v1"`. Device claims are coarse
attestation classes with a zero-knowledge or aggregate option in later versions.
Raw hardware identifiers are never submitted.

The exact byte layout (length-prefixed fields, big-endian integers) is specified in
[mobile/protocol/attestation-format.md](mobile/protocol/attestation-format.md) with
language-neutral test vectors. The chain-side implementation (`x/verification`)
verifies Ed25519 signatures, assignment, height, deadline and duplicates, tallies
quorums into PoMV records, and opens disputes on conflicting results. The Android
client is not implemented yet (see ROADMAP).

## 8. PoMV — Proof of Mobile Verification

**Definition.** A PoMV record is an on-chain record asserting that a specific
attestation over a chain-committed task was independently rechecked by at least
`q` distinct verifiers (or survived a challenge window with no successful dispute).

PoMV proves:

- a key was assigned a task;
- the task inputs were committed by the chain;
- a signed result was submitted;
- the result was independently corroborated.

PoMV does **not** prove:

- a unique human operates the device;
- the device is honest;
- the computation was performed on-device (as opposed to emulator/cloud);
- uptime or availability.

Aggregation: per epoch, attestations are grouped by task; a task result is accepted
when `q` matching results exist among independent assignments. Records are stored as
Merkle-committed epoch summaries and individual attestations remain available for
audit.

## 9. Rewards and economics

- PoMV records may count as **Contribution Proofs** for service tasks (see
  NODE_ECONOMICS.md).
- No automatic cash reward, no fixed return, no referral multiplier.
- Service scores can affect task eligibility and reporting, not consensus power.
- A funded budget must exist before any reward right is issued.

## 10. Sybil resistance (layered)

1. DID binding (pseudonymous, privacy-preserving).
2. Device attestation classes where available (Play Integrity) — a signal, not identity.
3. Challenge-response and randomized audits.
4. Task duplication across independent devices and operators.
5. Behavioral anomaly detection (task timing, result distribution, device clustering).
6. Rate limits and per-operator caps.
7. Reputation and eligibility policies per issuer.
8. Appeals and human review.

Explicit assumptions: one device ≠ one human; one DID ≠ one human; attestation can be
spoofed by emulators. False positives are possible and must be appealable.

## 11. Android implementation (first target)

- Kotlin app + Rust core via UniFFI.
- **Keys:** Android Keystore, StrongBox when available; Ed25519 software keys fallback
  wrapped by Keystore; biometric/device-credential gate for high-value actions.
- **Scheduling:** WorkManager with battery/network constraints; optional foreground
  service for explicit verification sessions. No permanent background execution.
- **Sync:** lightweight header sync with checkpoints; proof fetches on demand; gzip/
  protobuf; per-day data budget.
- **Offline:** tasks cached with deadlines; results queued and submitted on reconnect;
  idempotent submission.
- **Battery:** proof checks are small; sampling tasks are opt-in and capped.
- **Recovery:** key export/rotation, reinstall flow, attestation history preserved.
- **UI:** verification history, node status, data usage, battery impact, disconnect.

## 12. iOS readiness

Protocol logic stays platform-independent (Rust core). iOS allows limited background
execution (BGTaskScheduler, short windows); the protocol must tolerate arbitrary
suspension. Keys use Secure Enclave / Keychain. iOS support is designed for, not
promised in the MVP.

## 13. Data availability sampling (research)

DAS on mobile is constrained by bandwidth, battery and storage. Research questions:
sample size vs. security, erasure coding overhead, mobile peer discovery. Not in the
MVP; any implementation needs its own spec and adversarial analysis.

## 14. Privacy

- Attestations reveal verifier keys; aggregation per epoch and delayed publication
  reduce linkability.
- No raw device identifiers, location, contacts, or content.
- Task inputs are public chain data; if private data is ever verified, use
  commitments and selective disclosure.
- Retain the minimum audit data; document retention in DATA_MODEL.md.

## 15. Metrics and limits

Track: tasks assigned/completed, agreement rate, dispute rate, median battery/data
cost, submission latency, sybil clusters detected, appeal outcomes. Limits are chain
parameters and must be tuned from measurements, not guesses.

## 16. Open questions

1. Randomness source for production selection.
2. `k` and `q` values under different adversary budgets (simulation required).
3. Whether attestations should be encrypted to a committee key.
4. Mobile key recovery without weakening sybil resistance.
5. Whether any committee result may ever affect application-level state (with a
   formal safety argument).
