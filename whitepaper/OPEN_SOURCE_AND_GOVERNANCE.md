# Open Source and Governance

Companion to the [POKD Whitepaper 1.0](POKD_WHITEPAPER_1.0.md).

## 1. Open-source principles

POKD commits to open infrastructure: public protocol specifications, room for
third-party PER implementations, open SDKs and developer tooling, community
contributions, transparent governance, and community-friendly patent licensing
*if* patents are ever obtained. These are principles and intentions; only a
signed license or patent grant creates legal obligations.

## 2. License status

- The repository is licensed under the **Apache License 2.0** (`LICENSE`),
  approved by the founder.
- License changes require founder approval and legal review; this document does
  not change them.
- The whitepaper and specifications are published for review under the same
  repository terms.

## 3. Contribution process

1. Every significant change starts as an OpenSpec change
   (`openspec/changes/<id>/`) with proposal, design, spec deltas and tasks.
2. Specs are reviewed before implementation.
3. Implementation must include tests; no module is complete without them.
4. CI gates: formatting, vet/lint, unit tests, dependency integrity.
5. Architecture decisions are recorded as ADRs (`docs/adr/`).

Repository rule: never report a test as passing unless it was executed; never
introduce a native token, staking, or mobile consensus power silently.

## 4. Governance

Pluralistic, scoped bodies (protocol, security, developer ecosystem, issuer,
community, oversight) with quorum/threshold voting, conflict-of-interest
disclosures, public proposals and timelocked execution. Emergency powers are
security-committee-only, time-limited and oversight-reviewed.

Governance weight never comes from tokens, Goodness Points, referrals or device
counts. Early governance is operated by a small known set of organizations;
decentralization is measured, not claimed.

## 5. Patent policy intent

If POKD obtains patents, the intent is community-friendly licensing consistent
with open infrastructure. This is an aspiration, not a current legal
commitment; no patent has been filed or claimed, and no patentability claim is
made.

## 6. Publication process

Whitepaper drafts are prepared for founder review. Nothing is pushed or
published automatically. Publication to GitHub requires explicit approval plus
a configured remote and credentials; this environment has neither an approved
license nor a GitHub remote.
