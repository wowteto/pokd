# POKD Consensus Specification (Tokenless BFT)

Version: draft 0.1 (Milestone 0). Consensus engine: CometBFT v0.40.x. Authority:
`x/authority` on Cosmos SDK v0.55.x.

## 1. Scope and non-claims

This document specifies how POKD reaches BFT finality **without a staking token**.
It does not claim that POKD is economically secured, permissionless, or fully
decentralized. Those are properties POKD must earn and measure, not properties
asserted by architecture diagrams.

## 2. Roles

| Role | Runs CometBFT? | Voting power | Responsibility |
| --- | --- | --- | --- |
| Consensus validator | Yes | Assigned in `x/authority` | Propose/vote blocks, maintain P2P, secure keys |
| Institutional validator | Yes | Assigned | Independent organization operating infrastructure |
| Mobile verification node | No | None | Verify headers/proofs, sign attestations |
| Mobile verification committee | No | None | Assigned mobile verification tasks and cross-checks |
| Participation node | No | None | Header sync, basic checks, network health reporting |
| Observer / RPC node | No | None | Serve queries and proofs |

Mobile roles never receive CometBFT voting power. See ADR-0003.

## 3. Validator authority model

Staking, bonding, delegation and block rewards are **removed**. `x/authority`
maintains the validator set:

```text
ValidatorRecord {
  operator_id        // DID / organization identifier
  consensus_pubkey   // Ed25519 (CometBFT), rotatable
  power              // explicit integer, capped
  status             // Active | Inactive | Jailed | Removed
  admission_ref      // governance resolution id
  metadata_hash      // off-chain operator metadata commitment
  activated_height
}
```

Rules:

- **Power assignment:** governance resolution sets or changes power. One operator
  may hold at most `power_cap` (initial proposal: 10% of total power) so no single
  operator can halt liveness alone and collusion is required for safety attacks.
- **No automatic power:** no stake, referrals, phone counts, Goodness Points, or
  account counts map to voting power.
- **Equal-power default:** new validators start with a default power unit unless a
  resolution justifies otherwise.
- **Genesis:** the genesis validator set is fixed in genesis JSON and must equal the
  set recorded in `x/authority` genesis state.
- **Determinism:** `x/authority` EndBlocker emits `abci.ValidatorUpdate` only when
  the active set changes; updates are sorted deterministically.

### 3.1 Runtime updates (implemented)

`x/authority` exposes four signed messages: `AddValidator`, `RemoveValidator`,
`UpdateValidatorPower`, `RotateConsensusKey`. Each requires
`msg.authority == Params.authority`.

- **Bootstrap authority:** on the devnet, `Params.authority` is a single account
  key. This is a documented bootstrap compromise and MUST be replaced by a
  multi-stakeholder governance account before any public network.
- **Reconciliation:** the module stores the desired set, a consensus-key index, and
  the last applied powers. EndBlock emits only the difference; removals emit power-0
  updates.
- **Power cap consequences:** with a 30% cap, a 4-validator equal set cannot remove
  a validator (3 × 33.3%) or raise one (40%). This is intentional: the cap keeps any
  single operator below the one-third safety threshold. Sets of 5+ validators have
  room to change.
- **Evidence:** `localnet.ps1 -Nodes 5 -Action authority-test` removes a validator
  from a live network (5 → 4) and re-admits it (4 → 5), verified through CometBFT
  RPC. Keeper unit tests cover rotation, cap rejection and applied-set diffs.
- **Not yet implemented:** equivocation evidence routing from CometBFT into
  `x/authority`, and multi-sig governance authority.

## 4. Admission

A validator operator must provide, and governance must verify:

1. A legal entity or recognized organization with a public DID.
2. Published operation metadata (jurisdiction, contact, infrastructure description).
3. Key custody statement (HSM or equivalent for consensus keys).
4. Uptime and incident-response commitments.
5. Conflict-of-interest disclosure.
6. Acceptance of the validator code of conduct and upgrade process.

Admission is a **permissioned** decision in early POKD. This is a deliberate,
documented limitation: without stake, sybil resistance at the validator layer comes
from organizational identity and governance approval, not from capital.

## 5. Removal and jailing

- **Governance removal:** a resolution may remove or deactivate a validator.
- **Automatic jailing:** unavailable for a sustained period (downtime evidence) or
  equivocation evidence recorded on-chain.
- **Jailed validators** keep their record but have power 0 until unjailed by
  governance. No slashing of assets exists because no bonded assets exist; the
  consequence is loss of authority and public incident reporting.
- **Emergency removal:** the governance emergency procedure (§10) may suspend a
  validator immediately, with a mandatory post-hoc review and sunset.

## 6. Byzantine fault assumptions

CometBFT provides:

- **Safety** (no two conflicting finalized blocks) if Byzantine voting power `f`
  satisfies `f < 1/3` of total voting power.
- **Liveness** (new blocks eventually finalize) if `f < 2/3` and the network is
  eventually synchronous.

POKD inherits these thresholds. With a small validator set (e.g. 4–7 operators),
`1/3` is one or two operators: collusion is cheap in the organizational sense.
This is why power caps, independent operators, and transparency matter.

Explicit assumptions:

- Consensus keys are not compromised.
- Operators are not all controlled by one entity (checked at admission but not
  cryptographically enforceable).
- Clocks are loosely synchronized; mobile clients treat time as untrusted input.
- The governance process cannot be captured by one stakeholder in the short term.

## 7. Equivocation evidence

- CometBFT detects duplicate votes and produces `DuplicateVoteEvidence`.
- `x/authority` records evidence hashes on-chain and jails the validator.
- Evidence is publicly reported; operators may contest with a governance appeal.
- Light clients can verify equivocation independently from signed headers/votes.

## 8. Key rotation

- Consensus key rotation is supported through a governance-approved message that
  updates `consensus_pubkey` with an overlap period.
- Account keys of operators are separate from consensus keys.
- Mobile verifier keys rotate on reinstall/compromise; old attestations remain
  verifiable against historical keys (see MOBILE_VERIFICATION_SPEC.md).
- Rotation events are logged and auditable.

## 9. Finality and light clients

- CometBFT finality is single-slot: a block is final after `+2/3` precommits.
- Mobile participation nodes verify headers and validator-set transitions using the
  CometBFT light-client algorithm (trusting period, skip verification bounded).
- Transaction inclusion is verified with IAVL/ABCI proofs against the header's app
  hash. Proof paths are tiered by query type.
- **Weak subjectivity:** light clients must not trust an unboundedly old header.
  Trusting period is a chain parameter (initial proposal: 21 days) and is
  documented to users; mobile apps surface "last verified height/time".

## 10. Governance-triggered changes

- Validator set changes: multi-body approval + timelock (see GOVERNANCE_SPEC.md).
- Emergency powers: bounded scope (suspend validator, pause module), time-limited,
  logged, and subject to mandatory review.
- Software upgrades: coordinated upgrade height or halt-and-upgrade, executed via
  Cosmovisor; the authority module does not change state layout without migration.

## 11. Recovery procedures

| Scenario | Procedure |
| --- | --- |
| Validator key compromise | Governance freezes operator, rotates key, publishes incident |
| Network halt | Operators coordinate upgrade/restart; devnet scripts documented in M1 |
| State corruption | Restore from snapshot or state sync from trusted peers |
| Governance capture | Multi-body veto, emergency suspension by independent oversight body, public review |
| Chain split | Light clients refuse conflicting headers; operators follow the finalized chain with the highest signed support; social coordination documented |

## 12. Milestone 1 minimal configuration

For the first devnet:

- 4 validators, equal power 1, all operated locally (development only).
- `x/authority` with a fixed genesis set; no runtime updates yet.
- Staking, distribution, mint modules absent.
- Fees zero; no sponsorship module yet.
- Acceptance: blocks are produced and finalized; restarting one validator does not
  halt the chain; killing two does (expected with 4 validators at 2/3 liveness).

## 13. Open questions

1. Final power cap and minimum validator count for public testnet.
2. Whether jail/unbond semantics should include a cooldown.
3. Whether to adopt CometBFT's post-quantum key types (SDK v0.55 supports them)
   for long-term validator keys.
4. Formal verification of `x/authority` invariants (power sum, unique pubkeys).
