# Design: authority-runtime-updates

## State model

- **Desired set** (`0x01/<operator_id>`): validator records authorized by governance.
- **Pubkey index** (`0x02/<pubkey>`): uniqueness of consensus keys.
- **Applied powers** (`0x03/<pubkey>`): the last power sent to CometBFT.

## Reconciliation

`EndBlock` diffs desired vs. applied and returns `abci.ValidatorUpdate`:

- new/changed key → update with new power;
- key absent from desired → update with power 0;
- applied powers are persisted only when a diff exists.

This makes updates idempotent and restart-safe.

## Guards

- `authority` must equal `Params.authority`.
- Pubkeys are 32 bytes and globally unique.
- Total power is non-zero; a single operator may hold at most `max_power_bps`
  (default 3000 = 30%, strictly below one third).
- The set may never become empty.
- Every mutation is validated against the full resulting set, not the old one
  (a bug caught by unit tests during development).

## Consequence of the cap

With a 30% cap, a 4-validator equal set cannot remove a validator (remaining 3 would
hold 33.3%) and cannot raise one (40%). That is intentional: it prevents a small set
from silently crossing the BFT liveness threshold. The end-to-end test therefore runs
with 5 validators, where removal (25% each) and re-admission are allowed.

## Security considerations

- No economic slashing: the authority address is a single key on devnet. Compromise
  allows arbitrary validator changes (threat C4). Multi-sig/governance is required
  before public deployment.
- The applied-set diff prevents accidental double updates but is not a substitute
  for governance review.
- Equivocation evidence is not yet handled by this module (future change).
