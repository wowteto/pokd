# POKD Testnet Operations Runbook

Version: draft 1.0. For devnet today; required reading before any public testnet.

## 1. Local devnet (works today)

```powershell
# build
cd chain; go build -o build/pokdd.exe ./cmd/pokdd; go build -o build/perctl.exe ./cmd/perctl
# 4-validator tokenless network + acceptance test
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action test
# authority runtime updates (5 validators)
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Nodes 5 -Action authority-test
# PER lifecycle on a live network
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action per-test
# governance proposal lifecycle
powershell -ExecutionPolicy Bypass -File scripts/localnet.ps1 -Action gov-test
```

Node endpoints (index i): RPC `26657+i*100`, P2P `26656+i*100`, gRPC `9090+i*100`.

## 2. Monitoring checklist (public testnet prerequisites)

- [ ] Prometheus endpoint exposed per validator; alert on missed blocks
      (`cometbft_consensus_height`, signing errors), peer count drops, disk >80%.
- [ ] RPC health probe (`/status`) monitored externally; alert if height stalls
      for >5 minutes.
- [ ] Indexer lag and API error rates dashboarded.
- [ ] Daily validator-set diff: on-chain `x/authority` set vs. CometBFT
      `/validators` must match exactly.
- [ ] Economic anomaly watch: budget spend vs. settlement confirmations,
      dispute/refund rates (see NODE_ECONOMIC_SECURITY.md).

## 3. Incident response

1. **Height stall:** check validator peer counts and logs; if ≥1/3 power is down,
   Liveness is expected to halt — restore operators, do not restart with a
   different genesis.
2. **Validator key compromise:** governance emergency-suspends the validator
   (`x/governance` emergency), rotates the key by proposal, publishes incident.
3. **Provider compromise:** suspend provider in `x/settlement`, dispute affected
   settlements, reconcile against provider statements.
4. **Governance capture suspicion:** oversight review, timelock protects
   execution; publish all proposals/votes for audit.
5. Every incident gets a post-mortem in `docs/incidents/` (create on first use).

## 4. Multi-party key ceremony (required before public testnet)

Current devnet uses single bootstrap keys per module (`params.authority`).
Production must replace them with multi-stakeholder governance accounts:

1. Create the governance module account as authority for `x/authority`,
   `x/identity`, `x/rights`, `x/verification`, `x/sponsorship`,
   `x/settlement`, `x/economics`, `x/agent`, `x/governance`.
2. Genesis sets those params to the governance module address (no private key).
3. Validator changes then require passed governance proposals (timelocked).
4. Keep an offline, quorum-held backup of validator operator keys (HSM),
   documented per operator in their metadata hash commitments.
5. Rehearse the ceremony on devnet before any public launch; record the
   transcript hash in genesis metadata.

## 5. Public testnet gates (checklist)

- [ ] External security audit report published.
- [ ] Public explorer (see explorer/) pointed at public RPCs.
- [ ] Validator admission process published (CONSENSUS_SPEC.md §4).
- [ ] Status page + incident channel public.
- [ ] Security disclosure contact published (SECURITY.md).
- [ ] Testnet disclaimer visible: no monetary value, no guarantees.
