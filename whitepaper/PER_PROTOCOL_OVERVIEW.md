# PER Protocol Overview

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md). Implementation:
`per/` (Go library) and `chain/x/rights` (registry). Status labels: **I** =
implemented, **D** = in development, **P** = planned, **X** = experimental, **R**
= research required.

## 1. Purpose

PER represents economic rights as canonical, content-addressed objects with an
enforced lifecycle. It is chain-independent: any client that can decode
deterministic CBOR and hash it can verify a right against on-chain state.

PER does not create legal title. A recorded right is a technical claim record;
enforcement depends on the underlying contract and jurisdiction.

## 2. Rights object (schema 2.0)

Required: protocol, issuer DID, holder reference, category, profile,
permissions, effective time, transferability, delegation, revocation policy,
jurisdiction, legal document reference.
Optional (all `omitempty`, preserving legacy ids): schema version, expiry,
classification, project id, entitlement type, eligibility/issuance/supply/
exercise policies, legal classification, funding source, payment formula hash,
settlement requirements, approvals, dispute resolution, metadata commitment,
extensions.

**I:** encoding, validation, id stability for legacy definitions.

## 3. Classification

| Class | Meaning | Profile | Notes |
| --- | --- | --- | --- |
| PER-N | Network participation (credential, access) | core | never financial categories |
| PER-S | Service payment claim | contract | requires budget/contract context |
| PER-P | Project economic right | contract/regulated | revenue variants legally gated |
| PER-G | Governance right | core + governance category | no automatic consensus power |
| PER-M | Market-eligible | regulated only | transfers disabled by code |

**I:** library validation; PER-M transfer gate in `x/rights`.

## 4. Lifecycle

States and transitions are defined in `per/lifecycle` (see Whitepaper §7).
Guards split into protocol-level (closed transition table) and chain-level
(actor, sequence, expiry, approvals, settlement).

**I:** all listed chain messages. **P:** rights-level dispute resolution
messages (currently suspend + off-chain process).

## 5. Evidence

Evidence references are 32-byte hashes with media type, optional URI and
confidentiality class. The chain stores hashes only. `x/evidence` as a separate
module is **P**; evidence hashes currently live in rights definitions and
economics records.

## 6. Composition

Compositions form a bounded DAG (max 256 components, depth 16). Effective
permissions are the intersection of components; the aggregate profile is the
most restrictive; duplicate obligations, conflicting settlement routes and
contradictory exclusions are rejected. **I** and unit-tested.

## 7. Settlement

A right settles only through `MsgSettleRight` by the rights authority with a
settlement record whose `rights_id` matches and whose status is provider-
confirmed `settled`. Settling is terminal and sequence-guarded. **I.**

## 8. Message surface

Issue, Activate, Exercise, Approve, Revoke, Compose, Transfer, Delegate,
RevokeDelegation, Suspend, Resume, Settle. Queries: Right, Composition,
Delegation, RightsByHolder. **I.**

## 9. Security invariants (tested)

1. Issuance requires an active issuer and controller signature.
2. No mutation of a stored right without re-hashing the definition.
3. `action_seq` prevents replay; expiry is enforced lazily on action.
4. Exercise happens once; settlement once, only with confirmation.
5. Composition cannot escalate permissions.
6. Regulated categories require the regulated issuer profile.
7. PER-M cannot transfer while the marketplace is disabled.

## 10. Open questions

- Commitment-holder exercise (selective presentation) is **P**.
- Status-list format for revocation is **P**.
- Legal enforceability across jurisdictions is an open legal question (**R**),
  not a protocol guarantee.
- Divisibility is modeled as multiple rights; a standard for partial economic
  interests is **P**.
