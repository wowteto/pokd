# ADR-0004: PER definitions off-chain, commitments and lifecycle on-chain

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

Economic rights include legal documents, holder data and potentially personal
information. Blockchains are immutable and public. Storing full rights documents
on-chain would create privacy and legal problems and is unnecessary for
verification.

## Decision

PER splits representation into:

1. **Canonical definition** (deterministic CBOR, SHA-256 content-addressed),
   stored off-chain by issuers/holders and shared selectively.
2. **On-chain registry** (`x/rights`) storing the rights id, issuer, holder
   reference (DID or salted commitment), category, profile, jurisdiction country,
   lifecycle state, action sequence and hashes.
3. **Evidence commitments** (`x/evidence`) for documents, with media type and
   confidentiality class.
4. **Selective disclosure** via W3C VC presentations and status lists.

Canonical CBOR is used because it has an unambiguous deterministic encoding; JSON-LD
is only for VC interoperability, never for hashing.

## Consequences

- Independent clients can verify a right from the definition + on-chain proof.
- Personal and legal data stays off-chain; the chain exposes only what is needed for
  auditability.
- Issuers must provide document availability; the chain does not guarantee it.
- Canonicalization bugs are security-critical (tested with property-based tests).
