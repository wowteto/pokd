# Sponsorship Specification Delta

## ADDED Requirements

### Requirement: Sponsored execution without a user-purchased asset
Users SHALL be able to transact without acquiring a native asset, through
application- or issuer-sponsored fee payment.

#### Scenario: Sponsored transaction
- **WHEN** a user submits a transaction covered by an active sponsorship allowance
- **THEN** the sponsor's internal budget pays the fee
- **AND** the user's balance is unchanged

### Requirement: Bounded sponsor budgets
Each sponsor SHALL have per-application and per-issuer budgets with quotas, rate
limits, expiry and revocation enforced on-chain.

#### Scenario: Quota exceeded
- **WHEN** usage would exceed a sponsor's remaining quota
- **THEN** the sponsored transaction is rejected (or falls back to user payment if configured)

#### Scenario: Revocation
- **WHEN** a sponsor revokes an allowance
- **THEN** no new transaction is covered after the revocation height

### Requirement: Usage accounting
Sponsorship usage SHALL be recorded per budget and epoch and SHALL be auditable.

#### Scenario: Audit
- **WHEN** a budget period closes
- **THEN** consumed and remaining amounts reconcile exactly with sponsored transactions

### Requirement: No hidden transferable fee asset
The internal accounting unit SHALL NOT be transferable between users, and
sponsorship SHALL NOT create a redeemable claim on it.

#### Scenario: Transfer attempt
- **WHEN** a user attempts to transfer the internal unit to another user
- **THEN** the bank send restriction rejects it

### Requirement: Anti-spam
The mempool and ante handler SHALL enforce per-sender rate limits and size bounds in
addition to sponsorship quotas.

#### Scenario: Flood
- **WHEN** a sender submits transactions above the configured rate
- **THEN** excess transactions are rejected with a retry indication
