# Proposal: universal-settlement

## Why

POKD must not require the project owner to integrate a specific payment company.
Settlement confirmation should work with any provider, any external chain, or a
manual attestation, while the chain still refuses unverified payment claims.

## What changes

- `services/settlement-adapters`:
  - `EVMVerifier`: permissionless verification of an EVM transaction receipt
    (any EVM chain via public JSON-RPC, no API key or account).
  - `WebhookVerifier`: HMAC-SHA256 verification of provider-agnostic webhooks
    plus a uniform confirmation-evidence hash.
- Gateway (`chain/cmd/mobilegw`): `POST /evm/confirm` and
  `POST /webhooks/{providerID}` endpoints that verify evidence and relay
  `x/settlement` confirmation/failure transactions.
- Documentation: `docs/economy/UNIVERSAL_SETTLEMENT.md`.
- Tests for both verifiers (valid, underpaid, reverted, wrong payee, tampered
  webhook, wrong secret).

## Milestone

Service Economy (M3) / universal settlement interface. Out of scope: real
provider accounts, custody, fiat rails without a licensed partner.

## Impact

- `services/settlement-adapters`, `chain/cmd/mobilegw`, docs.
- `chain/go.mod` replaces the local settlement-adapters module.
