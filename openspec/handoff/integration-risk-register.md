# Integration Risk Register (Phase Zero)

Date: 2026-12-15 · Severity: probability × impact for the Reality integration.

| ID | Risk | Evidence / trigger | Impact | Mitigation (binding in this change) |
|---|---|---|---|---|
| R-01 | Team assumes EVM exists and designs contracts | Profile D evidence (`evm-compatibility-report.md`) | wasted work, false claims | No contract code in this change; optional EVM sidecar is a separate founder decision |
| R-02 | "Anchored" marketing overclaims truth/finality | hash ≠ truth; settlement ≠ payment proof | legal/reputation | All non-anchored records labelled `off-chain / non-final`; copy rules in dapp delta spec |
| R-03 | PII / raw media leaks on-chain | PER definitions are CBOR hashes only in `x/rights` | privacy breach, unfixable (immutable) | Reality service stores media off-chain; chain gets hashes/DIDs/refs only; pre-submit lint forbidding URI-with-PII patterns |
| R-04 | Bounty fraud (fake contributions, idle/empty claims) | economics module already requires funded budgets + proof uniqueness | GP inflation, sponsor loss | Reuse `x/economics` proof-source uniqueness, evaluator separation, single-use proofs; no GP for invites/idle |
| R-05 | New SQL service becomes a second source of truth | no DB layer exists today | divergence chain ↔ service | Chain stays source of commitment truth; service DB is a rebuildable projection (indexer pattern); every record carries chain height/tx ref when anchored |
| R-06 | Testnet single-host instability breaks demos | ephemeral Cloudflare URLs; node0 key loss incident (recovered) | demo outages | Reality dev defaults to local devnet (ports isolated from original testnet); public testnet treated as best-effort beta |
| R-07 | PER-M / regulated profiles accidentally enabled | code-disabled pending legal counsel (L2–L4 gates open) | regulatory exposure | Profiles stay disabled by default; enabling requires legal gate, not just code |
| R-08 | Mobile attestation spoofing / replay | Ed25519 signed attestations + nonce + height in `x/verification` | false PoUC records | Reuse canonical signed bytes + nonce monotonicity + quorum + dispute window; no shortcut "trusted relayer" |
| R-09 | Workspace collision with original conversation | shared repo, original processes running | corrupted testnet / lost work | Isolated worktree `pokd-reality` + branch `feat/integrate-pokd-reality-per`; Reality devnet on separate ports/homes; never kill original PIDs |
| R-10 | Settlement evidence misread as payment guarantee | adapters verify external receipts/webhooks | financial misunderstanding | Settlement delta spec mandates provider/status display and "evidence, not custody" language |
| R-11 | Graph query load (traversal) hits chain queries | chain queries are point lookups | slow dApp | Graph traversal/indexing off-chain in service DB (spec boundary); chain stores edges only via PER composition commitments |
| R-12 | Key compromise of service signer | gateway/service keys on founder PC | forged off-chain attestations | Service signs with clearly-labelled `off-chain` keys, rotation documented; anchored state still needs chain signatures |

## Residual risks explicitly accepted

- Independent audit (S1/S2), real key ceremony (C1), multi-operator validators
  (C2/C3) and legal classification (L2–L6) remain open gates — Reality MVP is
  testnet-grade and labelled as such. See `docs/operations/MAINNET_READINESS.md`.
- Profile D means no EVM-wallet compatibility claim can be made for POKD itself.
