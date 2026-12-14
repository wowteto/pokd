# PER Protocol Specification (3.0)

Version: per/1 (wire) + schema_version 2.0 (object). Extends root `PER_SPEC.md`.

## 1. Two-level versioning

- `protocol` field: wire format (`per/1`). Changing it is a breaking change.
- `schema_version` field: Rights Object schema (`1.0` legacy/absent, `2.0` current).
  Readers must accept absent (treated as 1.0). Writers should emit `2.0`.

## 2. Classification (normative)

| Class | Meaning | Allowed profiles | Categories (examples) | Transfer |
| --- | --- | --- | --- | --- |
| PER-N | Network participation (non-financial) | core | contribution, access, governance(credential), grant(recognition) | Per policy; never implies returns |
| PER-S | Service payment claim | contract | service, contractual_payment_claim, reward(contractual) | Per contract; default non-transferable |
| PER-P | Project economic right | contract (lease/services) or regulated (revenue share) | service, revenue, ownership/fund (gated) | Restricted; C/D legal gate at project level |
| PER-G | Governance right | core | governance | Delegation per governance rules; no consensus power by itself |
| PER-M | Market-eligible | regulated only | revenue, ownership, fund | **Disabled by default**: transfers rejected in code until legal activation |

Classification is metadata asserted by the issuer and validated for consistency
with profile/category. It is not a legal determination.

## 3. Issuance authorization

Same as PER_SPEC: signer controls issuer DID (`x/identity`), issuer active for
the profile. PER-M additionally requires the regulated profile (issuer-side).

## 4. Lifecycle

States/transitions: see [PER_LIFECYCLE_STATE_MACHINE.md](PER_LIFECYCLE_STATE_MACHINE.md).
Chain messages: Issue, Activate, Exercise, Approve, Revoke, Transfer, Delegate,
RevokeDelegation, Suspend, Resume, Settle, Compose.

## 5. Settlement

`Settle` requires: state Approved/SettlementPending, authority signer, linked
settlement in `x/settlement` with status `settled` and `rights_id` matching.
Double settlement is impossible: Settled is terminal and settle consumes a
sequence number.
