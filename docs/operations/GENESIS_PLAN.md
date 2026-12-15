# POKD Independent Validator & Genesis Plan

Implements checklist gates C1 (keys), C2 (independent validators), C3 (public
testnet) for the real-funds mainnet path in
`REAL_FUNDS_MAINNET_ARCHITECTURE.md`. Everything here requires **real people
and organizations**; local rehearsals (devnet, ceremony simulation) prove
mechanics only and are labeled as such.

## 1. Validator model (unchanged rules)

- Power is assigned by governance, never bought; no staking, no slashing
  token. Hard cap: any single operator ≤ 30% of total power (genesis and
  runtime validation enforce < 1/3 for liveness).
- Each operator holds its own consensus key on its own infrastructure.
  Shared-hosting concentration must be disclosed at admission (same cloud/
  AS is a soft anti-concentration criterion).
- Operators publish: organization identity, jurisdiction, infrastructure
  description, disclosure contact, and key-custody description (HSM or
  equivalent). Pseudonymous operators are not admitted for genesis.
- Removal paths: governance removal, emergency suspension (reduce/remove
  only), equivocation evidence record → removal (C6 flow).

## 2. Recruitment & admission (C2)

1. Public call with criteria, power budget per operator (equal weight at
   genesis recommended: e.g., 5–9 operators × power 1, expanding by governance).
2. Application review: identity verification, infrastructure review call,
   signed operator agreement (uptime duties, incident cooperation, key
   custody, no delegation of keys).
3. Trial on public testnet (Phase A below) with published performance;
   admission to mainnet genesis requires testnet track record.
4. Ongoing: quarterly key-custody attestation by each operator; governance
   can rotate/remove via existing messages.

## 3. Key ceremony protocol (C1, real execution)

Adapted from the rehearsed local simulation (`scripts/key-ceremony-rehearsal.ps1`
proves the mechanics; the real ceremony differs in custody and witnesses):

1. **Roles**: 3–5 independent key holders (threshold 2-of-3 or 3-of-5),
   1 ceremony coordinator (non-holder), 2 witnesses, optional auditor observer.
2. **Key generation**: each holder generates their key on their own
   air-gapped machine; only the public address leaves the device.
3. **Address exchange**: addresses exchanged over an authenticated channel;
   every holder independently derives the multisig address and confirms.
4. **Backup verification**: each holder restores from seed/mnemonic in an
   isolated environment and confirms the same address before proceeding.
5. **Transcript**: publish holder addresses, threshold, derivation method,
   date, witnesses. No key material, photos of screens, or seed fragments.
6. **Rotation**: governance proposal (timelocked) sets `x/authority`
   authority to the multisig address; old single authority is retired after
   the multisig successfully signs a test transaction.
7. **Rehearsal first**: full dry-run on public testnet with the same humans
   and procedures before mainnet use.

## 4. Genesis assembly

1. Freeze binary by tag + SHA256SUMS from the release build (v1.0-rc after
   independent audit, S1/S2).
2. Collect validator records (operator_id DID, consensus pubkey, power,
   moniker, metadata hash) over the authenticated channel from step 3.2.
3. Assemble genesis via the localnet genesis tooling pattern
   (`scripts/localnet.ps1` Initialize-Network logic) with: authority =
   multisig address, bodies/members = named real people for
   protocol/security/oversight, mock providers **removed** (real PSP
   provider records added only with contracted partners), PER-M disabled.
4. Publish genesis + derivation transcript; every validator independently
   verifies: chain-id, validator set/power sums, authority address, and that
   their own pubkey is present exactly once.
5. Boot all validators; confirm quorum and first blocks before announcing.

## 5. Phases

| Phase | Network | Validators | Value | Exit criteria |
|---|---|---|---|---|
| A | Public testnet | Recruited independents (same rules) | Test units only, faucet, PSP sandbox | 30+ days incident-free-ish operation; drills passed (removal, equivocation, export/import, pause) |
| B | Mainnet genesis | Testnet-proven operators (subset may rotate in by governance) | Real value, staged caps (architecture §4) | Launch checklist Phase 5 go/no-go signed |

## 6. Operator obligations (summary)

Uptime and patching duties, incident disclosure within agreed windows,
equivocation = removal + public evidence record, key-compromise immediate
notification, no key sharing/remote custody without disclosure, participation
in governance voting for their bodies.

## 7. What local rehearsals already proved

- 5-node runtime admission/removal/rotation (`authority-test`)
- Equivocation evidence recording + removal flow (C6)
- Governance proposal→vote→timelock→execute incl. emergency paths (`gov-test`)
- Export/import continuity (`export-test`)
- Multisig derivation mechanics (`key-ceremony-rehearsal.ps1`)

None of the above substitutes for the real-world steps in Sections 2–5.
