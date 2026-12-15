# POKD Mainnet Launch Checklist

Version 2.0 (real-funds directive revision) · Architecture:
`docs/architecture/REAL_FUNDS_MAINNET_ARCHITECTURE.md` · Audit system:
`docs/security/AI_MULTI_MODEL_AUDIT_SYSTEM.md` · Validators/genesis:
`GENESIS_PLAN.md` · Gate evidence: `MAINNET_READINESS.md`.

Rule: a gate flips only on evidence. Business lines launch independently —
one blocked line never blocks the others, and no line launches by relabeling.

## Phase 0 — Candidate freeze (DONE locally)

- [x] Engineering gates E1–E12 done (E7: one unfixable upstream advisory tracked)
- [x] AI audit rounds 0–2 executed and remediated; round 3 (funds-flow) scoped
- [x] Device e2e + offline/recovery (M3–M5), economics e2e compensation loop
- [x] Reproducible release build v0.1.0-pre.1 + checksums published
- [x] Disclosure channel live (GitHub PVR)

## Phase 1 — Assurance (S1/S2, split by tier)

- [ ] **T1/T2 (AI multi-model)**: complete round 3 funds-flow pass; publish
      report + dispositions + regression tests. (In progress; does not
      substitute T3.)
- [ ] **T3 (human independent audit)**: engage qualified auditors, publish
      report, remediate, re-test, freeze audited commit. **Hard gate for
      real-value mainnet.**

## Phase 2 — Keys & validators (C1/C2)

- [ ] Real multi-party ceremony with independent holders (GENESIS_PLAN §3);
      rehearsal script already proven locally.
- [ ] Authority rotated to multisig via timelocked governance; old key retired.
- [ ] Independent operators recruited, vetted, trial-run on testnet (C2).

## Phase 3 — Public testnet (C3)

- [ ] Deploy from frozen release build; real endpoints/genesis published.
- [ ] Monitoring + explorer fed by real nodes; alerting wired to runbook.
- [ ] Drills: equivocation→removal, export/import, pause, operator loss.

## Phase 4 — Money business lines (legal split, per architecture §6)

Launch order is by regulatory surface, lowest first. Each line needs its own
sign-off; none may borrow another line's approval.

| Line | Activity | Needs | Status |
|---|---|---|---|
| A | Non-custodial PER record-keeping + signature verification | Counsel classification review of protocol + front-ends + marketing | BLOCKED on counsel (L2) |
| B | External-rail settlement evidence (EVM receipts, PSP webhooks into chain records) | Licensed PSP partner (L5); rail code proven | BLOCKED on partner + funds |
| C | Fiat on/off-ramp, exchange | Licensed partner entity | BLOCKED (partner-required by design) |
| D | Custody of user assets | Custodian licensing | EXCLUDED from v1.0 design |
| E | PER-M marketplace | Securities/token counsel + venue analysis (L4) | Code-disabled until counsel |
| F | Charity flows on rails A+B | Charity's own solicitation compliance + PSP partner | Follows A/B |

## Phase 5 — Launch (go/no-go)

- [ ] All Phase 1 T3, Phase 2, Phase 3 items done; Phase 4 lines A+B signed
      off by counsel for launch jurisdictions; C/D/E explicitly out of scope
      or licensed.
- [ ] Staged value caps + pause drill executed (architecture §4 additions).
- [ ] Mainnet genesis ceremony executed; badges updated only at this point.

## Upgrade path v0.1.0-pre.1 → v1.0

pre.2 settlement pause/caps + monitoring exports → pre.3 public-testnet
deployment package → pre.4 audit rounds 2–3 published → 1.0-rc frozen after
T3 remediation → 1.0 mainnet genesis. Detail in architecture §8.
