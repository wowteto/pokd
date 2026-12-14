# POKD Roadmap

Milestones are gates, not dates. A milestone closes only when its acceptance criteria
are demonstrated with executed tests or a running network, not with documentation alone.

| # | Milestone | Status | Acceptance |
| --- | --- | --- | --- |
| 0 | Repository & architecture audit | **In progress** | Architecture assessment, OpenSpec change, ADRs, threat model, implementation plan approved |
| 1 | Minimal sovereign devnet | **Done (devnet)** | A developer starts a local multi-validator network and verifies block production **without buying or staking a native token** |
| 2 | PER Core | **Done (core)** | An independent client verifies an issued right and its lifecycle without trusting the issuer's web app |
| 3 | Mobile verification MVP | **Blocked (Android)** | A real Android device independently verifies a defined proof and produces a verifiable signed result |
| 4 | Mobile verification committees | **Protocol done** | Committee protocol passes documented adversarial tests; remains auxiliary |
| 5 | Node economics & agent authorization | **Done (core)** | A funded service task is assigned, verified, approved and reconciled without a speculative token |
| 6 | Public testnet | **In progress (local)** | Independent participants operate the network without a single developer machine or private database |

## Milestone 0 (current) deliverables

- [x] Environment and repository inspection
- [x] Upstream version verification (Cosmos SDK v0.55.2, CometBFT v0.40.1, OpenSpec 2.x)
- [x] ARCHITECTURE.md, CONSENSUS_SPEC.md, PER_SPEC.md, MOBILE_VERIFICATION_SPEC.md,
      NODE_ECONOMICS.md, GOVERNANCE_SPEC.md, API_SPEC.md, DATA_MODEL.md
- [x] SECURITY.md, THREAT_MODEL.md
- [x] ADR-0001 … ADR-0006
- [x] OpenSpec change `bootstrap-pokd` (proposal, design, tasks, spec deltas)
- [ ] Toolchain installed and `openspec validate` executed
- [ ] Architecture review sign-off before Milestone 1

## Milestone 1 (completed 2026-12-13)

1. ✅ Toolchain: Go 1.27.4, Git 2.56.1, Node 26.15.0, OpenSpec 2.4.0.
2. ✅ `chain/` scaffolded on Cosmos SDK v0.55.2 / CometBFT v0.40.1, no staking.
3. ✅ `x/authority` with genesis validator set, power cap, export, unit tests.
4. ✅ 4-validator localnet genesis, tokenless.
5. ✅ Block production verified (`height ≥ 5`, 4 validators, power 1 each).
6. ✅ `scripts/localnet.ps1 -Action test` integration test passed.

Milestone 2 core delivered: the chain-independent `per/` library (canonical CBOR,
content ids, lifecycle, composition safety), `x/identity` (genesis issuer registry,
controllers), `x/rights` (issue/activate/exercise/approve/revoke/compose + query),
unit tests, and a live end-to-end flow (`localnet.ps1 -Action per-test`:
issue → activate → exercise → approved). Remaining M2 follow-ups: runtime issuer
registration, commitment-holder exercise, settlement (M5).

Mobile verification chain-side protocol delivered: verifier registration with
Ed25519 proof of possession, deterministic assignment, canonical signed
attestations (with cross-language vectors), quorum tally, PoMV records, disputes,
queries and unit tests.

Protocol modules completed: `x/feegrant` + `x/sponsorship` (real fee allowances
with budget/quota accounting), `x/settlement` (provider-confirmed external
settlement, no custody), `x/economics` (funded budgets, Goodness Points as
recognition only, contribution proofs, service tasks, settlement-gated rewards),
`x/agent` (scoped delegations, limits, approval thresholds, audit), and
`x/governance` (bodies, disclosed members, quorum/threshold tally, timelocks,
emergency powers with sunset). All have unit tests; governance has a live-network
end-to-end test.

Milestone 3 (Android client) is **blocked in the current environment**: no JDK,
Android SDK, emulator, Rust toolchain or physical device is available, and
acceptance requires a real Android device. Writing unbuildable, untestable mobile
code would violate the project's honesty rules. Required to proceed: JDK 17+,
Android SDK + build-tools, Rust stable + Android NDK, and a test device/emulator.

Explicitly still out of scope: IBC, EVM, mainnet, token of any kind.

## Node Capital Economy track

| Stage | Status | Gate |
| --- | --- | --- |
| NC-M0 Design & audit | **Done** | OpenSpec `node-capital-economy`, 10 spec documents, threat model |
| NC-M1 Local devnet MVP | **Done (devnet)** | `x/nodecapital` + settlement adapter + tests; virtual budgets only |
| NC-M2 Real-service MVP | Not started | One real buyer, real order, external settlement |
| NC-M3 Operator marketplace | Not started | Home/validator/edge onboarding, quality matching |
| NC-M4 Reviewed capital pilots | Not started | Per-jurisdiction legal review; type B before C/D |

See [NODE_CAPITAL_ROADMAP.md](NODE_CAPITAL_ROADMAP.md).
