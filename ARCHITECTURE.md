# POKD Architecture

Status: Milestone 0 draft. This document describes the intended architecture; only the
specification layer exists today.

## 1. Design principles

1. **No speculative native token.** The chain has no transferable native asset, no
   inflation, no staking rewards. An internal accounting unit (`upokd`, 10^6 base units
   per display unit) may exist for fees and module accounting but is not a tradable
   asset (see §7).
2. **Mobile participates in verification, not consensus.** Phones verify and attest;
   CometBFT validators finalize. Any change to this requires a formal spec, proofs and
   independent review (see MOBILE_VERIFICATION_SPEC.md §6).
3. **PER is the economic core.** Rights are represented by canonical, hashable
   definitions plus on-chain lifecycle state, independent of the chain implementation.
4. **Legal boundaries are architecture.** Rights categories carry metadata and
   authorization gates; the protocol never claims that a technical type determines a
   legal classification.
5. **Honest trust model.** Early POKD is a permissioned validator network with
   governance-controlled authority. It is not economically secured and not
   permissionless. We document that instead of hiding it.
6. **Data minimization.** Commitments and references go on-chain; personal data and
   legal documents stay off-chain, encrypted, with selective disclosure.

## 2. Technology baseline

Verified against official release pages on 2026-12-12:

| Component | Version | Why |
| --- | --- | --- |
| Cosmos SDK | **v0.55.2** | Current stable line; key rotation support; security fixes |
| CometBFT | **v0.40.1** | Matching consensus engine for SDK v0.55.x |
| Go | **1.26.x** | Required by Cosmos SDK v0.55.x |
| OpenSpec CLI | **2.x** | Specification workflow |

Not in the v1 architecture: EVM, CosmWasm, IBC, zk proofs, bridging, mobile consensus.
Each can be reconsidered later through an OpenSpec change and ADR.

**Cosmos Enterprise modules (including PoA) are licensed under a Source Available
Evaluation License and require a commercial license for production.** POKD therefore
implements its own open `x/authority` module instead of depending on enterprise PoA.

## 3. System decomposition

```text
                         ┌─────────────────────────────┐
                         │  Mobile clients (Android)   │
                         │  Kotlin UI + Rust core      │
                         └──────────────┬──────────────┘
                                        │ HTTPS/gRPC, task pull, signed attestations
┌───────────────────────────────────────▼───────────────────────────────────────────────┐
│                              POKD L1 (Go, Cosmos SDK)                                 │
│                                                                                       │
│  CometBFT consensus  ──  ABCI  ──  application modules:                                │
│   · validators from x/authority     · x/authority   validator set, evidence            │
│   · mempool/rate limits            · x/identity    DIDs, issuers, agent principals     │
│                                   · x/rights      PER registry, lifecycle, composition│
│                                   · x/evidence    document/evidence commitments       │
│                                   · x/verification mobile tasks, attestations, PoMV   │
│                                   · x/sponsorship  fee budgets, quotas, sponsors       │
│                                   · x/economics    budgets, service tasks, rewards     │
│                                   · x/settlement   external settlement requests       │
│                                   · x/governance   multi-stakeholder proposals         │
└───────────────┬───────────────────────────────────────────────┬───────────────────────┘
                │ gRPC/REST/CometBFT RPC                        │ events
┌───────────────▼──────────────┐                  ┌─────────────▼───────────────────────┐
│ Services                     │                  │ External settlement providers      │
│  · API                       │                  │  (authenticated callbacks,          │
│  · indexer                   │                  │   reconciliation, disputes)         │
│  · verification coordinator  │◄────────────────►│                                     │
│  · settlement adapters       │                  └─────────────────────────────────────┘
└──────────────────────────────┘
```

### 3.1 Chain modules (Go)

| Module | Responsibility | Key state |
| --- | --- | --- |
| `x/authority` | Validator admission/removal, voting power assignment, equivocation evidence, key rotation records. Emits `abci.ValidatorUpdate`. Replaces staking. | Validator records, power snapshot, evidence |
| `x/identity` | DID documents (hashed), issuer authorization, agent principals and delegation roots | DID commitments, issuer registry |
| `x/rights` | PER rights registry: issuance, lifecycle, composition graph, revocation, categories, profiles | Rights records, state, graph edges |
| `x/evidence` | Content-addressed evidence/document commitments, status lists | Evidence hashes, references |
| `x/verification` | Mobile task definitions, assignments (epoch-based), attestations, cross-checks, PoMV records, disputes | Tasks, attestations, results, disputes |
| `x/sponsorship` | Fee sponsors, per-app/issuer budgets, quotas, rate limits, revocation | Sponsor accounts, allowances, usage |
| `x/economics` | Budget registration, service task definitions, contribution proofs, service reward rights | Budgets, tasks, proofs |
| `x/settlement` | Settlement requests, provider authorization, status, confirmation evidence, reconciliation | Requests, statuses, adapters |
| `x/governance` | Multi-stakeholder proposals, eligibility, disclosure, timelocks, emergency powers | Bodies, proposals, votes |

Modules communicate through explicit keeper interfaces only. No module reaches into
another module's store.

### 3.2 Off-chain components

| Component | Language | Responsibility |
| --- | --- | --- |
| `per/` protocol library | Go + Rust + TS (reference) | Canonical serialization, schema validation, hashing, lifecycle rules, composition checks |
| `mobile/android` | Kotlin + Rust (UniFFI) | Header sync, proof verification, key management, task execution, attestation signing |
| `services/api` | Go | Public read APIs, submission endpoints, pagination |
| `services/indexer` | Go | Event indexing into a queryable read model |
| `services/verification-coordinator` | Go | Task distribution, cross-check aggregation, dispute intake |
| `services/settlement-adapters` | Go | Provider-specific settlement integration |

## 4. Trust boundaries

| Boundary | What crosses it | Assumption | Enforcement |
| --- | --- | --- | --- |
| Mobile → chain | Attestations | Device may be Byzantine, offline, or cloned | Independent recheck, duplicate assignment, quorum, dispute window, rate limits |
| Issuer → rights registry | Signed rights definitions | Issuer may be malicious | Issuer authorization, signature checks, lifecycle guards, legal metadata, audit trail |
| Settlement adapter → chain | Payment status | Provider may lie or be compromised | Authenticated provider callback, confirmation evidence, reconciliation, manual dispute |
| Validator → consensus | Votes/proposals | Up to f may be Byzantine | BFT safety threshold (<1/3), liveness (<2/3), evidence recording |
| Governance → authority | Validator set changes | Governance may be captured | Multi-body approval, timelocks, public process, conflict-of-interest disclosure |
| Sponsor → fees | Fee grants | Sponsor may revoke or exceed budget | Per-budget caps, quota accounting, revocation, usage monitoring |

## 5. Consensus and validator model

CometBFT with a validator set maintained by `x/authority` (no staking module).
Voting power is assigned explicitly through governance resolutions, capped per
operator. Tokenless BFT removes economic slashing; security relies on permissioned
admission, legal/organizational accountability, transparency, and BFT thresholds.
Details and limitations: CONSENSUS_SPEC.md.

## 6. PER protocol layer

PER definitions are canonical documents (deterministic CBOR) hashed and referenced
on-chain. The chain stores lifecycle state, issuer/holder references, category,
profile, jurisdiction code and hashes of legal documents. Sensitive documents remain
off-chain. Regulated categories (ownership interests, fund interests, revenue rights)
are disabled unless an issuer is explicitly authorized under the regulated profile.
Details: PER_SPEC.md and DATA_MODEL.md.

## 7. Tokenless economics

Every Cosmos SDK chain has a base denom. POKD uses `upokd` strictly as an internal,
non-transferable accounting unit:

- Bank send restrictions block user-to-user transfers; only module accounts and
  fee deduction are permitted (implementation detail confirmed in Milestone 1).
- No staking module; validators are not bonded and earn no block rewards.
- Fees may be zero; anti-spam relies on sponsorship quotas, rate limits, and priority.
- Validator and contributor compensation comes from external funded budgets and
  service contracts, recorded as PER service reward rights. No automatic rewards.
Details: NODE_ECONOMICS.md.

## 8. Mobile verification

Four capability-based roles: participation node, mobile verification node, mobile
verification committee, institutional validator. Tasks are assigned per epoch, executed
offline-tolerant, signed, submitted, cross-checked, and aggregated. PoMV is a record of
verified work on committed inputs, not a proof of personhood or device honesty.
Details: MOBILE_VERIFICATION_SPEC.md.

## 9. Privacy and data architecture

- On-chain: DIDs/pseudonymous references, hashes, jurisdiction codes, lifecycle state,
  aggregate attestations. Never names, addresses, banking data, or document contents.
- Off-chain: encrypted rights documents, evidence bundles, KYC artifacts held by
  authorized issuers, not by the chain.
- Selective disclosure: salted commitments, verifiable credentials, status lists.
Details: DATA_MODEL.md.

## 10. Rejected alternatives (recorded in ADRs)

| Alternative | Why rejected for v1 |
| --- | --- |
| Proof-of-stake with a native token | Violates the tokenless premise; converts participation into speculation |
| Enterprise PoA module | Commercial license; not open infrastructure |
| Phone-based consensus | Unsafe without formal analysis of churn, sybil, partition; see ADR-0003 |
| EVM compatibility | Not required to validate PER; adds attack surface and incompatible upgrade coupling |
| Storing full rights documents on-chain | Privacy, immutability of personal data, cost |
| Automatic per-task cash rewards | Unfunded promises; conflates contribution with payment |
| IBC in v1 | No counterparty chains yet; later through a dedicated change |

## 11. Open architectural questions

1. Exact genesis validator set and power cap for Milestone 1 devnet.
2. Whether `x/governance` uses the SDK group module or a fully custom design.
3. Randomness source for committee selection (VRF vs. external beacon) after research.
4. Mobile attestation key scheme (Ed25519 assumed) and recovery model.
5. Fee/sponsorship mechanics with zero base fees and the bank send restriction.
6. Long-term legal structure for validator operators and budget holders.

Each question gets an OpenSpec change and, where architecture-relevant, an ADR.

## 12. Node Capital Economy (added)

Node infrastructure participation is layered on the existing modules; see
[NODE_CAPITAL_ECONOMY.md](NODE_CAPITAL_ECONOMY.md). New module `x/nodecapital`
(node registry, project registry, service orders, revenue ledger, performance
records) reads `x/economics` (funded budgets, contribution proofs),
`x/settlement` (provider confirmation) and `x/identity` (controllers). The
revenue trace is Customer → Order → Budget → Task → Contribution Proof →
Acceptance → Revenue Record → PER Right → External Settlement. No custody, no
token, no consensus-power market. Settlement execution sits behind the
`SettlementAdapter` interface in `services/settlement-adapters`.
