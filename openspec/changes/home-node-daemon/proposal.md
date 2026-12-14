# Proposal: home-node-daemon

## Why

Node Capital Economy registration exists on-chain (`x/nodecapital`) but there was
no PC-side operator software to run a Home Node: register it, watch chain health
and expose operator metrics. The Android client is environment-blocked; the PC
side is fully testable now.

## What changes

- New Go module `node/home` with the `pokd-home` daemon:
  - typed node registration (idempotent, operator-bound, admin-key protected),
  - HTTP health endpoint backed by CometBFT RPC,
  - Prometheus metrics,
  - on-chain node inspection,
  - config validation and a full unit test suite.
- Operator documentation (`node/home/README.md`).

## Milestone

Node Capital / distributed infrastructure (M6). Out of scope: order execution,
revenue accounting (already in `x/nodecapital`), validator key management.

## Impact

- New: `node/home/`.
- Uses `sdk/go` (CometBFT RPC client) and the `pokdd` CLI.
- No chain changes.
