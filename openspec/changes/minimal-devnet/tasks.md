# Tasks: minimal-devnet

## 1. Chain scaffold

- [x] 1.1 Create `chain/go.mod` pinned to Cosmos SDK v0.55.2, CometBFT v0.40.1
- [x] 1.2 Write `chain/app/app.go` with auth, bank, consensus only
- [x] 1.3 Write `chain/app/config.go` with `pokd` bech32 prefixes
- [x] 1.4 Write `chain/app/params.go` encoding config
- [x] 1.5 Write `chain/app/export.go` without staking
- [x] 1.6 Write `chain/cmd/pokdd` (main, root, commands)
- [x] 1.7 `go mod tidy` and `go build ./...`

## 2. Tokenless enforcement

- [x] 2.1 Add bank send restriction (user-to-user blocked, module accounts allowed)
- [x] 2.2 Unit tests for the restriction (blocked, allowed, fee path)
- [x] 2.3 Set min gas prices to `0upokd`; zero fees documented

## 3. Localnet

- [x] 3.1 `scripts/localnet.ps1`: init 4 nodes, add genesis accounts
- [x] 3.2 `x/authority` genesis validator set returned as InitChain updates
- [x] 3.3 Configure peers, ports, API/RPC endpoints
- [x] 3.4 Start/stop/test modes; assert height ≥ 5 and 4 validators with power 1
- [x] 3.5 Run the test and record output

Evidence (2026-12-13):

```text
PASS: height=5 validators=4 power=1 each chain_id=pokd-localnet-1
go test ./... => ok (app, x/authority/keeper)
```

## 4. Documentation

- [x] 4.1 `chain/README.md` with build/run/test commands
- [x] 4.2 Update ROADMAP status and CHANGELOG
- [x] 4.3 Note limitations: static validator set, devnet keys, no authority messages yet
