# Threat Model

Version: draft 0.1 (Milestone 0). Each threat lists preconditions, impact, detection,
mitigation, residual risk, and the test that must exist before the associated
module is considered complete. "Residual risk" is what remains after mitigation —
it is never zero.

## A. Consensus

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| C1 | Validator equivocation | One validator key | Short fork, confusion | Duplicate-vote evidence | BFT threshold, evidence on-chain, jail, governance removal | Conflicting blocks possible if <1/3 collude | Integration test producing duplicate-vote evidence |
| C2 | Collusion ≥1/3 power | Control of validators | **Safety violation** (two finalized blocks) | Light-client fork detection, monitoring | Power caps, independent operators, oversight, legal agreements | Fundamental BFT limit; high | Simulation of colluding set; monitoring alarm must fire |
| C3 | Network partition | Network failure | Liveness halt | Missing blocks | Geographic distribution, monitoring, recovery runbook | Halt until partition heals | Chaos test with two partitions |
| C4 | Governance capture | Stake in bodies | Malicious validator set / upgrade | Proposal monitoring, COI reports | Multi-body approval, timelock, oversight, disclosure | Medium | Governance simulation with captured body; veto must hold |
| C5 | Malicious upgrade | Compromised build | Arbitrary state change | Reproducible build mismatch, checksums | Reproducible builds, signed releases, review, timelock | Supply chain | Reproduce release binary and compare hashes |
| C6 | Long-range / weak-subjectivity attack | Light client accepts old header | Fake chain to mobile | Checkpoint mismatch | Trusting period, checkpoints, explicit UX | Client may trust stale header | Light-client test with conflicting old header |
| C7 | Validator key compromise | Stolen key | Double-sign, downtime | Evidence, monitoring | HSM, rotation, jail | Until detection | Key-rotation integration test |
| C8 | P2P DoS on validator | Network access | Availability | Metrics | Sentry architecture, rate limits | Availability | Load test |

## B. Mobile

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| M1 | Emulator farm sybil | Many fake keys | Skewed PoMV, bad quorums | Attestation class, behavior clustering, disagreement | Layered sybil resistance, task duplication, rate limits, eligibility policies | High without identity anchor | Sybil simulation with N emulated verifiers |
| M2 | Modified client returns fake results | Rooted device | Wrong verification | Cross-check with independent verifiers, hidden challenge tasks | k-of-n quorum, disputes, reproducible builds | Colluding quorum of assigned verifiers | Harness with a lying client; quorum must reject |
| M3 | Mobile key theft | Malware / device access | Forged attestations | Anomalous submission patterns | Keystore/Secure Enclave, biometric gate, rotation, revocation, rate limits | Malware with keystore access | Key-revocation test |
| M4 | Malicious proof server | Controls RPC | Client verifies wrong data | Local proof verification | Client never trusts server; verifies against header | Client bug | Malicious-server integration test |
| M5 | Task withholding / eclipse | Network manipulation | Missed tasks | Client-side peer diversity metrics | Multiple endpoints, deadlines, retries, no liveness assumption | Missed work (no penalty) | Offline/reconnect test |
| M6 | Availability faking | Claiming work while offline | Inflated contribution | Height-based deadlines, timing analysis | No uptime rewards, deadline enforcement | Hard to prove fully | Deadline enforcement test |
| M7 | Attestation replay | Reuse on another chain/epoch | Duplicate credit | Domain separation | `chain_id`, `task_id`, nonce, unique key | — | Replay test must fail |
| M8 | Privacy leakage | Attestations linkable | Verifier deanonymization | Privacy review | Aggregation, coarse claims, delayed publication | Metadata leakage | Linkability analysis |
| M9 | Committee collusion | Control of assigned set | False PoMV | Independent assignment, audit sampling | Advisory-only role, disputes, penalties | Advisory layer can be wrong | Adversarial committee simulation |

## C. PER

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | Unauthorized issuance | Fake issuer key | Fake rights | Issuer registry checks | Issuer authorization, signatures, profile gates | Compromised issuer key | Reject unknown issuer |
| P2 | Double exercise | Replay/concurrency | Duplicate claim | State audit | Unique exercise id, state machine, obligation hash | Bug in transition logic | Concurrent exercise test |
| P3 | Rights forgery | Mutate definition | Same id for different rights | Content addressing | Canonical CBOR + hash | Canonicalization bug | Property-based mutation test |
| P4 | Cross-chain replay | Reuse signed action | Duplicate effect | Chain-id mismatch | Bind `chain_id`, `rights_id`, `action_seq`, expiry | — | Replay test on second chain |
| P5 | Circular composition | Crafted graph | Infinite loops / privilege | Graph validation | Cycle detection, depth cap | Complexity DoS | Fuzz composition graphs |
| P6 | Privilege escalation | Compose rights | More permissions than components | Invariant checks | Permission intersection, profile = most restrictive | Subtle rule bug | Property-based composition test |
| P7 | Invalid delegation | Expanded scope | Unauthorized action | Delegation validation | Scope intersection, expiry, revocation, non-transitive default | Chain bug | Delegation abuse tests |
| P8 | Unauthorized revocation | Wrong signer | Rights destroyed | Policy check at height | Revocation policy evaluation, approvals | Issuer key compromise | Revocation authorization tests |
| P9 | Settlement fraud | Forged callback | Marked settled without payment | Reconciliation | Authenticated provider callback, evidence, manual dispute | Provider compromise | Forged callback test |
| P10 | Regulated gate bypass | Smuggle regulated content | Illegal issuance | Profile validation | Module gate, issuer allowlist, most-restrictive profile | Legal misclassification | Bypass attempts must fail |

## D. AI agents

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | Prompt injection at app boundary | Agent reads untrusted content | Unauthorized action | Anomaly monitoring | Scoped permissions, spending/operation limits, counterparty allowlists, human approval thresholds | Model may still be fooled within scope | Red-team prompt injection suite |
| A2 | Stolen agent credentials | Key theft | Impersonation | Audit trail anomalies | Short expiry, revocation, device binding, rate limits | Until revocation | Credential revocation test |
| A3 | Delegation abuse | Agent re-delegates | Escalation | Delegation graph audit | Non-transitive default, scope intersection, expiry | Policy bug | Re-delegation must fail |
| A4 | Spending limit bypass | Rounding / multi-path | Overspend | Accounting reconciliation | Atomic accounting, per-epoch limits, invariant tests | Implementation bug | Property-based accounting test |
| A5 | Unauthorized counterparty | Open allowlist | Funds/rights to attacker | Counterparty monitoring | Allowlists, approval thresholds | Social engineering | Counterparty restriction test |

## E. Infrastructure

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| I1 | API abuse / DDoS | Network access | Outage | Metrics, alerts | Rate limits, quotas, timeouts, CDN/WAF | Availability | Load test |
| I2 | Supply-chain compromise | Malicious dependency | Arbitrary code | SBOM, diff review, reproducibility | Pinned deps, lockfiles, signed releases, review | Ecosystem-wide risk | Dependency audit in CI |
| I3 | Dependency vulnerability | Known CVE | Varies | Advisory feeds | Upgrade cadence, coordinated patches | Unknown zero-days | `govulncheck`/`cargo audit` |
| I4 | Insider attack | Maintainer access | Backdoor / data theft | Audit logs, review | Least privilege, separation of duties, release signing | Trust in people | Two-person release test |
| I5 | Governance capture | Body control | Protocol changes | Public monitoring | Multi-body checks, timelocks, oversight | Medium | Governance simulation |
| I6 | Off-chain data breach | Service compromise | Privacy harm | Monitoring | Encryption, least privilege, retention limits | Provider compromise | Access-control tests |
| I7 | RPC poisoning / eclipse | Mobile network | Wrong verification | Checkpoint mismatch | Multiple peers, header verification, checkpoints | Hard on mobile networks | Eclipse simulation |

## F. Node capital

| ID | Attack | Preconditions | Impact | Detection | Mitigation | Residual risk | Test |
| --- | --- | --- | --- | --- | --- | --- | --- |
| NC1 | Fake node/project | Operator registers node | Supporters fund a ghost | Missing customer proof, performance mismatch | Disclosure hashes, performance records, acceptance before revenue | Medium | Revenue requires accepted order |
| NC2 | Circular related-party trading | Colluding parties | Fake revenue/profit | Timing/volume anomalies | Traceability chain, monitoring, audits | Medium-high | Anomaly fixtures documented |
| NC3 | Double settlement | Replay/race | Double payout | Settlement id uniqueness | Deterministic ids, terminal state, single link | Low | Duplicate settlement test |
| NC4 | Provider key compromise | Stolen provider signer | Forged settlement | Reconciliation mismatch | Provider authorization, evidence hash, reconciliation | Medium | Stranger confirmation fails |
| NC5 | Yield/Ponzi marketing | Operator promises returns | Regulatory/fraud risk | Review, complaints | Anti-Ponzi rules, legal gates, no yield instrument in MVP | Medium | C/D without legal review rejected |
| NC6 | Sybil performance inflation | Fake nodes | Unfair matching | Dispute rates, attestation classes | Authority-recorded metrics, DID binding | High | Operator-signed metric update fails |

Full analysis: [NODE_CAPITAL_THREAT_MODEL.md](NODE_CAPITAL_THREAT_MODEL.md).

## Cross-cutting acceptance rule

A module is not complete until every threat row that names it has an executed
automated test or a documented manual procedure with evidence. Rows without tests
must be listed in the module's README as open risks.
