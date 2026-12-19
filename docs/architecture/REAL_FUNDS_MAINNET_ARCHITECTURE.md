# POKD PER — Real-Funds Mainnet Architecture (v1.0 design)

Version: 1.0 design · Status: **design directive, not a launch authorization**
· Companion docs: `MAINNET_LAUNCH_CHECKLIST.md` (gate states),
`AI_MULTI_MODEL_AUDIT_SYSTEM.md`, `GENESIS_PLAN.md`.

This document redesigns POKD so the network can carry **real economic
activity** without pretending that simulated rails are real money, and without
stopping the whole network because one regulated business line is not yet
licensed. It is an engineering + classification framework. **It is not legal
advice**; Section 6 must be reviewed by qualified counsel per launch
jurisdiction before any real-value mainnet.

Honesty constraints carried over from the activation directive:

- No fake audit: AI audits are labeled AI audits (Section 4).
- No fake humans: validator/operator/ceremony participation must be real
  people/organizations (Section 5).
- No hidden vulnerabilities: findings stay public in `docs/security/`.
- No checklist cosmetics: gate states change only with evidence.
- Real-funds features are not cancelled; they are sequenced by business line
  with compliant alternatives (Section 6–7).

## 1. Mainnet architecture (target)

```text
┌──────────────────────────── users / apps / charities ────────────────────────────┐
│ wallets (self-custody) · dApps · Android verifier (signs, never custodies)       │
└──────────────┬───────────────────────────────┬───────────────────┬───────────────┘
               │ EVM stablecoin transfers      │ PSP payments      │ PER actions
               ▼                               ▼                   ▼
┌─────────────────────┐            ┌──────────────────┐   ┌────────────────────────┐
│ External asset rail │            │ Licensed PSP /   │   │ POKD sovereign L1      │
│ (user wallets, EVM) │            │ bank partner     │   │ Cosmos SDK + CometBFT  │
└─────────┬───────────┘            └────────┬─────────┘   │ tokenless BFT (power   │
          │ receipt                         │ signed      │ assigned, 30% cap)     │
          └───────────────┬─────────────────┘             │ PER + settlement +     │
                          ▼                               │ economics records      │
                   Gateway relayer (verifies evidence,    │ ──────────────────────── │
                   submits confirmations; holds NO        │ upokd: non-transferable │
                   user funds, only a signing key whose   │ fee/accounting unit    │
                   authority is scoped to confirmations)  │ PER rights: transferable│
                                                          │ per definition policy  │
                                                          └────────────────────────┘
```

Key architectural facts (already true in code):

- **No custody anywhere in POKD.** The chain holds no user assets; `upokd` is a
  non-transferable internal accounting unit (bank send restriction blocks
  user-to-user transfers; module accounts exempt for fees). The gateway holds
  only a relayer signing key and forwards confirmations — it cannot move user
  funds (audit F-03 hardening: token auth, loopback/fail-closed bind).
- **Value moves on external rails** (EVM transfers, PSP payments). POKD
  records obligations, verifies payment evidence (exact amount, payee,
  provider, confirmation depth — F-02 fixes), and advances PER/reward state
  machines only on bound confirmations.
- **PER rights are the on-chain economic instrument**: created by authorized
  issuers, held by DIDs, transferable/delegable per definition policy
  (permission checks enforced, F-09), exercisable, composable, settleable.
  PER-M (market class) transfers follow the regulated `IssuerApproved` or `FreeWithPolicy`
  policies (regulated issuer active in `x/identity`).

## 2. Real funds flow architecture

Ingress (non-custodial):

1. User acquires settlement assets in their own wallet (EVM stablecoin) or via
   a licensed PSP on/off-ramp partner (partner owns KYC/AML/msb duties).
2. POKD never receives, holds, or can move those assets. There is no POKD
   escrow account and no bridge custody in v1.0 design. (A future bridged
   token would be a separate, separately audited system — not assumed here.)

Payment obligation → settlement (the core loop, all steps exist in code):

```text
PER exercise / service completion
  → economics reward issued (budget spent accounting, F-13 amount binding)
  → settlement record created (provider, amount, currency, payer/payee refs)
  → payer pays on external rail (EVM transfer to payee address OR PSP charge)
  → evidence returns:
       EVM: gateway VerifyPaymentExact (hash match, exact amount, recipient,
            receipt success, confirmation depth, chain-id pin)  [F-02]
       PSP: HMAC-signed webhook; gateway binds provider+amount+currency
            to the on-chain record                        [F-17iii]
  → provider-signed SubmitConfirmation (chain re-checks signer == provider)
  → settlement = settled → PER SettleRight / reward MarkSettled /
    revenue MarkSettled advance; single-use linkage enforced (F-13)
```

Sponsorship/fees: app sponsors fund `upokd` feegrant allowances (outstanding
capped against budget, F-11); users pay no speculative gas token. Sponsors may
fund allowances from real budgets recorded on-chain (budget evidence hashes).

Node/validator compensation (no emission, no Ponzi shape):

- Validators are **paid by counterparties, not by later participants**:
  service-contract budgets (economics), customer orders (nodecapital revenue
  shares recorded per BPS), and sponsorship programs funded by apps/foundations.
- There is no block reward, no inflation, no staking yield. Early participants
  cannot be paid from later participants' deposits because the protocol
  creates no such pool; every payout traces to a named external budget or a
  confirmed external payment.
- Validator *power* is governance-assigned under a hard 30% cap (not bought),
  so compensation cannot purchase consensus control.

Charity/ursal flows use the same rails: a charity DID issues PERs (donation
receipts/impact rights), donors settle via PSP/EVM, PER state is the public
audit trail. Fundraising solicitation law applies to the charity, not the
record-keeping layer (Section 6), but marketing must never imply POKD
custodies donations.

## 3. PER economic-rights enforcement

- Creation: issuer must control the issuer DID and hold an active issuer
  profile; definition is content-addressed (CBOR), validated for
  classification/profile/permissions consistency (incl. F-09b permission↔policy
  agreement).
- Allocation/exercise: holder (or active delegate) exercises; approval rules
  count distinct controller addresses (F-17i); state machine is sequential
  (`ActionSeq` strict-next — replay-safe).
- Contribution proof: PoMV-bound kinds require a real on-chain PoMV record
  for (task, verifier pubkey) whose verifier DID matches the claimant;
  proofs are single-use across tasks and orders (F-07). Manual proofs remain
  possible but are evaluator-gated downstream.
- Transfer/delegation: definition policy + explicit permission required;
  PER-M market class disabled by code gate pending counsel (L4).
- Settlement: `SettleRight` requires a `settled` settlement bound to the
  right (amount/currency/provider checked); disputes on settled records are
  impossible (F-01); disputed pending records can be restored by authority.
- Anti-farm: DID issuance is authority-gated (issuers/parties), budgets are
  named and evidence-backed, evaluator ≠ contributor is representable and
  enforceable by budget holders, rewards cannot exceed remaining budget.
  Residual sybil surface (many DIDs under one controller) is mitigated at the
  budget/evaluator layer, not by identity proofing — stated plainly.

## 4. Safety mechanisms for real funds (inventory + v1.0 additions)

Existing (in code today):

- Exact-amount/currency/provider/payee binding on every confirmation path.
- Provider suspension, sponsor revocation (allowances revoked), rights
  suspend/resume, governance emergency suspension (suspend/reduce-only,
  F-06), timelocked governance execution.
- Dispute paths that cannot wedge settled value (F-01/F-04 fixes).
- Power cap (30%), single-use proofs/settlements/approvals, outstanding
  sponsorship caps (F-11), consumed-EVM-tx registry (gateway).
- Disclosure channel (GitHub PVR), incident runbook, gosec/govulncheck CI gates.

Required additions before real-value mainnet (engineering backlog, Section 7):

1. **Global settlement pause** (authority param checked in create/confirm
   paths) + provider-level circuit breakers with per-provider value caps.
2. **Staged value limits**: per-settlement and per-day aggregate caps that
   ramp only after incident-free operation windows.
3. **Monitoring/alerting** on confirmation anomalies (amount mismatch spikes,
   dispute rates, webhook failure rates) feeding the runbook.
4. **Timelocked authority rotation** to the multisig ceremony address
   (governance timelock exists; ceremony in GENESIS_PLAN).
5. **Fund-flow reconciliation tooling**: exports joining settlement records
   to provider reports for finance/audit.

## 5. Independent validators & genesis

See `GENESIS_PLAN.md`. Summary: public recruitment with published criteria,
30% power cap, per-operator keys held by the operators themselves, genesis
assembled in a witnessed ceremony, public testnet first with the same
validator set, mainnet genesis only after Phase 1–3 gates in the checklist.

## 6. Legal risk & funds-business classification

Framework only — **not legal advice**. Classification must be confirmed by
counsel in each launch jurisdiction. The point of the table is to stop
treating unlike activities as one blob called "real funds".

| Business line | POKD role | Typical regulatory surface (varies by jurisdiction) | v1.0 posture |
|---|---|---|---|
| Non-custodial record-keeping & signature verification (PER registry, attestations) | Software protocol; no custody, no fund movement by POKD | Often outside money-transmission licensing *if* truly non-custodial; sanctions/export and consumer-protection duties can still apply to operators/front-ends; securities law can apply to *what is marketed*, not just who holds keys | **Launchable first**, with counsel review of marketing + front-end duties. Do not assume "non-custodial = unregulated". |
| User-to-user asset transfers on external rails (EVM stablecoin wallet→wallet) | POKD records evidence only | Transfer itself happens on the external rail under that rail's rules; POKD software publishing is generally not money transmission, but hosted wallets/interfaces can be | Non-custodial by design; no POKD-hosted wallet custody in v1.0. |
| Payment processing (PSP charges, webhook settlement) | POKD consumes signed webhooks; PSP moves money | Payment services / money transmission licensing sits with the PSP; POKD must contractually rely on a licensed partner and not hold client funds | **Partner-required.** Rail proven locally (`webhook-test`, `e2e-test`); live use only via licensed PSP. |
| Fiat on/off-ramp, exchange | Not performed by POKD | Exchange/MSB licensing, KYC/AML (travel rule etc.) on the operator | **Partner-required.** POKD does not exchange fiat. |
| Custody (holding keys/funds for users) | Not performed by POKD | Custodian/CASP licensing | **Excluded from v1.0.** Any future custody is a separate licensed entity decision. |
| PER-M marketplace (transferable investment-like rights trading) | Chain supports regulated `IssuerApproved` and `FreeWithPolicy` records & settlement evidence | Securities/commodities/token-offering and trading-venue rules may apply depending on rights offered and marketing | **Code-enabled (`IssuerApproved` / `FreeWithPolicy`).** Governed by regulated profile authorization in `x/identity`. |
| Charity fundraising flows | PER issuance/receipts by charity DIDs; donations settle via PSP/EVM rails | Charity solicitation & fiscal-sponsorship rules bind the charity/platform handling donations; watchdog/consumer rules on claims | Launchable with partner PSP + charity's own compliance; POKD provides the audit trail, never the donation account. |

Conservative launch sequencing: (1) non-custodial record-keeping + partner
rails, (2) add business lines only with their licenses/partners in place.
`upokd` remains non-transferable by design so the fee unit itself never becomes
an unbacked bearer asset.

## 7. Shortest executable path to a real-funds mainnet

1. **Freeze candidate** (v0.1.0-pre.1 done): reproducible build, full local
   evidence suite green.
2. **Multi-model AI audit + public reports** (Section: AI_MULTI_MODEL_AUDIT_SYSTEM;
   first reviewer pass done, funds-specific pass in progress).
3. **Independent human audit** commissioned in parallel — AI layers reduce,
   not replace, this step for real-value launch.
4. **Public testnet** with recruited independent validators (GENESIS_PLAN
   Phase A), same binary, PSP sandbox webhooks, soak + fault drills
   (equivocation removal, export/import, pause drills).
5. **Counsel classification sign-off** for launch jurisdictions (Section 6);
   onboard licensed PSP partner; publish risk limits (Section 4 additions 1–3
   implemented and drilled).
6. **Key ceremony (real holders)** + authority rotation to multisig.
7. **Mainnet genesis** with testnet-proven validator set; staged value caps
   ramp by incident-free windows; badges/status flip only now.

## 8. Upgrade plan: v0.1.0-pre.1 → v1.0

| Step | Content | Gate |
|---|---|---|
| pre.2 | Global settlement pause + per-provider caps; monitoring exports; reconciliation tool | Engineering |
| pre.3 | Public testnet deployment package (genesis tooling, Ansible/systemd units, monitoring dashboards) | C3 prep |
| pre.4 | Multi-model audit rounds 2–3 published; funds-flow attack simulations in CI | S1-supporting |
| 1.0-rc | Frozen binary after independent human audit remediation | S1/S2 |
| 1.0 | Mainnet genesis ceremony + launch (Section 7 steps 4–7) | C1/C2/L2/L5 |

Each step keeps the same honesty rules: artifacts checksummed, findings
public, gates flipped only on evidence.
