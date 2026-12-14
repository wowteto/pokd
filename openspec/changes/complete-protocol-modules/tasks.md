# Tasks: complete-protocol-modules

## 1. Sponsorship + feegrant

- [x] 1.1 Wire x/feegrant keeper/module/ante handler
- [x] 1.2 Sponsor registry with budget and epoch quota
- [x] 1.3 Grant real feegrant allowances; revoke allowances on sponsor revocation
- [x] 1.4 Unit tests (registration, grant, quota, epoch reset, revocation)

## 2. Settlement

- [x] 2.1 Provider registry and status management
- [x] 2.2 Settlement requests, provider confirmation/failure, disputes, reconciliation
- [x] 2.3 Unit tests (authorization, confirmation-only settlement, reconcile rules)

## 3. Economics

- [x] 3.1 Funded budgets with evidence hashes and remaining-balance enforcement
- [x] 3.2 Goodness Points (award only; no transfer/redemption path)
- [x] 3.3 Contribution proofs, service tasks, evaluation
- [x] 3.4 Service reward issuance and settlement-gated finalization
- [x] 3.5 Unit tests (unfunded, pre-approval, unsettled, rejected evaluation)

## 4. Agent authorization

- [x] 4.1 Agents and principals
- [x] 4.2 Scoped delegations with amount/op limits and expiry
- [x] 4.3 Approval requests/decisions and single-use consumption
- [x] 4.4 Subset-only re-delegation
- [x] 4.5 Audit records; unit tests for scope, limits, approvals, revocation, epochs

## 5. Governance

- [x] 5.1 Bodies, members, conflict disclosures
- [x] 5.2 Proposals, votes, quorum/threshold tally in EndBlock
- [x] 5.3 Timelocked execution into x/authority
- [x] 5.4 Emergency powers with sunset and oversight ratification
- [x] 5.5 Unit tests (lifecycle, quorum rejection, emergency, management)
- [x] 5.6 Live devnet end-to-end test (`localnet.ps1 -Action gov-test`)

## 6. App, docs, regression

- [x] 6.1 App wiring, genesis/export orders, localnet parameters
- [x] 6.2 Full `go test ./...` and localnet regression suite
- [x] 6.3 Documentation updates (README, chain README, ROADMAP, CHANGELOG, specs)
