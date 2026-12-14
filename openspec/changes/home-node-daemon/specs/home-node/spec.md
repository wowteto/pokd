# Home Node Specification Delta

## ADDED Requirements

### Requirement: Operator-bound node registration
The daemon SHALL register a node only for the configured operator DID, SHALL be idempotent for an existing node of that operator, and SHALL refuse to modify or re-register a node owned by a different operator.

#### Scenario: Existing node
- **WHEN** the node already exists on-chain for the same operator
- **THEN** no transaction is sent and the response reports `created=false`

#### Scenario: Foreign node
- **WHEN** the node id exists under another operator
- **THEN** registration fails and no transaction is sent

### Requirement: Authenticated state changes
State-changing endpoints SHALL require the configured admin key, compared in constant time.

#### Scenario: Missing key
- **WHEN** `POST /register` has no or a wrong `X-Admin-Key`
- **THEN** it returns 401 and performs no registration

### Requirement: Health and metrics
The daemon SHALL expose chain health from a CometBFT RPC endpoint and Prometheus metrics including height, catching-up, uptime and registration state.

#### Scenario: RPC unreachable
- **WHEN** the RPC endpoint is down
- **THEN** `/health` returns 503 and `/metrics` returns an error status

### Requirement: No consensus or financial function
The daemon SHALL NOT sign consensus votes, hold funds, or self-report performance metrics.

#### Scenario: Performance metrics
- **WHEN** an operator wants quality scores
- **THEN** they are recorded only by the authority through `x/nodecapital`
