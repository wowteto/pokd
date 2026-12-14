# PER — Programmable Economic Rights Protocol Specification

Version: `per/1` draft (Milestone 0). Reference implementation: `per/` (to be built in
Milestone 2). On-chain registry: `x/rights`.

## 1. What PER is

PER is a protocol for representing, verifying, composing, authorizing and executing
economic rights. A right is a deterministic, signed definition plus a lifecycle state.
PER is not an NFT standard, a loyalty-point system, or a token. It is modular and
independent of the chain implementation: the same canonical definition can be
verified by any client.

**PER does not create legal title, enforce obligations, or determine legal
classification.** It records claims and their provenance; enforcement is external.

## 2. Rights object

```text
RightsDefinition {
  protocol            "per/1"
  issuer              DID
  holder              HolderRef        // DID | salted commitment | eligibility predicate
  category            RightsCategory
  profile             core | contract | regulated
  evidence[]          EvidenceRef      // content hashes + media type + URI hint
  conditions[]        Condition        // machine-checkable predicates + free-text refs
  permissions[]       Permission       // exercise/transfer/delegate/revoke scopes
  effective_from      timestamp
  expires_at          timestamp | never
  transferability     non_transferable | issuer_approved | free_with_policy
  delegation          none | scoped | full
  revocation          RevocationPolicy
  jurisdiction        { country: ISO-3166-1, subdivision?: ISO-3166-2, legal_basis_ref }
  legal_document      { hash, media_type, uri?, confidentiality }
  settlement          SettlementRequirements
  approvals[]         ApprovalRule
  extensions          map<text, canonical-value>   // namespaced, optional
}
```

`rights_id = SHA-256("per/rights/v1" || canonical_cbor(RightsDefinition))`, rendered as
`per:right:<multibase>`. Content addressing means any change produces a new right;
there is no mutable definition.

On-chain the registry stores the 32-byte `rights_id`, issuer, holder reference,
category, profile, jurisdiction country, lifecycle state, version counter, and hashes
of each action. Full definitions live off-chain (issuer or holder infrastructure) and
can be presented selectively.

### 2.1 Canonical serialization

- **Deterministic CBOR** (RFC 8949 §4.2.1): shortest integer encoding, definite
  lengths, map keys sorted bytewise by encoded key, no NaN/Infinity.
- All text fields are Unicode **NFC** normalized before encoding.
- Timestamps are integer Unix seconds (UTC), never local time.
- Hashes are SHA-256 unless a version field says otherwise.
- JSON-LD is allowed only for W3C VC interoperability, never for hashing.
- Unknown fields are rejected (`extensions` is the only extension point).

### 2.2 Validation

Schema validation happens in three places: issuer SDK (pre-signing), chain
(`x/rights` message validation), and independent verifier clients. A definition is
valid only if all of: protocol version supported, required fields present, category
allowed in profile, times consistent (`effective_from < expires_at`), approvals
satisfiable, settlement requirements complete for the category, and legal document
hash present.

## 3. Categories and profiles

| Category | Core | Contract | Regulated |
| --- | --- | --- | --- |
| Contribution Rights | ✅ | ✅ | — |
| Reward Rights | ✅ (recognition only) | ✅ | — |
| Grant Rights | ✅ | ✅ | — |
| Service Rights | ✅ | ✅ | — |
| Governance Rights | ✅ | — | — |
| Access Rights | ✅ | ✅ | — |
| Delegation Rights | ✅ | ✅ | — |
| Contractual Payment Claims | — | ✅ | — |
| Revenue Rights | — | — | ⛔ gated |
| Ownership Interests | — | — | ⛔ gated |
| Fund Interests | — | — | ⛔ gated |

- **PER-Core:** contributions, credentials, access, organizational workflow.
- **PER-Contract:** contractual rewards, conditional payment claims, commercial
  entitlements, external settlement requests.
- **PER-Regulated:** securities, fund interests, investment products. Disabled by
  default at the module level and per issuer. Activation requires an issuer
  authorization record containing jurisdiction, legal entity, counsel attestation
  hash, and license reference. POKD builds gates, not loopholes.

Category is metadata, not legal classification. The same economic arrangement may be
classified differently across jurisdictions; the `legal_document` and issuer
authorization define the claim, and legal review determines the profile.

## 4. Lifecycle

```text
Draft → Authorized → Issued → Active → Exercised → Approved → SettlementPending → Settled
```

Alternative transitions:

```text
any non-terminal → Expired   (time)
any non-terminal → Revoked   (per RevocationPolicy)
any non-terminal → Suspended (issuer or governance)
Suspended → previous | Revoked
Exercised → Disputed → Approved | Rejected
SettlementPending → Disputed
```

| Transition | Actor | Guards |
| --- | --- | --- |
| Draft → Authorized | issuer / authorized agent | issuer active, approvals satisfied, schema valid |
| Authorized → Issued | issuer | holder reference set, issuance nonce unused, evidence present |
| Issued → Active | any (permissionless) | `effective_from` reached, not revoked/expired |
| Active → Exercised | holder or delegate | permission `exercise`, conditions satisfied, exercise id unique |
| Exercised → Approved | approver(s) | approval rules satisfied, not disputed |
| Approved → SettlementPending | issuer/system | settlement requirements complete |
| SettlementPending → Settled | `x/settlement` | authenticated external confirmation evidence |
| * → Revoked | per policy | revoker authorized at that height, policy conditions |
| * → Suspended | issuer/governance | dispute or compliance hold |
| * → Expired | any | `expires_at` passed |

Terminal states: `Settled`, `Expired`, `Revoked`. Every transition is an on-chain
message with `chain_id`, `rights_id`, `action_seq`, and a signature; replay across
chains or heights is rejected.

Prohibited (enforced and tested): unauthorized issuance, double exercise of the same
obligation, duplicate settlement, replay, unauthorized revocation/transfer/delegation,
and any transition not in this table.

## 5. Composition

A composition is a DAG of rights plus rules:

```text
Composition {
  components[]   rights_id
  edges[]        { from, to, kind: requires | bundles | delegates | excludes }
  rules[]        Condition
  aggregate_id   content hash of components + rules
}
```

Requirements:

- **Acyclic.** Cycle detection on every insertion; maximum depth 16, maximum 256
  components per composition.
- **No privilege escalation.** Effective permissions = intersection of component
  permission sets, never their union. A composition cannot grant a permission none
  of its components grant.
- **No duplicate claims.** Two components referencing the same underlying obligation
  hash are rejected unless explicitly declared as a partial split with distinct
  settlement instructions.
- **Conflicting settlement instructions** are rejected: one obligation, one active
  settlement route.
- **Mutually exclusive rights** (e.g. transferable and non-transferable variants of the
  same claim) cannot be active together.
- **Profile is the most restrictive** of the components. Regulated content cannot be
  smuggled into a core composition.
- **Provenance preserved:** the aggregate stores all component ids and their state at
  composition time.
- **Issuer authority preserved:** composition never overrides an individual issuer's
  revocation or restrictions.

Composition is deterministic: the same components and rules yield the same aggregate
id and the same effective permission set.

## 6. Authorization model

- **Issuers** are registered in `x/identity` with a DID, jurisdiction, profile
  permission, and status. Only active issuers can issue.
- **Agents** (human or AI) act through delegation chains with scoped permissions,
  spending/operation limits, expiry, and revocation (see AGENT_AUTHORIZATION in
  `openspec/changes/bootstrap-pokd/specs/agent-authorization/spec.md`).
- **Approvals** are m-of-n rules over approver DIDs, evaluated at transition time.
- **RevocationPolicy** specifies revokers (issuer, holder, governance, court
  reference), conditions, and whether revocation is unilateral or disputed.
- **Keys:** account signatures are secp256k1 (Cosmos native). Mobile attestations use
  Ed25519. Rights documents may additionally carry W3C VC proofs.

## 7. Evidence and privacy

- Evidence is content-addressed: hash + media type + optional URI + confidentiality
  class. The chain stores only hashes and status.
- Holder references can be salted commitments or eligibility predicates; disclosure
  is a presentation, not a chain write.
- Credential status (revocation) uses status lists referenced on-chain.
- Personal data, banking data, and legal documents never go on-chain. See
  DATA_MODEL.md.

## 8. Settlement requirements (interface only)

A right may declare settlement requirements: provider class, currency metadata,
confirmation requirements, reconciliation reference. `x/settlement` executes only
through authorized adapters, and a right becomes `Settled` only with authenticated
external confirmation. POKD does not hold user funds in the MVP.

## 9. Security invariants (test targets)

1. Every on-chain right traces to an authorized issuer at issuance height.
2. Transition relation is total and closed: no state change outside §4.
3. One exercise per obligation; one settlement per exercise.
4. Settlement requires provider confirmation evidence.
5. Composition graph is acyclic and permissions are monotonic non-increasing.
6. Definition mutation changes the id; identical definitions share the id.
7. Signed actions bind `chain_id`, `rights_id`, `action_seq`, and expiry.
8. Revocation authority is evaluated against the policy at the revocation height.

## 10. Interoperability

- W3C Verifiable Credentials 2.0 mapping for presentations.
- DID methods: `did:key` in v1; `did:pokd` later.
- External settlement adapters define their own message formats behind a common
  interface (`API_SPEC.md`).

## 11. Non-goals

Custody, payment execution, legal enforcement, transfer of title, identity
verification of natural persons, and automatic regulatory classification.

## 12. Open questions

1. Whether PER documents should be encrypted by default or only confidentiality-classed.
2. Status list format (Bitstring Status List vs. custom).
3. Holder binding for pseudonymous commitments (proof of possession).
4. Regulated profile activation process and who holds legal accountability.

## 13. Node-capital rights

Node infrastructure activity maps onto PER as distinct instruments — never one
tradable token: Node Service Reward Right (service/contractual payment claim),
Equipment Lease Right (contractual), Infrastructure Support Agreement
(service/access by terms), Revenue Sharing Agreement (`revenue`, regulated
profile, legal-review gated, non-transferable in the MVP), and Node Project
Participation Record (contribution). Service payment requests (pay for accepted
work) are kept strictly separate from revenue shares (share of future operating
results). Full specification: [NODE_PER_RIGHTS_SPEC.md](NODE_PER_RIGHTS_SPEC.md).
