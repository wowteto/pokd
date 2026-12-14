# Universal Settlement (no designated payment provider)

Version: draft 1.0. Principle: **POKD does not require connecting any specific
payment company.** Settlement confirmation can arrive over three provider-agnostic
rails; the chain only accepts cryptographically verified evidence.

## Rails

| Rail | How payment happens | Evidence verified | Credentials needed |
| --- | --- | --- | --- |
| 1. External-chain transfer (EVM) | Payer sends funds directly to the payee address on ANY EVM chain | `eth_getTransactionByHash` + receipt: status success, recipient, value ≥ required | None — public RPC read-only |
| 2. Generic PSP webhook | Payer pays through any licensed provider that can send signed webhooks | HMAC-SHA256 signature over the raw body + amount/currency cross-check vs. the on-chain settlement | One shared secret per provider (operator-configured) |
| 3. Authorized provider attestation | Any authorized provider settles off-chain (bank rail, agent network, cash-out partner) | Provider-signer transaction + confirmation hash | Provider signer key registered in `x/settlement` |

All rails converge on the same on-chain confirmation format:
`confirmation_hash = SHA-256("pokd/settlement/confirmation/v1|rail|ref|blockOrRef|amount|payee")`
and the same endpoint semantics in the gateway:

- `POST /evm/confirm` — verify an external-chain receipt, then submit confirmation.
- `POST /webhooks/{providerID}` — verify HMAC + amount/currency, then submit
  confirmation or failure.

## Why this is "universal"

- No merchant account with a named vendor is required to run the protocol.
- Rail 1 works with any EVM network the payer chooses; the verifier is
  permissionless (public RPC).
- Rail 2 works with any PSP/local acquirer that supports signed webhooks —
  the payload shape is POKD-defined and tiny.
- Rail 3 covers bank/agent rails where a licensed partner attests.

## Security properties

- Replay: settlement ids are deterministic and single-use; confirmation moves
  `pending → settled` exactly once.
- Forgery: webhook HMAC failure, wrong amount/currency, reverted/underpaid/
  wrong-payee EVM transfers are all rejected before any chain tx.
- The gateway relayer key never creates evidence by itself: it only relays
  after cryptographic verification; the chain re-checks provider authorization
  and state transitions.

## Endpoint examples

Webhook (any PSP shape, POKD-normalized):

```json
POST /webhooks/mock-bank
X-POKD-Signature: <hex hmac-sha256(body, secret)>
{"idempotency_key":"<settlement_id>","provider_ref":"psp-tx-9","status":"succeeded","amount":5000,"currency":"USD"}
```

EVM confirm:

```json
POST /evm/confirm
{"settlement_id":"<id>","tx_hash":"0x...","rpc_url":"https://<any-evm-rpc>","expected_to":"0xPayee...","amount_wei":"1000000000000000000"}
```

Implementation: `services/settlement-adapters` (`evm.go`, `webhook.go`, tests)
and gateway handlers in `chain/cmd/mobilegw`.
