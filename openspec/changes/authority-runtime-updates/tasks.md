# Tasks: authority-runtime-updates

## 1. Protocol

- [x] 1.1 Extend proto with `Msg` service and `Params.authority`
- [x] 1.2 Regenerate types (buf + protoc-gen-gocosmos)
- [x] 1.3 Register message implementations and Msg service descriptor

## 2. Keeper

- [x] 2.1 Desired set / pubkey index / applied powers persistence
- [x] 2.2 EndBlock reconciliation with power-0 removals
- [x] 2.3 AddValidator, RemoveValidator, UpdateValidatorPower, RotateConsensusKey
- [x] 2.4 Authority gating and full-set validation after each mutation
- [x] 2.5 Unit tests (valid, unauthorized, duplicates, cap, rotation, EndBlock diffs)

## 3. App and CLI

- [x] 3.1 Wire authority EndBlocker into module order
- [x] 3.2 AutoCLI tx commands
- [x] 3.3 Localnet genesis sets `params.authority`

## 4. Verification

- [x] 4.1 `go test ./...` passes
- [x] 4.2 `localnet.ps1 -Action test` passes (4 nodes)
- [x] 4.3 `localnet.ps1 -Nodes 5 -Action authority-test` passes (removal + re-admission)
- [ ] 4.4 Multi-sig governance authority replacing the bootstrap key (future change)

## 5. Documentation

- [x] 5.1 CONSENSUS_SPEC.md runtime update section
- [x] 5.2 CHANGELOG and ROADMAP
- [x] 5.3 chain/README.md authority commands
