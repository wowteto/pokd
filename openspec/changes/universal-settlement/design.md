# Design: universal-settlement

## Evidence model

Every rail produces the same `confirmation_hash`:

```text
SHA-256("pokd/settlement/confirmation/v1|" + rail + "|" + ref + "|" +
        blockOrRef + "|" + amount + "|" + lower(payee))
```

The chain never trusts the gateway: `x/settlement` verifies provider
authorization and the `pending → settled` transition; the gateway only relays
after verifying cryptographic evidence.

## Rail 1: EVM external transfer

- Read `eth_getTransactionByHash`: `to` must equal the payee, `value ≥ required`.
- Read `eth_getTransactionReceipt`: `status == 0x1`, `to` matches.
- No payment provider account is involved: the payer sends funds to the payee,
  and anyone can verify using any public RPC.

Residual risk: the RPC endpoint could lie. Mitigation for production: verify with
multiple independent RPCs or a light client; devnet uses one operator-configured
endpoint (documented).

## Rail 2: generic PSP webhook

- HMAC-SHA256 over the raw body with a per-provider shared secret.
- POKD-defined minimal payload (`idempotency_key`, `provider_ref`, `status`,
  `amount`, `currency`), cross-checked against the on-chain settlement record.
- Works with any PSP/local acquirer that can sign webhooks; no vendor SDK.

## Rail 3: authorized provider attestation

- Existing `x/settlement` provider signer submits a confirmation hash after the
  provider settles through a bank/agent rail.

## Idempotency and double payment

Settlement ids are deterministic; confirmation is single-use (state machine);
webhook replays are idempotent by settlement state. Duplicate confirmations fail
on `pending → settled` guarded transitions.
