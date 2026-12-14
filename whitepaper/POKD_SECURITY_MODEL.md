# POKD Security Model

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md). Full analysis:
`THREAT_MODEL.md`, `docs/audit/GENESIS_TESTNET_COMPLETION_AUDIT.md`.

**Audit status: no independent security audit has been performed.** Nothing in
this document is a security guarantee.

## 1. Trust boundaries

| Boundary | Assumption | Enforcement |
| --- | --- | --- |
| Mobile → chain | devices are untrusted, offline-prone, emulable | signed canonical attestations, assignment, quorum, disputes, rate limits |
| Issuer → rights | issuers may be malicious | issuer registry, controller signatures, lifecycle guards, re-hashing |
| Adapter/provider → chain | provider may lie or be compromised | authorized provider signer, confirmation hash, reconciliation, disputes |
| Validator → consensus | <1/3 Byzantine for safety, <2/3 for liveness | CometBFT BFT, power cap, admission, oversight |
| Governance → authority | governance may be captured | multi-body structure, timelocks, oversight, emergency sunset |

## 2. Consensus

Protocol guarantee: CometBFT safety with less than one third Byzantine voting
power; liveness with less than two thirds under eventual synchrony.
Application policy: power cap 30% per operator, governance admission.
**Limitation:** tokenless consensus has no economic slashing. Collusion of one
third of a small validator set is an organizational, not cryptographic,
obstacle.

## 3. PER invariants (unit-tested)

Authorized issuance; stored id always matches the re-encoded definition;
`action_seq` replay protection; one exercise per obligation; settlement only
with provider confirmation; acyclic composition with no permission escalation;
regulated categories gated by issuer profile; PER-M transfers disabled.

Residual: canonicalization bugs, compromised issuer keys (offence recorded but
not preventable), commitment-holder exercise not yet supported.

## 4. Mobile

Threats: emulator farms, modified clients, key theft, malicious proof servers,
replay, privacy leakage. Mitigations: Ed25519 signatures, PoP registration,
independent assignment, cross-check quorum, duplicate rejection, disputes,
keystore wrapping (Android source), coarse metadata only.
Residual: sybil resistance is unsolved; PoMV is not personhood; committee seed
is validator-influenceable.

## 5. Settlement and economics

Code gates: funded budgets, accepted work, proof ownership, single-use
settlement, provider-confirmed finalization, tax-aware distributable floor,
bps bounds, legal-review gates for backer shares and support types C/D.
Residual: real provider/customer honesty, off-chain document truthfulness,
fabricated orders by colluding parties (monitoring and audits are process
controls, not protocol guarantees).

## 6. Agent economy

Enforced: principal-bound agents, scoped ops/counterparties, amount/op limits,
expiry, revocation, approval thresholds, single-use approvals, subset-only
re-delegation, audit records. Residual: prompt-injection can still induce an
*in-scope* harmful action; runtime/model security is outside this chain.

## 7. Governance

Enforced: member-only proposals/votes, quorum/threshold, timelock, emergency
scope and automatic expiry, oversight ratification, conflict disclosure fields.
Residual: capture, collusion and off-chain coercion remain possible; early
bodies are operated by a small set.

## 8. Supply chain and operations

Pinned Go modules with `go.sum`; protobuf generated via buf; no secrets in
source (grep-verified); keyring and devnet keys excluded from version control.
Missing: third-party audit, CI vulnerability scanning policy execution,
monitoring, HSM-based production keys, incident response exercised in public.

## 9. Privacy

On-chain records contain DIDs, hashes, amounts, states and coarse jurisdiction
only; no names, bank data or device fingerprints. Documents stay off-chain.
Residual: metadata linkability (DIDs and timing) and off-chain document custody
by issuers.

## 10. Disclosure

Do not open public issues with exploit details; contact maintainers privately
(see `SECURITY.md`). Emergency governance powers are time-limited and reviewed.
