# Design: per-core

## Split of responsibilities

| Layer | Knows | Never knows |
| --- | --- | --- |
| `per/` library | Canonical encoding, ids, lifecycle rules, composition graph | Chain state, accounts, governance |
| `x/identity` | Issuers, controllers, profiles, authority | Rights content |
| `x/rights` | Rights commitments, lifecycle state, approvals, compositions | Full legal documents, personal data |

## Rights flow

1. Issuer builds a `RightsDefinition` and canonical CBOR off-chain.
2. `MsgIssueRight{signer, definition}`: the chain decodes, validates, recomputes the
   rights id, checks the signer controls the issuer DID and the issuer is active for
   the profile, then stores only the commitment and index fields.
3. Lifecycle messages carry the definition again; the chain re-hashes it and
   requires it to match the stored id, then enforces sequence, state machine, actor
   permissions, expiry and approvals.
4. Exercise sets a unique `exercise_id`; approval rules are tracked per
   `(rights_id, rule, approver)`.
5. `MsgComposeRights` derives profile and permissions from component definitions
   (never from caller claims), validates the graph, and stores the aggregate id.

## Key decisions

- Definitions are never stored on-chain.
- Content addressing uses SHA-256 over `domain || deterministic CBOR`.
- Action replay protection uses `action_seq`, bound to the stored record.
- Partial approvals consume a sequence number so each action is unique.
- No approval rules means exercise auto-approves (documented).
- Commitment holders cannot exercise in this change (presentation scheme later).
- Settlement transition is deferred to `x/settlement` (Milestone 5).

## Security

- Issuer impersonation: signature + controller registry (P1).
- Double exercise: exercise id + state machine (P2).
- Forgery: canonical re-encoding and hash equality (P3).
- Replay: chain-scoped tx signature + action_seq (P4).
- Composition escalation: permission intersection and derived fields (P6).
- Regulated bypass: profile gate through issuer authorization (P10).
- Residual: identity registration is genesis-only; regulated profile activation is
  not yet a live process; no settlement confirmation.
