# Genesis Testnet Requirements Matrix

Statuses: PASS / PARTIAL / FAIL / BLOCKED (see Completion Audit §2 for scoring).
Severity = impact on Genesis Testnet readiness.

| ID | Requirement | Status | Severity | Evidence (files) | Missing work |
| --- | --- | --- | --- | --- | --- |
| A1 | Network startup / genesis / sync / restart | PASS | — | `scripts/localnet.ps1 -Action test` fresh PASS this audit; `chain/app/app.go` genesis wiring | Restart-persistence explicit test (covered implicitly by state reload in test runs) |
| A2 | CometBFT consensus & validator authority | PASS | — | `chain/x/authority/*`, cap/records in `CONSENSUS_SPEC.md`; unit tests | Equivocation evidence routing into x/authority (documented future work) |
| A3 | Transactions, status, explorer, replay protection | PARTIAL | HIGH | CLI tx + RPC queries; account-seq & `action_seq` replay protection in rights/verification | Block explorer/indexer (absent); live flows currently regressed (B-02) |
| B1 | Android app device flow (register→task→verify→sign→submit→record) | FAIL | CRITICAL | `mobile/` contains only protocol docs/vectors; no app code | Entire Android client + Rust core; real-device verification |
| B2 | Mobile security (keys, replay, duplicates, revocation, sybil) | PARTIAL | HIGH | Chain side: `chain/x/verification` (PoP, signatures, duplicates, deadlines, disputes) | Device keystore client, revocation UX, rate limiting, attestation-based sybil signals |
| B3 | Mobile reliability (offline, restart, battery, recovery) | BLOCKED | HIGH | — (no app/device in env) | Device + SDK to verify; documented procedure in Test Results |
| B4 | Mobile consensus boundary | PASS | — | Verification module never emits validator updates; only `x/authority` does | — |
| C1 | PER Rights Object schema & validation | PASS | — | `per/types/types.go`, `per/types/validate.go`, tests | — |
| C2 | PER lifecycle completeness | PARTIAL | HIGH | Issue/activate/exercise/approve/revoke/compose live in `chain/x/rights` | Transfer, delegate, suspend/resume, dispute chains, settle messages missing (lib defines states only) |
| C3 | PER security (unauthorized, replay, double exercise/settlement) | PARTIAL | HIGH | Unit tests: authz, replay, approvals, revocation in `x/rights`; settlement gating in economics/settlement | Transfer/delegation paths absent (cannot be attacked, but feature missing ⇒ PARTIAL) |
| C4 | PER categories & regulated gating | PARTIAL | MEDIUM | Profile checks in `per/types` + issuer profiles in `x/identity` | Runtime issuer registration; regulated activation process is genesis-only |
| D1 | Contribution Proof integrity | PARTIAL | HIGH | Signed attestations + PoMV (`x/verification`); economics proofs (`x/economics`) | Economics proofs lack proof signature + protocol version fields |
| D2 | Contributor profile | PARTIAL | MEDIUM | `ProofsByDid` query exists | Aggregated profile, device links, badges, visibility controls absent |
| D3 | Reputation from verifiable work | PARTIAL | MEDIUM | Authority-recorded node performance (`x/nodecapital`) | No user reputation derivation/audit; sybil weighting unimplemented |
| E1 | Task lifecycle state machine | PARTIAL | MEDIUM | Verification tasks + economics service tasks with state guards | Claim/cancel/expire-complete semantics differ per system; no unified board |
| E2 | Task categories | PARTIAL | MEDIUM | Free-form `task_type`/`kind` strings | Structured categories (PER testing, bug/security/agent/reliability/dev) absent |
| E3 | Task integrity | PARTIAL | MEDIUM | Evidence-linked completion; duplicate rejection unit-tested | Abuse reporting, spam controls, unified dispute UX absent |
| F1 | Genesis badges (6 named badges) | FAIL | MEDIUM | Grep: no badge code anywhere in repo | Entire badge system (eligibility, issuance, revocation) |
| F2 | Goodness Points safety rules | PASS | — | `x/economics` award-only; no transfer/redeem/convert messages exist | — |
| G1 | Economic integrity (budget/acceptance/provider gating) | PARTIAL | HIGH | `x/economics` + `x/settlement` gating, unit-tested | No real customer/payer/provider; funding evidence is a hash, not verified funds |
| H1 | Agent authorization protocol | PASS | — | `x/agent`: scope, limits, expiry, revocation, approvals, subset re-delegation, audit; tests | AI agent runtime itself (outside chain scope) |
| I1 | Security & privacy baseline | PARTIAL | HIGH | Input validation; pinned deps; no secrets in source; hashes-only on-chain | No security audit, no vuln-scanning CI, no monitoring, rate limiting minimal |
| J1 | User experience (app onboarding, tasks, profile) | FAIL | HIGH | No web/mobile/explorer UI in repo | Entire user application |
| K1 | Developer experience (docs, localnet, SDKs, examples) | PARTIAL | MEDIUM | Docs + working localnet + scripts | `sdk/` and `examples/` directories do not exist |

Counts: PASS 6 (A1, A2, B4, C1, F2, H1) · PARTIAL 14 · FAIL 3 (B1, F1, J1) ·
BLOCKED 1 (B3). Total 24.
