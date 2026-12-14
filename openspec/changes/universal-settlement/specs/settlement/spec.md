# Universal Settlement Specification Delta

## ADDED Requirements

### Requirement: No designated payment provider
The settlement confirmation path SHALL NOT require integration with a specific payment company; at least one provider-agnostic rail SHALL exist.

#### Scenario: EVM receipt rail
- **WHEN** a payer transfers funds on any EVM chain and the gateway is given the tx hash, public RPC URL, payee and amount
- **THEN** the receipt is verified (success status, payee, value) and a confirmation hash is produced without any provider account

#### Scenario: Generic webhook rail
- **WHEN** a payment provider sends a JSON webhook signed with HMAC-SHA256
- **THEN** the signature and the amount/currency against the on-chain settlement are verified before any chain transaction

### Requirement: Uniform evidence
Every rail SHALL derive the confirmation evidence hash from the same domain-separated function over rail, reference, block-or-ref, amount and payee.

#### Scenario: Evidence length
- **WHEN** any rail confirms a payment
- **THEN** the confirmation hash is exactly 32 bytes

### Requirement: Reject unverified payments
The gateway SHALL reject reverted, underpaid, wrong-payee or wrong-amount/currency evidence and SHALL NOT submit a confirmation in those cases.

#### Scenario: Underpayment
- **WHEN** the verified amount is below the required amount
- **THEN** the request fails before any chain transaction

#### Scenario: Tampered webhook
- **WHEN** the body differs from the signed body
- **THEN** verification fails

### Requirement: Settlement gating preserved
The chain SHALL still accept only provider-authorized confirmations and SHALL move a settlement from pending to settled at most once.

#### Scenario: Chain authority
- **WHEN** a confirmation is relayed
- **THEN** x/settlement verifies the provider signer and the state transition
