# Settlement Specification Delta

## ADDED Requirements

### Requirement: Evidence binding, not custody
Payouts for reality bounties SHALL be recorded via `x/settlement`: the service
creates the settlement obligation, binds provider evidence (HMAC webhook or
external EVM receipt via existing adapters), and links the settlement id to
the reward/PER. POKD SHALL NOT custody payer funds in this change.

#### Scenario: Evidence recorded
- **WHEN** a provider confirmation verifies (signature, amount, currency,
  provider binding)
- **THEN** the settlement is confirmed and the reward can be marked settled

#### Scenario: Mismatched amount
- **WHEN** provider evidence amount differs from the obligation
- **THEN** confirmation is rejected and no state advances

### Requirement: Single consumption
Each settlement confirmation and reward link SHALL be consumable exactly once
(consumed-registry semantics). Replays and cross-provider submissions SHALL
be rejected.

#### Scenario: Replay
- **WHEN** the same confirmation is submitted again
- **THEN** it is rejected as already consumed

### Requirement: Honest payment language
API and dApp copy SHALL describe settlements as recorded payment *evidence*.
They SHALL NOT claim POKD received, holds, or guarantees the off-chain payment.

#### Scenario: Reward settled display
- **WHEN** a reward shows settled
- **THEN** the UI links the settlement id/provider ref and uses evidence wording
