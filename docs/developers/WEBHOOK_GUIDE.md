# POKD Webhook Integration Guide (for dApp developers)

POKD integrates payments in both directions with one scheme:
**hex HMAC-SHA256 over the raw request body**, header `X-POKD-Signature`.

## Direction 1 — PSP → POKD (payment confirmation arrives)

Your payment provider (any PSP that can sign webhooks) POSTs to the gateway:

```text
POST https://<gateway>/webhooks/{providerID}
X-POKD-Signature: <hex hmac-sha256(body, providerSecret)>
Content-Type: application/json

{"idempotency_key":"<settlement_id>","provider_ref":"<psp tx ref>",
 "status":"succeeded|failed","amount":5000,"currency":"USD",
 "timestamp":<unix seconds, optional>,"event_id":"<optional unique id>"}
```

- Gateway selects the secret **per provider** (`-webhook-secrets` JSON map /
  `$POKD_WEBHOOK_SECRETS_JSON`); unknown providers are rejected, and one
  provider's secret cannot sign for another (live-verified isolation).
- Before relaying, the gateway binds provider + amount + currency to the
  on-chain settlement record; the chain re-checks signer, evidence
  uniqueness (confirmation hash and provider_ref are single-use), provider
  status, pause state, and per-settlement caps.
- Verify in Go with `services/settlement-adapters` (`WebhookVerifier`,
  `ComputeWebhookSignature`) or in TypeScript with
  `sdk/typescript/webhook.js` (`verifyWebhookSignature`).

## Direction 2 — POKD → your backend (chain event notifications)

`cmd/evtwebhook` subscribes to CometBFT Tx events and POSTs signed events
to your endpoint:

```json
{"event_id":"<deterministic hex>","event_type":"settlement_settled",
 "chain_id":"pokd-testnet-1","height":151,"txhash":"3A5F...",
 "timestamp":"2026-12-15T09:36:20.7Z",
 "attributes":{"settlement_id":["..."],"provider_id":["mock-bank"]}}
```

Headers: `X-POKD-Signature` (same scheme, your subscription secret),
`X-POKD-Event-Id`. Delivery is at-least-once with exponential-backoff
retries (5xx/network); **dedupe on `event_id`**. Return any 2xx quickly and
process asynchronously.

Run it:

```bash
pokdd ... # your node/testnet
evtwebhook -node tcp://127.0.0.1:26657 -config subscriptions.json -chain-id pokd-testnet-1
```

`subscriptions.json`:

```json
{"subscriptions":[{"id":"my-dapp","url":"https://example.com/webhook/pokd",
"secret":"shared-secret","events":["settlement_settled","settlement_failed"]}]}
```

Empty `events` = all domain event types (`settlement_settled`,
`task_created`, `rights_issued`, `service_reward_issued`,
`sponsorship_granted`, … — keys are `<type>.<attribute>` in CometBFT events).

Reference receiver (verify + dedupe + log): `services/settlement-adapters/examples/receiver`
(`POKD_WEBHOOK_SECRET=... go run ./examples/receiver -addr :8090`).

Live-verified 2026-12-15 on the public testnet: PSP-style webhook settled a
settlement; evtwebhook delivered the signed `settlement_settled` event to
the example receiver (`EVT_DELIVERED=True`).

## Security rules for integrators

- Verify signatures over the **raw body** before parsing; constant-time
  compare (`hmac.Equal` / `timingSafeEqual` — helpers above do this).
- Dedupe on `event_id` (outbound) and `provider_ref` (inbound).
- Rotate secrets per provider; never share one secret across providers.
- Treat chain state as source of truth: on any doubt, query the settlement
  by id instead of trusting a webhook alone.
