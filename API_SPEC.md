# API Specification

Version: draft 0.1 (Milestone 0). The API surface is defined before implementation so
clients and the chain can evolve independently.

## 1. Interface classes

| Class | Transport | Consumers | Stability |
| --- | --- | --- | --- |
| Consensus RPC | CometBFT JSON-RPC over HTTPS | Light clients, operators | Engine-defined |
| Chain gRPC | Protobuf over HTTP/2 (with TLS at the edge) | Services, SDKs, mobile | Versioned `pokd.<module>.v1` |
| Chain REST | grpc-gateway JSON | Developers, explorers | Mirrors gRPC, same versions |
| Service REST | JSON/Protobuf over HTTPS | Mobile, apps, partners | `/v1`, versioned |
| Settlement callbacks | Signed webhooks | Settlement adapters | Per adapter, versioned |
| Events | CometBFT WebSocket / indexer stream | Indexers, monitors | Event schema versioned |

## 2. Versioning

- Protobuf packages: `pokd.<module>.v1`. Breaking changes create `v2`; old versions
  are served for at least one major release cycle.
- REST service paths: `/v1/...`; additive fields only within a version.
- Every response includes `api_version` and the chain height it was computed at
  (queries must be height-scoped to be verifiable).
- Deprecation: 90-day notice, `Sunset` header, changelog entry.

## 3. Errors

Unified envelope:

```json
{
  "error": {
    "code": "RIGHTS_INVALID_TRANSITION",
    "module": "rights",
    "grpc_code": "FAILED_PRECONDITION",
    "message": "human readable",
    "details": [{"type": "...", "value": "..."}],
    "request_id": "...",
    "height": 12345
  }
}
```

Rules:

- Codes are stable machine identifiers; messages are not.
- No internal paths, stack traces, or secrets in errors.
- Chain errors include the transaction hash when available.
- Auth failures return 401/403 without revealing whether an account exists.

## 4. Authentication and authorization

- Chain writes: signed transactions (secp256k1 accounts). Signers are explicit; no
  API key can act on behalf of a user.
- Mobile attestations: Ed25519 signatures over the canonical attestation; the
  verifier key is the identity.
- Service reads: public by default; optional API keys for rate limits only.
- Agent access: scoped PER delegation, never a raw API key as authority.
- Settlement callbacks: HMAC or provider signature over the raw body + timestamp +
  idempotency key; replay rejected.

## 5. Idempotency

- Submission endpoints accept `Idempotency-Key`; duplicates return the original
  result.
- On-chain operations are idempotent by construction (`rights_id` + `action_seq`,
  `(task_id, verifier_key)`).

## 6. Chain gRPC services (initial)

```text
pokd.authority.v1.Query  Validators, Validator, Params, Evidence
pokd.identity.v1.Query   Issuer, DidDocumentRef, Agent
pokd.rights.v1.Query     Right, RightsByIssuer, RightsByHolder, Composition, State
pokd.rights.v1.Msg       IssueRight, TransitionRight, ComposeRights, RevokeRight
pokd.verification.v1.Query  Task, Attestation, EpochSummary, Dispute
pokd.verification.v1.Msg    SubmitAttestation, OpenDispute, ResolveDispute
pokd.sponsorship.v1.Query  Sponsor, Budget, Usage
pokd.economics.v1.Query    Budget, ServiceTask, ContributionProof, RewardRight
pokd.settlement.v1.Query   SettlementRequest, Status, Confirmation
pokd.governance.v1.Query   Proposal, Body, Member, Vote
```

All list queries use keyset pagination (`limit`, `key`), default 50, max 1000.
Range queries require an explicit index.

## 7. Mobile service API

```text
GET  /v1/headers?from_height=&limit=          headers + commits + validator set
GET  /v1/light/status                        latest verified height, trusting period
GET  /v1/tasks?epoch=&capability=            assigned tasks (authenticated by key)
GET  /v1/tasks/{id}/input                     canonical input bundle + proof
POST /v1/attestations                        batch submission, idempotent
GET  /v1/attestations/{task}/{key}           status
GET  /v1/epochs/{n}/summary                  aggregate PoMV summary
GET  /v1/disputes?task=                      dispute state
GET  /v1/status                             network health, checkpoints
```

Task inputs are canonical bytes; servers may serve proofs but clients verify locally.
Batching is required for attestations; maximum payload 256 KB.

## 8. Rights and evidence API

```text
GET  /v1/rights/{rights_id}
GET  /v1/rights?issuer=&holder=&category=&state=
GET  /v1/rights/{rights_id}/proof?height=
GET  /v1/evidence/{hash}                metadata only; content requires authorization
POST /v1/presentations                 selective disclosure (VC), verified off-chain
GET  /v1/compositions/{aggregate_id}
```

The chain is authoritative. Service responses must include the height and a proof
reference so clients can verify them independently.

## 9. Settlement API

```text
POST /v1/settlement/requests           create request (idempotent)
GET  /v1/settlement/requests/{id}
POST /v1/settlement/callbacks/{provider}   signed status update
GET  /v1/settlement/reconciliation?period=
```

A payment is `settled` only after an authenticated provider callback with confirmation
evidence and successful reconciliation. Adapter-specific schemas live in
`services/settlement-adapters/<provider>/`.

## 10. Limits and protection

- Request size limits per endpoint; JSON depth/size limits; protobuf unknown-field
  rejection at the chain boundary.
- Rate limits by IP and by key; 429 with `Retry-After`.
- CORS restricted to documented origins for browser use.
- No server-side rendering of untrusted content; strict content types.

## 11. Documentation artifacts

- `chain/proto/` Protobuf sources with `buf` lint/breaking checks.
- OpenAPI 3.1 for service REST, generated from handlers.
- A compatibility table per release in CHANGELOG.md.

## 12. Open questions

1. Whether the mobile API should be a separate service or part of the chain REST.
2. Proof serving strategy (full nodes vs. dedicated proof service).
3. Webhook signing scheme per settlement provider.
