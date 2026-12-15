# POKD Mainnet Launch Checklist

Status: **NOT a mainnet launch authorization.** This checklist sequences the
remaining external gates so a launch can happen quickly and honestly once they
close. Items marked DONE have in-repo evidence; items marked EXTERNAL require
people/organizations outside this repository. Nothing here may be skipped by
relabeling.

## Phase 0 — Candidate freeze (repository, DONE locally)

- [x] All engineering gates E1–E12 done (E7: one unfixable upstream advisory
      tracked; CI gates any new advisory)
- [x] Internal AI security audit + independent reviewer session; F-01–F-17 fixed
- [x] Device e2e (M3/M4), offline/recovery (M5) on accelerated emulator
- [x] Reproducible release build + checksums (E9), CI artifacts
- [x] Key-ceremony rehearsal (local simulation) + checklist
- [x] Vulnerability disclosure channel live (GitHub PVR)

## Phase 1 — Independent assurance (EXTERNAL, blocking)

- [ ] **S1** Engage an independent audit firm/qualified auditors; publish scope
      (all hand-written Go + mobile protocol + gateway).
- [ ] **S2** Fix audit findings; re-test; publish audit report (or redacted
      summary with remediation evidence).
- [ ] Re-run gosec/govulncheck/full tests on the audited commit; freeze code.

## Phase 2 — Keys and validators (EXTERNAL, blocking)

- [ ] **C1** Real multi-party key ceremony: independent holders, air-gapped
      signing, verified backups, public transcript (rehearsal script:
      `scripts/key-ceremony-rehearsal.ps1`).
- [ ] Rotate `x/authority` authority to the multisig address via governance.
- [ ] **C2** Admit independent validator operators (documented process exists);
      each runs its own infrastructure and key custody.
- [ ] Emergency/governance bodies staffed by distinct real people (security
      committee powers are currently 1-of-n break-glass by design, C6/F-06
      mitigation; oversight ratification must be genuinely separate).

## Phase 3 — Public testnet (EXTERNAL, blocking)

- [ ] **C3** Deploy public testnet from the frozen release build; publish
      endpoints, genesis, validator set.
- [ ] Monitoring/alerts live (height halt, peer loss, evidence events);
      explorer fed from real nodes (static devnet UI replaced).
- [ ] Soak period with fault drills: operator removal/readmission
      (`authority-test` flow), equivocation evidence → removal (C6 flow),
      export/import upgrade rehearsal on the public genesis.

## Phase 4 — Legal and money (EXTERNAL, blocking)

- [ ] **L2/L6** Counsel opinions per launch jurisdiction (PER classification,
      tax/accounting). Until then PER-M transfers and regulated profiles stay
      code-disabled.
- [ ] **L3** Regulated-profile activation policy approved (or keep disabled).
- [ ] **L5** Real PSP contracted (universal webhook rail already proven:
      `webhook-test` + `e2e-test`); real customer funding the first budgets.
- [ ] **L4** PER-M marketplace activation decision recorded by counsel.

## Phase 5 — Launch

- [ ] Go/no-go review against `MAINNET_READINESS.md`: every gate DONE, no
      BLOCKED/PARTIAL remaining except explicitly accepted risks signed by
      named owners.
- [ ] Mainnet genesis ceremony (Phase 2 keys + admitted validators), launch
      at an announced height, public explorer + status page from real nodes.
- [ ] Update README/status page badges only at this point.

## What "done locally" does not mean

Local rehearsals (devnet, emulator, simulated PSP, rehearsal ceremony) prove
mechanics. They are not substitutes for independent audit, real holders, real
validators, counsel, or real money. Any document claiming otherwise is wrong.
