# Genesis Contribution → Rights

Version: 3.0-draft. Implements spec §5.

## 1. Journey

```text
Join → Register identity (x/identity party; DID bound to controller)
     → Run mobile node (x/verification registration + tasks)
     → Complete tasks → signed attestations → PoMV records
     → Contribution Proofs (x/economics, kind=pomv|verification|manual)
     → Reputation record (authority-recorded, evidence hash, proof-counted)
     → Badges (authority-awarded, proof-gated)
     → Eligibility evaluations (proof-count thresholds per criteria hash)
     → Apply for service contracts (x/economics tasks) / projects (x/nodecapital)
```

## 2. Credentials (badges)

Types: `genesis_pioneer`, `mobile_verifier`, `per_explorer`, `agent_operator`,
`security_guardian`, `network_builder`, (developer work maps to network_builder /
per_explorer criteria as published by the awarding body). Rules:

- Awarding requires ≥1 contribution proof for the subject (on-chain check).
- Criteria are hash-committed and published off-chain.
- Revocable by authority with audit event.
- Badges are non-transferable records. They confer **no** automatic financial
  rights, no airdrop promise, no payout.

## 3. Eligibility engine

`MsgEvaluateEligibility{did, criteria_hash, min_proofs}` (authority) writes an
`EligibilityRecord{eligible = proofs_count >= min_proofs}`. Criteria documents
(hashes) define thresholds and any extra conditions off-chain; the chain checks
the verifiable part (proof count). Eligibility enables applications; it never
auto-grants payment rights. Service compensation still requires a funded budget,
task acceptance and settlement.

## 4. Separation guarantees

- GP: award-only, no transfer/redeem/convert messages.
- Contribution Proof: evidence; not currency; not entitlement.
- Badges/reputation: recognition/qualification signals; not consensus power.
- No invitation-based rewards anywhere in the code paths.
