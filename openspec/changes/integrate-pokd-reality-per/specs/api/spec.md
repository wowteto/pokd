# API Specification Delta

## ADDED Requirements

### Requirement: Versioned Reality API
The Reality service SHALL expose a versioned HTTP API (`/v1/...`) covering
registry, graph, PoUC bundles, bounties, agents and settlement links, with
consistent error envelopes and cursor pagination.

#### Scenario: List records
- **WHEN** a client lists registry records with a cursor
- **THEN** results are stable, paginated, and include finality labels

### Requirement: Idempotent mutations
All mutating endpoints SHALL accept an `Idempotency-Key`. Retries with the
same key and payload SHALL return the original result without duplicating
chain messages or records.

#### Scenario: Retried anchor
- **WHEN** an anchor request times out and is retried with the same key
- **THEN** exactly one chain message exists for that operation

### Requirement: Auth levels and rate limits
Read endpoints MAY be token-protected like the mobile gateway; mutating
endpoints SHALL require DID-bound signatures or agent mandates. The service
SHALL rate-limit per client/DID and reject oversized or forbidden-field
payloads.

#### Scenario: Unsigned mutation
- **WHEN** a POST arrives without valid auth
- **THEN** the API returns 401/403 and writes nothing
