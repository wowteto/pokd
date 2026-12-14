# Governance Specification

Version: draft 0.1 (Milestone 0). Module: `x/governance`.

## 1. Principles

- **Pluralistic:** multiple stakeholder bodies with distinct mandates, not one token
  holder class.
- **No token voting.** Voting eligibility comes from roles, mandates, and
  credentials, never from Goodness Points, holdings, or referrals.
- **Transparent:** proposals, votes, disclosures, and execution are public.
- **Bounded emergency power:** time-limited, logged, reviewed.
- **Honest maturity:** early governance is operated by a small set of organizations.
  Decentralization is measured, not claimed.

## 2. Domains and bodies

| Domain | Body (initial) | Mandate |
| --- | --- | --- |
| Protocol governance | Protocol Council | Module parameters, upgrades, roadmap |
| Technical security | Security Committee | Incident response, emergency suspension, audits |
| Developer ecosystem | Maintainers | SDKs, tooling, grants review |
| Organization & issuer governance | Issuer Council | Issuer authorization, regulated profile gates |
| Community | Community Assembly | Non-binding advice, representation, appeals |
| Independent oversight | Oversight Board | Conflict review, emergency review, appeals |

Bodies are defined on-chain with membership records (DIDs), term limits, and
removal procedures. A person may sit on at most one voting body at a time to reduce
capture (initial policy; reviewable).

## 3. Eligibility and membership

- Members are appointed through published processes (application, nomination,
  election by eligible stakeholders) recorded off-chain with on-chain commitments.
- Eligibility criteria are public and versioned.
- Membership changes take effect after a timelock.
- No membership for anonymous keys without a disclosed accountable organization.

## 4. Proposals

```text
Proposal {
  proposal_id
  body
  kind: parameter | module_enable | validator_change | budget | upgrade | emergency
  title, description_hash
  disclosures[]   // conflicts of interest
  actions[]       // typed Msg actions, bounded
  deposit_ref?    // anti-spam, non-financial
  created_height, voting_period, timelock
}
```

- Proposal text is off-chain; the hash and typed actions are on-chain.
- Actions are validated against an allowlist per proposal kind.
- Votes are recorded per member with rationale; approvals require the body's
  threshold (initial: 2/3 of voting members, quorum 2/3).
- Execution is automatic after the timelock unless vetoed by an authorized body.

## 5. Conflict of interest

- Mandatory disclosure at proposal creation and before voting.
- A conflicted member must abstain; violation is grounds for removal and review.
- Oversight Board reviews disclosures quarterly and on incident.

## 6. Timelocks

| Action | Timelock (initial proposal) |
| --- | --- |
| Parameter change | 7 days |
| Validator admission/removal | 7 days |
| Module enable/disable | 14 days |
| Software upgrade | 14 days + coordinated upgrade height |
| Budget approval | 3 days |
| Emergency suspension | immediate, with 72-hour review |

## 7. Emergency powers

- Scope: suspend a validator, pause a module, freeze a compromised issuer, emergency
  upgrade coordination.
- Exercised by the Security Committee with one Oversight member concurrence.
- Automatically expires after 14 days unless reviewed and ratified.
- Every use produces a public incident report and a post-mortem.
- No emergency power may mint value, change ownership, or remove oversight.

## 8. Execution and auditing

- All executed actions emit events with proposal id, body, and signer set.
- An append-only governance log is indexed and published.
- Annual (or milestone) governance audits by an independent reviewer.

## 9. Roadmap for governance maturity

1. **M0–M1:** maintainer-operated configured governance (documented).
2. **M2–M3:** on-chain bodies, proposals, timelocks for validator changes.
3. **M5:** issuer council and regulated-profile gates.
4. **M6+:** independent members, measured decentralization metrics (body
   independence, decision latency, capture indicators).

## 10. Prohibited

- Token-weighted or Goodness-Point-weighted financial/consensus decisions.
- Unrestricted founder veto or unilateral upgrade authority.
- Secret proposals or votes (except documented security embargoes).
- Emergency powers without sunset and review.

## 11. Open questions

1. Legal form and liability of bodies.
2. Appeals process design.
3. How community assembly members are selected.
4. Whether any body should have veto rights over others.

## 12. Node-capital governance touchpoints

`x/governance` also governs node-capital risk surfaces: provider authorization
revocation, emergency suspension of abusive operators/providers (time-limited,
oversight-reviewed), and approval of legal-review-gated project categories.
Governance does not set revenue splits or prices — those are contractual.
Performance rankings remain commercial metadata with no consensus effect.
