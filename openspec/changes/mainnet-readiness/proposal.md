# Proposal: mainnet-readiness

## Why

POKD L1 (`main` @ `08642c3` + `feat/integrate-pokd-reality-per` @ `608f0ff`) has core protocol modules,
PER canonical primitives, settlement adapters, gateways, mobile/desktop SDKs, and the off-chain
Reality engine, but still contains critical engineering blockers, Round-3 audit residuals,
cross-module incompatibilities, and missing production infrastructure before public mainnet readiness:

1. **Substrate & Upgradeability**: Missing `x/upgrade` coordinated binary upgrade path;
   `ExportAppStateAndValidators` drops live `x/authority` consensus validators (`Validators: nil`);
   zero-fee default `MinGasPrices` permits state-spam; missing `Query` services for `x/identity`
   and `x/authority`.
2. **Governance & Authority Control**: `MsgUpdateParams` and controlled `Params.Authority` rotation
   to a multisig / `x/governance` module account are missing across modules (`x/settlement` forbids
   rotating authority); `x/governance` `EmergencySuspend` never rolls back state upon sunset or
   rejection, `SubmitProposal` does not validate body mandates, and `ExportGenesis`/`InitGenesis`
   drops eligible-voter snapshots.
3. **Cross-Module Funds & Settlement Safety**:
   - `mobilegw` `/evm/confirm` requires `0x...` EVM addresses while `x/economics`, `x/nodecapital`,
     and `x/rights` require `did:pokd:...` refs, breaking EVM settlement end-to-end;
   - `x/economics` and `x/nodecapital` never verify `settlement.PayeeRef`;
   - `services/settlement-adapters/evm.go` verifies native ETH `int64` wei only and lacks ERC-20
     `Transfer` log verification and strict HTTP status/body bounds;
   - `settlement.Params.Paused` does not block downstream `Link*`, `Mark*Settled`, or `SettleRight`;
   - `x/sponsorship` allows multi-sponsor double-backing from one balance, leaks re-grant capacity on
     spent `feegrant` allowances (R3-09), stores unbounded `TxHashes` slices inside `UsageRecord`,
     and ignores `ExpiresHeight` in `RecordUsage`.
4. **Protocol Bugs & O(N) Gas Bombs**:
   - `x/rights`: full KV scans in `GetRightsByHolder`/`GetDelegationsForRight`, broken distinct-party
     `IssuerApproved` transfer, `ActionSeq` inflation on delegation/partial approval, unauthenticated
     `"court"` revoker stub;
   - `x/verification`: tie-breaker favors `"invalid"` lexicographically in `ResolveDispute`, missing
     on-chain `block_header` hash validation, missing per-verifier monotonic nonce check, missing
     task expiry `EndBlock`;
   - `x/agent`: stale `ControllerAddress` snapshot check, missing parent expiry check during
     ancestor traversal, full KV scan on cascade revocation;
   - Unbounded query scans across modules.
5. **Relayers, Daemons, Reality, Mobile & Frontends**:
   - `mobilegw` uses volatile in-memory state, unsynchronized CLI `pokdd` sequences, hardcoded
     `--keyring-backend test` & `0upokd`, lossy `float64` parsing, missing HTTP timeouts, and global
     mutex hold over blocking CLI calls;
   - `evtwebhook` blocks WebSocket reads up to 62s per delivery and lacks channel-close detection &
     reconnect;
   - `node/home` lacks command timeouts, configurable fees, and fail-closed non-loopback auth;
   - `apps/wallet-explorer` and `explorer` contain raw `.innerHTML` XSS, wrong `MsgSend` typeUrl, and
     prefix-bypass path check in `serve.mjs`;
   - `sdk/typescript/wallet.js` skips bech32 checksum validation;
   - `services/reality` lacks PostgreSQL driver registration, locks in `ManualAdapter`, authenticates
     `human_approved` from caller payload, skips `quote.OfferID` bind, and allows integer overflow.
6. **Production Operations**: Missing mainnet genesis assembly script (zero mock providers, multisig &
   `x/governance` authority), container/systemd/Cosmovisor units, Prometheus/Alertmanager rules, and
   cross-module reconciliation CLI.

## What Changes

- Wire `x/upgrade` (with store loader + governance plan scheduling/cancellation), real validator set
  export in `ExportAppStateAndValidators`, and explicit non-zero fee/feegrant spam protection.
- Add `MsgUpdateParams` (supporting authority rotation), `Query` services (`x/authority`,
  `x/identity`), mandate validation, real `EmergencySuspend` rollback snapshots, and eligible-voter
  genesis persistence in `x/governance`.
- Add verified controller-signed `payment_refs` bindings on `x/identity` (`MsgBindPaymentAddress`)
  + cross-module payer/payee matching (`x/economics`, `x/nodecapital`, `x/rights`), extend global
  pause checks to downstream handlers, add ERC-20 `Transfer` log + strict HTTP verification to
  `services/settlement-adapters/evm.go`.
- Fix `x/sponsorship` per-account budget reservation, `feegrant` spend synchronization, bounded KV tx
  keys, and expiry enforcement.
- Fix `x/rights`, `x/verification`, and `x/agent` secondary indexes, dispute tie-breaking, block-hash
  window verification, monotonic verifier nonces, deadline `EndBlock`, two-step `IssuerApproved`
  transfer, and query pagination caps.
- Harden `mobilegw`, `evtwebhook`, `node/home`, `services/reality`, `sdk/typescript`, `apps/wallet-explorer`,
  `explorer`, and Android verifier config/headers.
- Add `reconcilectl` CLI and `deploy/mainnet/` (multi-validator genesis ceremony, Docker/systemd +
  Cosmovisor, Prometheus/Alertmanager/Grafana monitoring).

## Honesty Invariant

External human/legal/hardware gates (`S1/S2` independent audits, `C1/C2` multi-party hardware
key ceremony & independent operators, physical `M3/M5` Android telemetry, `L2/L4/L5/L6` legal
sign-offs) remain explicitly `BLOCKED` until executed outside the repository.
