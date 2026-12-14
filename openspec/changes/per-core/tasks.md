# Tasks: per-core

## 1. PER library

- [x] 1.1 Types: rights definition, categories, profiles, holder/evidence refs
- [x] 1.2 Validation rules and profile/category consistency
- [x] 1.3 Deterministic CBOR encode/decode with limits
- [x] 1.4 Content ids (domain separation, multibase)
- [x] 1.5 Lifecycle state machine with suspend/resume and dispute/resolve
- [x] 1.6 Composition validation, effective permissions, aggregate profile/id
- [x] 1.7 Unit tests for all packages

## 2. Identity

- [x] 2.1 Proto: issuer, party, params, genesis
- [x] 2.2 Keeper: init/export, issuer lookup, active-profile check, controller check
- [x] 2.3 Module wiring and genesis validation
- [x] 2.4 Unit tests
- [ ] 2.5 Runtime issuer registration/status messages (later change)

## 3. Rights

- [x] 3.1 Proto: records, genesis, Msg service, Query service
- [x] 3.2 Keeper storage and genesis
- [x] 3.3 Msg: issue, activate, exercise, approve, revoke, compose
- [x] 3.4 Sequence/state/actor/permission/approval enforcement
- [x] 3.5 Query server
- [x] 3.6 AutoCLI tx/query commands
- [x] 3.7 Unit tests (auth, lifecycle, replay, approvals, revocation, composition)

## 4. App and devnet

- [x] 4.1 Wire modules and store keys
- [x] 4.2 Localnet genesis: issuer, holder party, rights authority
- [x] 4.3 `go test ./...` and `localnet.ps1 -Action test` pass
- [x] 4.4 Live-network rights flow via `perctl` + `pokdd tx rights`
      (issue → activate → exercise → approved)

## 5. Documentation

- [x] 5.1 PER_SPEC.md aligned with implementation
- [x] 5.2 CHANGELOG and ROADMAP
- [x] 5.3 chain/README.md PER section
