# PER Lifecycle State Machine

States (`per/lifecycle`): Draft, Authorized, Issued, Active, Exercised,
Approved, SettlementPending, Settled, Expired, Revoked, Disputed, Suspended,
Rejected. Terminal: Settled, Expired, Revoked, Rejected.

```text
Draft ──authorize──► Authorized ──issue──► Issued ──activate──► Active
Active ──exercise──► Exercised ──approve──► Approved ──request_settlement──► SettlementPending ──settle──► Settled
```

| Action | From | To | Actor | Chain message |
| --- | --- | --- | --- | --- |
| authorize | Draft | Authorized | issuer (library-level; chain starts at Issued for MVP) | — (off-chain prep) |
| issue | Authorized | Issued | issuer controller | MsgIssueRight |
| activate | Issued | Active | any (effective time reached) | MsgActivateRight |
| exercise | Active | Exercised | holder or active delegate | MsgExerciseRight |
| approve | Exercised | Approved | approvers (m-of-n) or auto if no rules | MsgApproveRight |
| request_settlement | Approved | SettlementPending | system/issuer | internal step of MsgSettleRight |
| settle | SettlementPending | Settled | authority + confirmed settlement | MsgSettleRight |
| transfer | Issued/Active | same state, holder changes | holder (+issuer if issuer_approved) | MsgTransferRight |
| delegate | Issued/Active | same state + delegation record | holder | MsgDelegateRight |
| revoke_delegation | — | delegation revoked | holder/issuer/authority | MsgRevokeDelegation |
| suspend | Issued/Active/Exercised/Approved/SettlementPending | Suspended | issuer or authority | MsgSuspendRight |
| resume | Suspended | prior state | issuer or authority | MsgResumeRight |
| revoke | any non-terminal | Revoked | per revocation policy | MsgRevokeRight |
| expire | any non-terminal | Expired | time (enforced on next action) | lazy in loadAction |

Dispute/resolve transitions exist in the library state machine; chain dispute
handling for rights is via suspension + off-chain process in the MVP (documented
limitation). Every chain action consumes `action_seq` (replay protection) and
bumps `version`. Exercise is once-only (unique exercise_id); settle is once-only
(terminal + settlement link).
