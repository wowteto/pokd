# Tasks: home-node-daemon

## 1. Daemon

- [x] 1.1 Config schema, defaults and validation
- [x] 1.2 pokdd CLI wrapper (query/tx) and pure register-args builder
- [x] 1.3 HTTP service: /health, /metrics, /node, /register
- [x] 1.4 Idempotent, operator-bound registration with admin-key auth
- [x] 1.5 pokd-home entrypoint

## 2. Tests

- [x] 2.1 Config validation table
- [x] 2.2 Register args construction
- [x] 2.3 Health success/failure
- [x] 2.4 Metrics content
- [x] 2.5 Node lookup 200/404
- [x] 2.6 Register auth, idempotency, foreign operator rejection

## 3. Verification

- [x] 3.1 `go test ./...` and `go vet ./...` in node/home
- [x] 3.2 Live devnet registration and query
      (`localnet.ps1 -Action home-test` → PASS: home node daemon registered and
      queryable on-chain, node_type=home, status=active)

## 4. Documentation

- [x] 4.1 node/home/README.md operator guide
- [x] 4.2 Root README/ARCHITECTURE/ROADMAP/CHANGELOG
