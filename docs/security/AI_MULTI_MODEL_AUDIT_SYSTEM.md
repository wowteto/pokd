# POKD Multi-Model AI Audit System

Version: 1.0 · Governing rule: **AI audits are labeled AI audits.** Nothing in
this system may be represented as a human independent audit or a third-party
firm opinion. The three tiers prove different things:

| Tier | What it proves | What it does NOT prove |
| --- | --- | --- |
| T0 — Deterministic tooling | Known-bad patterns absent by construction: gosec (0 findings), govulncheck (gated), go vet, reproducible builds, full test suites, fuzz runs | Absence of novel/logic bugs |
| T1 — AI code review (single model/session) | Systematic trace coverage of handlers, authz, validation, money paths; concrete exploitable findings with file:line | Independence from the codebase's authoring context |
| T2 — Multi-model cross-audit (different model families + fresh sessions) | Second-opinion coverage; disagreements surface blind spots; attack simulations executed, not just reviewed | Human accountability, legal-grade assurance, freedom from shared model-class blind spots |
| T3 — Independent human audit | Professional liability-backed review by qualified auditors with no authorship stake | (required before real-value mainnet; AI can prepare and support, never substitute) |

## Operating protocol (rounds)

Each round is a published artifact in `docs/security/` with: scope, model(s)
used, session independence notes, findings (severity/file:line/exploit/fix),
disposition per finding (fixed + commit, or accepted-risk rationale), and
regression tests added. Rounds already executed:

- **Round 0 (2026-12-14)** — gosec triage (37 → 0), govulncheck remediation.
  Reports: `GOSEC_REPORT.md`, `GOVULNCHECK_REPORT.md`.
- **Round 1 (2026-12-14)** — internal AI audit (authoring-context session):
  manual trace of every state-changing handler; 3 confirmed findings fixed
  (gateway auth, webhook secret default, home-node fail-open key).
  Report: `AI_SECURITY_AUDIT_2026-12-14.md`.
- **Round 2 (2026-12-14)** — independent reviewer-agent session (fresh
  context, read-only): verdict BLOCK, F-01–F-17 (3 critical, 4 high);
  all remediated + regression tests. Addendum in the Round 1 report.
- **Round 3 (2026-12-15)** — funds-flow focused pass (separate general-agent
  session writing the report file directly): verdict BLOCK, R3-01…R3-13
  (fake confirmations, cross-module double-use, invented revenue, proof
  cloning, shared-secret defeat, genesis registry loss). All Highs fixed
  with regression tests + live drills; Mediums fixed or documented as
  residuals. Report + remediation addendum:
  `FUNDS_FLOW_AUDIT_ROUND3.md`.

## Required attack simulations (executed, not just reviewed)

| Simulation | Harness | Covers |
| --- | --- | --- |
| Consensus equivocation → evidence → removal → chain continues | `localnet.ps1 -Action authority-test` (record-equivocation step) | C6 flow, quorum safety under removal |
| Sybil/power concentration attempt | genesis validation + tests (30% cap, duplicate key/operator rejection) | F-06adjacent, C2 admission |
| Sponsorship drain attempt | keeper tests + `e2e-test` budget caps | F-11 outstanding-cap enforcement |
| Fake payment confirmation | `webhook-test` negative cases (bad sig 401, amount mismatch 400) | F-02 rail forgery |
| Double-claim attempts | keeper tests (single-use proofs/settlements/approvals) | F-07/F-13 regressions |
| Freeze/griefing via disputes | keeper tests (settlement + verification dispute authz/state) | F-01/F-04 regressions |
| Offline/recovery under network loss | `offline-recovery.ps1` | M5 |
| Load/soak baseline | `load-test` | E12 |

## Rules

1. A finding is not closed by documentation — only by a code fix (or an
   explicit accepted-risk entry signed in the report) **plus** a regression
   test or live drill proving the fix.
2. Findings are never deleted from reports; dispositions append.
3. New models/sessions are added by appending rounds, never by editing old
   reports' conclusions.
4. T3 (human) remains a hard launch gate for real-value mainnet
   (MAINNET_READINESS S1). T0–T2 exist to make T3 cheaper and faster — and to
   catch everything catchable before humans are paid to look.
5. Dependency/supply-chain review is part of every round: new dependencies
   require justification, pinned versions, and a clean govulncheck delta.
