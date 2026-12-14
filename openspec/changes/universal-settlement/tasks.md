# Tasks: universal-settlement

## 1. Adapter library

- [x] 1.1 Uniform confirmation-hash function
- [x] 1.2 EVM receipt verification via public JSON-RPC
- [x] 1.3 Generic HMAC webhook verification + normalized event
- [x] 1.4 Tests (valid/underpaid/reverted/wrong payee; tampered/wrong secret)

## 2. Gateway

- [x] 2.1 `POST /evm/confirm` (verify then relay settlement confirmation)
- [x] 2.2 `POST /webhooks/{providerID}` (verify HMAC + amount/currency, relay
      confirmation or failure)
- [x] 2.3 Build with local adapter module replace

## 3. Docs and validation

- [x] 3.1 docs/economy/UNIVERSAL_SETTLEMENT.md
- [x] 3.2 OpenSpec delta
- [ ] 3.3 Live gateway webhook/EVM test on devnet (blocked by B-02 chain query regression)
