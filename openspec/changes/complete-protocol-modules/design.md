# Design: complete-protocol-modules

## Sponsorship

Sponsors are accounts that hold upokd and grant `x/feegrant` BasicAllowances.
The sponsorship module tracks total budget and per-epoch quota usage on top of the
SDK allowance. Revocation removes allowances through the feegrant Msg server.
Epoch accounting reduces the risk that a spend-limit allowance hides total-budget
usage, but usage recording is an explicit message — the ante handler deducts the
allowance itself.

## Settlement

Providers are authorized addresses. A settlement becomes `settled` only when the
provider signer submits a confirmation with a provider reference and a 32-byte
confirmation hash. Failure, dispute and reconciliation are separate states.

## Economics

Budgets are commitments against external funding; the chain never custodies money.
A service reward can be issued only from an approved task against remaining budget,
and can be marked settled only when linked to a provider-confirmed settlement.
Goodness Points have no transfer/redemption message by design.

## Agent authorization

Delegations are scoped by operation, counterparty, per-tx and per-epoch amounts,
operation counts, expiry and an approval threshold. Re-delegation is subset-only
and requires explicit permission. Every execution is audited with the consumed
approval, if any.

## Governance

Bodies have quorum/threshold basis points. Proposals carry hashes and a typed
action; execution happens after voting period plus timelock. Passed actions execute
into `x/authority` using the authority address read from authority params (in
production that address should be the governance module account). Emergency actions
require a security-committee member, execute immediately, expire after the
configured duration, and require oversight ratification review.

## Security considerations

- Single bootstrap authority keys remain on devnet for all modules (documented).
- Sponsorship usage recording relies on sponsor/authority honesty for accounting;
  feegrant spend limits still bound actual fees.
- Settlement confirmation trusts the provider signer key (threat P9/I2 mitigations:
  provider authorization, evidence hash, reconciliation, disputes).
- Governance execution trusts this module's tally code (threat C4); quorum,
  threshold, timelock and disclosure requirements mitigate capture.
