# PER Economy Acceptance Tests (3.0)

Each test: preconditions → steps → expected → actual evidence. Status values:
PASS / PARTIAL / FAIL / BLOCKED. Unit-level evidence is in `go test` suites;
live-network evidence requires the B-02 regression fix (see audit blockers).

| ID | Criterion | Preconditions | Steps | Expected | Actual / Evidence | Status |
| --- | --- | --- | --- | --- | --- | --- |
| T3-01 | Genesis contribution → verifiable proof | Verifier registered | Submit signed attestation via task | PoMV record created | `x/verification` keeper tests (quorum, signature) | PASS (unit) |
| T3-02 | Credential under eligibility rules | Subject has proofs | Award badge (authority) | Badge active; without proofs rejected | `x/economics` TestBadgesAndReputation | PASS (unit) |
| T3-03 | Project registration with disclosure | Operator DID controls signer | Publish project full hashes | Published; missing hash rejected | `x/nodecapital` TestProjectDisclosureAndLegalGate | PASS (unit) |
| T3-04 | Project publishes budget + agreement | Project published | Intents recorded A/B | Intent stored, no custody | TestSupportIntentGates | PASS (unit) |
| T3-05 | Service task → conditional payment claim | Funded budget | Define→accept→proof→complete→evaluate→issue reward | Reward issued only after approval; budget spent | `x/economics` TestFundedServiceTaskFlow | PASS (unit) |
| T3-06 | Accepted task → settlement workflow | Reward issued | Link settlement, provider confirms, mark settled | Settled only after confirmation | TestSettlementConfirmationRequired | PASS (unit) |
| T3-07 | Project right enforces transfer policy | Transferable right ACTIVE | Transfer by holder; non-transferable attempts | Allowed per policy; blocked otherwise | `x/rights` TestTransferRight / TestTransferBlockedForNonTransferable | PASS (unit) |
| T3-08 | Unauthorized transfer fails | Stranger signer | Transfer attempt | Rejected | TestTransferRight (stranger case) | PASS (unit) |
| T3-09 | Double exercise fails | Right exercised | Exercise again | State machine rejects | `x/rights` lifecycle + exercise tests | PASS (unit) |
| T3-10 | Double settlement fails | Right settled | Settle again / duplicate settlement | Rejected (terminal + seq) | `x/rights` settle test + `x/settlement` tests | PASS (unit) |
| T3-11 | Portfolio inspection | Holder has records | RightsByHolder + rewards/badges queries | Records returned; no fabricated net worth | Queries implemented; UI inspection via explorer/SDK pending | PARTIAL |
| T3-12 | No fabricated valuation | Any portfolio view | Inspect fields | Face/claim/received separated; no oracle price | Docs + record fields; no valuation engine claim | PARTIAL |
| T3-13 | System cannot create unbacked claims | No budget | Define task/issue reward without funding | Rejected | TestUnfundedTaskRejected | PASS (unit) |
| T3-14 | Marketplace disabled for PER-M | PER-M definition | Transfer attempt | Rejected (policy gate) | Code gate in TransferRight (unit-tested via non-transferable + classification validation) | PARTIAL (gate implemented; dedicated live test pending B-02 fix) |
| T3-15 | Existing functions remain operational | Devnet | localnet test + per-test + gov-test | Blocks + flows pass | localnet PASS; per/gov live currently failing (audit B-02) | PARTIAL |

Commands: `go test ./...` in `chain/`, `per/`, `services/settlement-adapters/`;
`powershell -File scripts/localnet.ps1 -Action test|per-test|gov-test`.
