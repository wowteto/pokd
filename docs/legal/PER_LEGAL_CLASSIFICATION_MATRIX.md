# PER Legal Classification Matrix

Version: 3.0-draft. **This is an engineering risk matrix, not legal advice.**
Activation of PER-P (revenue-share variant) or PER-M requires independent legal
review per jurisdiction before any real-world issuance or trading.

## 1. Matrix

| Dimension | PER-N | PER-S | PER-P (lease/service) | PER-P (revenue share) | PER-G | PER-M |
| --- | --- | --- | --- | --- | --- | --- |
| Nature | Credential/access | Payment claim for accepted work | Contractual lease/service | Share of future operating results | Governance role | Market-eligible (future) |
| Issuer | Network/org | Customer/budget holder | Project operator | Project operator (legal entity required) | Governance body | Authorized issuer only |
| Holder eligibility | Registered DID | Contract counterparty | Contract counterparty | Reviewed supporter eligibility | Body member | Jurisdiction + eligibility checks |
| Transferability | Per policy | Per contract (default none) | Per contract | Restricted; MVP non-transferable | Delegation per rules | **Disabled in code** |
| Investment expectations | None stated | Payment for work | Rent/service fees | **Present — high scrutiny** | None (voice/role) | Present — regulated |
| Revenue sharing | No | Fixed contract amount | Lease/service amounts | **Yes — gated** | No | Per license |
| Custody | None | None (provider pays) | None | None by POKD | None | Provider-only, licensed |
| Payment handling | None | External provider | External provider | External provider | None | External provider |
| Required authorizations | Identity registration | Budget + contract | Contract + disclosure | **Legal review hash + counsel opinion** | Body membership | **Legal review + operating authorization** |
| Disclosure | Badge criteria | Budget/acceptance evidence | Project schema (full) | Project schema + financials + risks | Proposals/votes public | Full offering disclosure |

## 2. Non-assumptions (binding)

- A foreign company does not automatically solve local compliance.
- Calling something "PER" does not avoid securities/fund laws.
- Non-custodial software does not remove all regulatory obligations.
- A blockchain record alone does not make a contract enforceable; the off-chain
  agreement (hash-referenced) governs.

## 3. Activation gates (code-enforced today)

| Gate | Enforcement |
| --- | --- |
| Financial issuance disabled by default | Regulated profile requires issuer authorization in `x/identity`; devnet issuers are genesis-only |
| PER-M public trading disabled | Chain rejects PER-M transfers (`ErrUnsupported` policy gate) |
| C/D project support | Project publish/intent require 32-byte legal review hash |
| Backer shares | Revenue recording requires legally reviewed project for the node |

## 4. Open legal work

Per-jurisdiction opinions (issuer registration, supporter eligibility/KYC-AML
duties, custody/payment licensing, tax reporting), provider licensing diligence,
and offering-document review. Tracked as M8 blockers in the roadmap; no code
change in this repo substitutes for them.
