# POKD Chain (`chain/`)

Tokenless Cosmos SDK application for the POKD sovereign L1.

- Cosmos SDK **v0.55.2**, CometBFT **v0.40.1**, Go **1.26+**
- Modules in Milestone 1: `auth`, `bank`, `consensus`, `authority` (custom)
- **No staking, mint, distribution, slashing or governance modules**
- Base denom `upokd` is an internal, non-transferable accounting unit

## Build and test

```powershell
cd chain
go build -o build/pokdd.exe ./cmd/pokdd
go test ./...
```

Cross-platform: on Linux/macOS use `go build -o build/pokdd ./cmd/pokdd`.

## Single node

```powershell
.\build\pokdd.exe init mynode --chain-id pokd-local-1 --home build/myhome
.\build\pokdd.exe keys add validator --keyring-backend test --home build/myhome
# add the validator to app_state.authority in config/genesis.json
.\build\pokdd.exe start --home build/myhome
```

A node cannot start with an empty authority validator set: `x/authority` is the
only source of consensus power and `ModuleManager.InitGenesis` requires at least one
validator update.

## Four-validator localnet

From the repository root:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action test
```

Actions: `init`, `start`, `stop`, `restart`, `test`. `test` initializes, starts,
asserts height ≥ 5 with exactly 4 validators at power 1, then stops the network.

Node endpoints (node index `i`): RPC `26657 + i*100`, P2P `26656 + i*100`,
gRPC `9090 + i*100`, ABCI proxy `26658 + i*100`.

Localnet homes live under `chain/build/localnet/node<i>/` (git-ignored). Devnet
keys are throwaway and must never be reused.

## Authority operations

The authority address (genesis `app_state.authority.params.authority`) must sign:

```powershell
.\build\pokdd.exe tx authority add-validator --operator-id did:pokd:op4 `
  --consensus-pubkey <base64|hex> --power 1 --moniker node4 `
  --from validator --keyring-backend test --home <node0-home> `
  --chain-id pokd-localnet-1 --node tcp://127.0.0.1:26657 --yes --fees 0upokd
```

Also available: `remove-validator`, `update-validator-power`,
`rotate-consensus-key`. Changes are applied to CometBFT in EndBlock.

## PER (rights)

Definitions are canonical CBOR built by `perctl` and are never stored on-chain:

```powershell
$def = .\build\perctl.exe build-definition --issuer did:pokd:local-issuer `
  --holder did:pokd:local-holder --permissions "view,exercise"
$id  = .\build\perctl.exe id --definition $def
.\build\pokdd.exe tx rights issue-right --definition $def --from validator ...
.\build\pokdd.exe query rights right $id ...
```

The localnet script exercises the full flow:
`powershell -ExecutionPolicy Bypass -File ..\scripts\localnet.ps1 -Action per-test`
(issue → activate → exercise → approved).

## Mobile verification

`x/verification` implements the chain side of the mobile verification network:
verifier registration (Ed25519 proof of possession), authority-gated task
creation, deterministic assignment, signed attestations, quorum tally, PoMV
records and disputes.

```powershell
.\build\pokdd.exe tx verification register-verifier --did did:pokd:v1 `
  --ed25519-pubkey <base64> --pop-signature <base64> --from <account> ...
.\build\pokdd.exe tx verification create-task --task-type block_header `
  --input-hash <hex> --epoch 1 --required-attestations 2 --deadline-height 100 ...
.\build\pokdd.exe query verification task <task-id> ...
```

Signing formats and cross-language vectors: `mobile/protocol/attestation-format.md`.
The Android client is not implemented yet.

## Genesis model

- CometBFT genesis has no validators.
- `app_state.authority.validators` lists each consensus Ed25519 pubkey with an
  explicit power; `x/authority.InitGenesis` returns them as `InitChain` validator
  updates.
- Accounts receive `upokd` for fee/accounting testing only. User-to-user transfers
  are rejected by the bank send restriction.
- Minimum gas price is `0upokd`; there is no fee market and no token.

## Protobuf

`buf` and `protoc-gen-gocosmos` are required:

```powershell
go install github.com/bufbuild/buf/cmd/buf@latest
go install github.com/cosmos/gogoproto/protoc-gen-gocosmos@v1.7.2
powershell -ExecutionPolicy Bypass -File ../scripts/proto-gen.ps1
```

## Sponsorship, settlement, economics, agents, governance

- `x/sponsorship` + SDK `x/feegrant`: sponsors hold `upokd` in their accounts and
  grant real fee allowances; budgets and per-epoch quotas are accounted on-chain.
- `x/settlement`: authorized providers confirm external payments with evidence
  hashes; nothing is marked settled without provider confirmation. No custody.
- `x/economics`: funded budgets, Goodness Points (recognition only, no transfer
  or redemption), contribution proofs, service tasks, and service reward rights
  that finalize only via confirmed settlements.
- `x/agent`: agents bound to principals, scoped delegations (ops, counterparties,
  amount/op limits, expiry), approval thresholds, subset-only re-delegation,
  revocation and audit records.
- `x/governance`: bodies and disclosed members, proposals and votes,
  quorum/threshold tally in EndBlock, timelocked execution into `x/authority`,
  emergency powers with sunset and oversight ratification.
  Live test: `powershell -ExecutionPolicy Bypass -File ..\scripts\localnet.ps1 -Action gov-test`.

## Known limitations (current)

- Issuer registration is genesis-only; there are no identity messages yet.
- Commitment holders cannot exercise rights yet (presentation scheme pending).
- No mobile client yet (Android SDK/device required); chain-side verification
  protocol is complete.
- Bootstrap authorities are single devnet keys per module, not yet the
  multi-stakeholder governance accounts production requires.
- Identifier derivation for contribution proofs and task ids is dev-oriented;
  production clients must follow `mobile/protocol/attestation-format.md`.
- Devnet only: no public network, no audit, no production keys.
- Go 1.27 currently triggers a harmless `sonic/ast` fallback warning from a pinned
  dependency.
