# POKD Whitepaper 1.0

**Beyond tokens. Toward a programmable global economy.**

Version: 1.0 (draft for founder review) · Status: pre-mainnet, devnet only
Consensus stack: Cosmos SDK v0.55.2 · CometBFT v0.40.1

> **Status note.** POKD is pre-alpha software. Nothing in this document is an
> audit, a legal opinion, or a promise of financial return. Sections label
> capabilities as *implemented*, *in development*, *planned*, *experimental* or
> *research required*. Only implemented items have running code in the repository.

---

## 1. Abstract

POKD is an open programmable economic infrastructure network. Its core design
direction is **PER (Programmable Economic Rights)**: a protocol for
representing economic rights as canonical, content-addressed objects whose
issuance, lifecycle, delegation and settlement are verifiable by independent
clients. POKD runs as a sovereign Layer 1 on Cosmos SDK and CometBFT without a
speculative native token. Validator authority is assigned explicitly, mobile
devices perform auxiliary verification rather than consensus, and every payment
claim must trace to a funded budget, accepted work and an externally confirmed
settlement. This paper describes the architecture as implemented, separates it
from what is planned or experimental, and states the unresolved research and
legal questions.

## 2. Introduction

Economic coordination today is split between legal contracts (expressive but
opaque to software), payment rails (settle value but carry little context), and
blockchains (verifiable state but often reduced to fungible token balances).
POKD explores a third representation: a *right* with an issuer, a holder, an
entitlement, evidence, conditions and a settlement path, represented so that
independent software can verify it without trusting the issuer's web
application.

POKD targets participants that existing systems serve poorly: individual
contributors, mobile devices, home and edge infrastructure operators, AI agents
acting for human principals, and small organizations that need auditable
economic workflows without adopting a speculative asset.

The project is open source and specification-first: changes begin as OpenSpec
proposals, then architecture, then implementation, with security analysis
throughout.

## 3. Problems and Motivation

1. **Opaque economic records.** Entitlements live in private databases; users
   cannot independently verify what they hold.
2. **Speculative incentives.** Many "participation" systems pay early users from
   later users' funds or token issuance. This is fragile and often fraudulent.
3. **Access barriers.** Requiring users to buy a token excludes ordinary people
   and shifts value to speculators.
4. **Unverified contribution.** Points systems count activity, not verified work.
5. **Mobile participation is usually fake.** Apps claim "mining" or "nodes" on
   phones; phones are churn-prone and cannot safely run BFT consensus.
6. **Agent participation lacks authority models.** An API key is not a
   delegation of economic authority.
7. **Payment claims without funding.** Smart-contract systems can emit
   unlimited unbacked promises.
8. **Legal blind spots.** Technical records are frequently mistaken for legal
   instruments.

POKD's answer is structural: verifiable rights, funded claims, explicit
authority, auxiliary mobile verification, and legal boundaries encoded as gates
rather than disclaimers.

## 4. POKD Vision and Design Principles

- **No speculative native token.** No mining, staking or inflationary token.
  The internal `upokd` accounting unit is non-transferable between users.
- **Real demand before rewards.** No cash claim without a funded budget and
  accepted work.
- **Verification before reputation.** Contribution Proof precedes credentials.
- **Contract-backed rights before tradable assets.**
- **Honest decentralization.** Early validators are permissioned by governance;
  the network states this rather than overclaiming.
- **Mobile verifies, never votes.** Consensus power cannot be bought by app
  installs, referrals, points or device counts.
- **Data minimization.** Personal and financial data stay off-chain.
- **Legal boundaries are architecture.** Regulated rights are gated by issuer
  authorization and jurisdiction metadata, never by renaming.

## 5. Programmable Economic Rights (PER)

PER represents an economic relationship as a *rights object* plus lifecycle
state. A right may express a service payment claim, a project participation
right, a governance permission, a credential, or a market-eligible instrument
where legally permitted.

PER is not a fungible token standard. Each right is a distinct object with its
own issuer, holder, conditions and history. Divisible economic interests are
represented as multiple distinct rights under a project, never as an
undifferentiated balance.

PER is also **not globally novel as a concept**: verifiable credentials,
tokenized securities, account abstraction and traditional rights-management
systems overlap with parts of it. POKD's contribution is the specific
combination of canonical encoding, on-chain commitment registry, lifecycle
enforcement, evidence linkage, mobile attestations and settlement gating, as an
open protocol independent of the chain implementation. No patent claims are
made.

## 6. PER Rights Object Architecture

A rights definition is a canonical document (deterministic CBOR, RFC 8949
§4.2.1) containing issuer, holder reference, category, profile, permissions,
conditions, validity window, transfer/delegation/revocation policies,
jurisdiction, legal document commitment, settlement requirements and optional
schema-2.0 fields (classification, project id, entitlement type, policies,
funding source, payment formula hash, dispute resolution, metadata commitment).

```text
RightsDefinition
 ├── header: protocol per/1 · schema_version 2.0 (optional)
 ├── parties: issuer DID · holder {did|commitment|predicate}
 ├── economics: category · profile · classification PER-N/S/P/G/M
 ├── constraints: conditions · permissions · approvals · validity window
 ├── policies: transferability · delegation · revocation · exercise policy
 ├── legal: jurisdiction · legal classification · legal document hash
 ├── money: funding source · payment formula hash · settlement requirements
 └── evidence: []evidence refs · metadata commitment · extensions
```

`rights_id = SHA-256("per/rights/v1" ‖ canonical_cbor(definition))`, rendered as
`per:right:<multibase-base32>`. Because all schema-2.0 fields are `omitempty`,
definitions written by earlier clients encode byte-identically and keep their
ids (verified by hash-stability tests).

The chain stores only the id, index metadata (issuer, holder reference,
category, profile, jurisdiction country), lifecycle state, sequence number and
hashes. Definitions and legal documents remain off-chain and are presented
whenever an action needs them; the chain re-encodes and re-hashes to verify.

**Implemented:** canonical encoding, id derivation, validation, classification
rules, composition safety, registry and lifecycle messages.

## 7. Rights Lifecycle and State Machine

```text
Draft ──authorize──► Authorized ──issue──► Issued ──activate──► Active
Active ──exercise──► Exercised ──approve──► Approved
Approved ──request_settlement──► SettlementPending ──settle──► Settled
any non-terminal ──expire/revoke──► Expired / Revoked
Issued/Active/… ──suspend──► Suspended ──resume──► previous
Active ──dispute──► Disputed ──resolve──► Approved | Rejected | Revoked
```

Transitions are a closed table in the chain-independent `per/lifecycle`
package. On-chain messages additionally enforce actor permissions, expiry,
`action_seq` monotonicity (replay protection), approval quorums and
settlement confirmation. Terminal states are Settled, Expired, Revoked and
Rejected.

**Implemented messages:** issue, activate, exercise, approve, revoke, compose,
transfer, delegate, revoke-delegation, suspend, resume, settle.
**Implemented queries:** by rights id, composition, delegation, holder.

## 8. Evidence-to-Rights Mechanism

```text
work ──► attestation (signed) ──► cross-check/quorum ──► PoMV record
   └────► Contribution Proof (DID, evidence hash, task, epoch)
              └──► badge / reputation / eligibility (authority-recorded)
                        └──► PER issuance (issuer-authorized, category-gated)
                                  └──► service reward right (budget-backed)
                                            └──► settlement (provider-confirmed)
```

Evidence is content-addressed. A bare success flag never completes a task: the
mobile protocol verifies Ed25519 signatures over canonical bytes, and service
tasks require an existing contribution proof for the operator. Badges require at
least one proof. Eligibility evaluations compare proof counts against a
committed criteria hash and create no payment right by themselves.

## 9. Contract-to-Settlement Architecture

```text
Customer ──contract (off-chain)──► Provider ──payment──► Payee
    │                                   ▲ provider-signed confirmation
    ▼                                   │
Order ──► Budget ──► Task ──► Proof ──► Acceptance
    └──► Revenue Record ──► PER Right ──► External Settlement ──► Settled
```

Guarantees enforced by code: a service task needs a registered funded budget; a
reward needs approval and remaining budget; revenue is marked settled only when
its linked settlement is provider-confirmed; settlement transitions are
single-use. **Off-chain assumptions:** the customer, provider and payee are real
counterparties; documents are truthful; providers actually move money.

POKD does not custody customer funds. Settlement adapters support any provider:
EVM receipt verification over public JSON-RPC, generic HMAC webhooks, or
authorized provider attestation.

## 10. POKD Sovereign Network

POKD is an application-specific Cosmos SDK chain. Ten custom modules
(`authority`, `identity`, `rights`, `verification`, `sponsorship`, `settlement`,
`economics`, `agent`, `governance`, `nodecapital`) plus SDK `auth`, `bank`,
`consensus` and `feegrant` compose the application.

```text
┌──────────────── POKD L1 (Cosmos SDK + CometBFT) ────────────────┐
│ authority │ identity │ rights │ verification │ sponsorship     │
│ settlement │ economics │ agent │ governance │ nodecapital      │
└───────────────▲───────────────────────▲─────────────────────────┘
                │ gRPC/RPC              │ events
        mobile gateway / SDKs      indexers, explorer, services
                ▲
        Android verifier (source complete; device test blocked)
```

The chain has no staking, minting or distribution modules; validator power
comes only from `x/authority`.

## 11. Consensus and Validator Architecture

CometBFT provides BFT finality. `x/authority` stores validator records
(operator DID, consensus key, explicit power, status) and emits validator
updates at EndBlock. Power is capped per operator (default 30%, strictly below
one third) and changes require signed authority messages; removals send
power-zero updates. Equivocation evidence handling inside `x/authority` remains
future work.

Safety holds with less than one third Byzantine voting power; liveness with
less than two thirds under eventual synchrony. Tokenless consensus has **no
economic slashing**: security rests on permissioned admission, power caps,
transparency and organizational accountability. This is a documented
limitation, not a claim of economic security.

## 12. Mobile Verification Layer and Experimental PoMV

Mobile devices are capability-based verifiers: participation, verification and
committee tasks. They never receive consensus power. Tasks carry a committed
input hash, deadline, assignment set and quorum. Attestations are Ed25519
signatures over a frozen canonical byte format with cross-language test
vectors. Quorum-matching results create PoMV records; conflicts create disputes;
the authority resolves them.

**PoMV is experimental.** It proves that a signed result was corroborated for a
chain-committed task. It does **not** prove personhood, device honesty or that a
computation ran on-device. Committee randomness currently derives from a
validator-influenceable block-hash seed; a beacon or VRF is research required.
Android client sources exist and the APK builds, but no device/emulator
end-to-end evidence exists in this environment.

## 13. Human and Infrastructure Participation

Four node types with distinct economics: mobile (phone), home (PC/home server),
validator (professional consensus), edge (GPU/storage/bandwidth). A Home Node
operator daemon (`node/home`) registers the machine on-chain, exposes health and
Prometheus metrics, and refuses to touch a node owned by another operator.
Participants are identified by DIDs; controllers are registered in
`x/identity`. No node type earns automatic rewards.

## 14. Agent Economy

AI agents act through principal-bound delegation records: scoped operations,
counterparty allowlists, per-transaction and per-epoch amount limits, operation
counts, expiry, revocation, approval thresholds and single-use approvals.
Sub-delegation is subset-only and off by default. Every executed action creates
an audit record. An API key alone grants no authority.

**Implemented:** the authorization protocol in `x/agent`.
**Outside scope:** the agent runtime/model itself.

## 15. Genesis Contribution Economy

Participants register an identity, run verification tasks, submit signed
attestations, accumulate Contribution Proofs, receive badges (Genesis Pioneer,
Mobile Verifier, PER Explorer, Agent Operator, Security Guardian, Network
Builder) and authority-evaluated eligibility. Goodness Points are recognition
only: no transfer, withdrawal, redemption or conversion message exists.
Eligibility can open applications, but compensation still requires a funded
budget, accepted work and settlement. Early joining creates no automatic
financial right.

## 16. Node Capital Economy

Projects disclose equipment, budget, use of funds, capacity, customer evidence,
costs, risks and exit terms as hashes; support intents are non-custodial and
types C/D (revenue share/financing) require a legal review hash. Service orders
bind customers to nodes and funded budgets; revenue records book gross, cost,
tax, reserve and distributable profit with a zero floor and contractual shares.
Performance metrics are authority-recorded and never change consensus power.
No fixed APR, guaranteed return or referral-funded payout exists.

## 17. Goodness Points and Contribution Proof

| Record | Transferable | Redeemable | Financial | Consensus power |
| --- | --- | --- | --- | --- |
| Goodness Points | No | No | No | No |
| Contribution Proof | No | No | No (evidence) | No |
| Service Reward Right (PER-S) | Per contract | Via settlement only | Yes (funded claim) | No |
| Project Right (PER-P) | Restricted | Per agreement | Potentially regulated | No |
| Market-Eligible (PER-M) | Disabled by code | Disabled | Regulated | No |

## 18. Plural Governance

Bodies (protocol, security, developer ecosystem, issuer, community, oversight)
hold scoped mandates with quorum/threshold voting, conflict-of-interest
disclosures, public proposals and timelocked execution into `x/authority`.
Emergency powers are security-committee-only, expire automatically, and are
reviewed by oversight. No voting weight comes from tokens, Goodness Points,
referrals or account counts. Early governance is operated by a small known set
of organizations; decentralization is measured, not claimed.

## 19. Economic Integrity and Anti-Ponzi Design

Binding rules: no guaranteed APR or fixed returns; no referral-based financial
rewards; no rewards funded by later participants; no unfunded payment claims; no
fabricated revenue or circular related-party trading; no conversion of GP into
financial assets; no pre-distribution of unsettled revenue; no hidden
liabilities.

Enforcement is layered: budget and settlement gating in code; append-only
records; authority-recorded metrics; legal gates for gated support types;
governance suspension; independent audits and anomaly monitoring as process.
Residual risk remains: off-chain collusion and fake acceptance cannot be fully
prevented by consensus code.

## 20. Security and Threat Model

Trust boundaries: mobile → chain (untrusted devices), issuer → registry
(malicious issuers possible), adapter → chain (provider may lie), validator →
consensus (BFT thresholds), governance → authority (capture risk).

Documented threats include validator collusion (safety violation at ≥1/3),
mobile sybil farms, modified clients, key theft, replay, PER forgery and
privilege escalation, settlement fraud, agent prompt injection and credential
theft, governance capture and supply-chain compromise. Each mitigation is paired
with residual risk.

Security status: no independent audit has been performed. A previously reported
live-query regression (empty feegrant IAVL store) was diagnosed and fixed with a
documented genesis marker; PER and governance live flows pass again on the local
devnet.

## 21. Open Protocol and Developer Ecosystem

Repository assets: chain modules and app, `per/` library, Go and TypeScript SDKs,
a static devnet explorer, Android verifier sources, mobile gateway, reference
mobile client, Home Node daemon, settlement adapter interface, proto toolchain
and specification sets under `docs/`.

**License status:** no LICENSE file is present; no license has been granted yet.
The project does not change licensing without founder decision. Public
specifications and third-party PER implementations are a stated goal; SDKs and
examples beyond those listed are planned.

## 22. Roadmap

See [POKD_ROADMAP.md](POKD_ROADMAP.md). Summary: M0–M2 and M5 core are
implemented on devnet; mobile client device verification, public testnet,
regulated market activation and real commercial validation are not complete.

## 23. Limitations and Unresolved Research Questions

1. Tokenless BFT lacks economic security; validator sets are small and
   permissioned.
2. Mobile sybil resistance is unsolved without identity anchors; PoMV proves
   corroborated work only.
3. Committee randomness is biasable; VRF/beacon design is research.
4. The empty-store IAVL workaround is a compatibility patch pending an upstream
   fix.
5. No independent security audit; no public testnet; no real customer revenue.
6. Android end-to-end evidence is blocked by missing device/hypervisor access.
7. Legal classification of project rights and revenue shares requires counsel
   per jurisdiction; on-chain records are not legal title.
8. Data availability sampling on mobile remains research.

## 24. Conclusion

POKD demonstrates a coherent, running tokenless L1 where economic rights are
canonical, verifiable objects, where payment claims are funded and settled
externally, and where mobile and agent participation is real but bounded. The
protocol's value depends on independent review, real customer demand and legal
clarity. It does not depend on speculative issuance. The project publishes its
limitations alongside its capabilities so that researchers, developers and
institutions can evaluate it honestly.

---

*References: Cosmos SDK v0.55 documentation (docs.cosmos.network), CometBFT
v0.40 documentation, W3C DID Core and Verifiable Credentials Data Model, RFC
8949 (CBOR), RFC 8032 (Ed25519). Internal documents: PER_SPEC.md,
CONSENSUS_SPEC.md, MOBILE_VERIFICATION_SPEC.md, NODE_ECONOMICS.md,
GOVERNANCE_SPEC.md, THREAT_MODEL.md, NODE_CAPITAL_ECONOMY.md.*
