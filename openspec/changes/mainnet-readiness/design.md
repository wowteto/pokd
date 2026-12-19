# Design: mainnet-readiness

## Architecture & Key Changes

### 1. Chain Substrate & Upgrades (`chain/app/`, `chain/cmd/pokdd/`)
- **Coordinated upgrades (`x/upgrade`)**: Add `cosmossdk.io/x/upgrade` (`upgradetypes.StoreKey`),
  register store upgrades via `UpgradeStoreLoader`, register `AppModule` + `PreBlocker` order
  (`upgrade` first), and allow governance / upgrade authority (`MsgSoftwareUpgrade`,
  `MsgCancelUpgrade`) so validators upgrade cleanly under Cosmovisor without breaking export restarts.
- **Genesis Export Continuity (`chain/app/export.go`)**: Export active validators from
  `app.AuthorityKeeper.GetAllValidators(ctx)` as `cmttypes.GenesisValidator` records so
  exported states reflect runtime validator additions, removals, powers, and key rotations.
- **Mainnet Fee Policy & Anti-Spam**: Preserve devnet `0upokd` flag overrideability for
  local/regression scripts while providing explicit mainnet configuration defaults
  (`min_gas_prices` >= `0.0025upokd` recommended in production templates/genesis assembly,
  covered via `x/sponsorship` / `x/feegrant` allowances for onboarded users) and configurable
  fees/keyring backend in `pokdd`, `mobilegw`, and `node/home`.

### 2. Authority Rotation, Query APIs & Governance Rollback (`x/authority`, `x/identity`, `x/governance`, all modules)
- **`MsgUpdateParams` & Authority Rotation**: Add `MsgUpdateParams` + `Query/Params` to
  `authority`, `identity`, `rights`, `verification`, `sponsorship`, `economics`, `agent`,
  `nodecapital`, and `governance`; allow `x/settlement` `MsgUpdateParams` to update `Authority`
  to a valid bech32 address (e.g., `x/governance` module account or multisig) when signed by the
  existing authority.
- **Missing Query Services**: Implement `pokd.authority.v1.Query` (`Validator`, `Validators`,
  `EquivocationEvidence`, `Params`) and `pokd.identity.v1.Query` (`Issuer`, `Party`,
  `PartyByPaymentAddress`, `Params`).
- **Governance Mandate Validation & Emergency Rollback**:
  - `SubmitProposal` enforces `BodyRecord.Mandate` compatibility with `ActionType` (validator and
    parameter/upgrade actions require `protocol` mandate; ratification/oversight actions require
    `oversight`; emergency actions remain bounded to `security` body).
  - `EmergencySuspend` records a pre-action `EmergencySnapshotRecord` containing prior validator or
    settlement-pause state; expiration in `EndBlock` or rejection in `RatifyEmergency(ratified=false)`
    deterministically restores that snapshot unless superseded by an enacted normal governance action
    or equivocation removal.
  - Export and import `EligibleKey` voter snapshots in `governance/v1/genesis.proto`.
  - Support `ActionUpdateAuthorityParams` / `ActionScheduleUpgrade` / `ActionCancelUpgrade` /
    `ActionUpdateSettlementParams` execution paths.

### 3. Cross-Module Payment Binding & EVM Verification (`x/identity`, `x/settlement`, `x/economics`, `x/nodecapital`, `x/rights`, `services/settlement-adapters`)
- **Verified Payment Addresses**: Add `MsgBindPaymentAddress` on `x/identity` storing normalized
  `(rail, address)` bindings on `IssuerRecord`/`PartyRecord` plus reverse index
  `PaymentAddressKey(rail, normalizedAddr) -> did` authorized only by a controller of `did`.
- **Mutual Compatibility**:
  - `IdentityKeeper.MatchesPartyRef(ctx, did, ref)` accepts exact `did == ref` OR an explicitly bound
    normalized payment address (`0x...` EVM or PSP account) registered to `did`.
  - `x/economics.LinkRewardSettlement` verifies BOTH `MatchesPartyRef(budget.HolderDid, settlement.PayerRef)`
    AND `MatchesPartyRef(reward.ContributorDid, settlement.PayeeRef)`.
  - `x/nodecapital.LinkRevenueSettlement` verifies BOTH `MatchesPartyRef(budget.HolderDid, settlement.PayerRef)`
    AND `MatchesPartyRef(node.OperatorDid, settlement.PayeeRef)`.
  - `x/rights.SettleRight` verifies `MatchesPartyRef(right.HolderRef, settlement.PayeeRef)`.
- **Global Pause & Validation**:
  - `settlement.Params.Paused` also blocks `LinkRewardSettlement`, `MarkRewardSettled`,
    `LinkRevenueSettlement`, `MarkRevenueSettled`, and `SettleRight`.
  - Reject duplicate `Reconcile` overwrites with different `ReconciliationRef`; normalize
    currencies (`USD`, `USDC`, `EUR`, etc.); validate linked reward/rights references when set.
- **EVM Adapter (`services/settlement-adapters/evm.go`)**:
  - Enforce HTTP status 200, bounded response bodies (`4 MiB`), strict `ExpectedChainID > 0`, and
    `MinConfirmations >= 1`.
  - Add ERC-20 `Transfer(address,address,uint256)` log verification against `eth_getTransactionReceipt`
    when `asset` is a `0x...` token contract address, using `math/big` exact integers (avoiding `int64`
    wei overflow).

### 4. Sponsorship, Rights, Verification & Agent Hardening
- **`x/sponsorship`**:
  - Enforce per-account reserved-budget KV ledger (`AccountReservedBudgetKey`) across all active/suspended
    sponsors so one `upokd` balance cannot simultaneously back unlimited sponsors.
  - Synchronize `SpentTotalUpokd` against live `feegrant` spend deltas inside `GrantSponsorship` before
    calculating remaining capacity (`R3-09`).
  - Store recorded tx hashes under bounded KV keys (`UsageTxKey`) instead of an unbounded slice in
    `UsageRecord`; preserve idempotency across genesis export/import via `UsageTxRecord`.
  - Reject `RecordUsage` past `sponsor.ExpiresHeight` and enforce sponsor lifetime bounds.
- **`x/rights`**:
  - Secondary indexes `RightByHolder` and `DelegationByRight` + bounded queries.
  - Two-step `IssuerApproved` transfer (`MsgTransferRight` by holder -> `pending_transfer` -> `MsgApproveTransfer`
    by issuer controller, or single-step when signer controls both).
  - Stop inflating `ActionSeq` on `DelegateRight` and partial `ApproveRight` steps.
  - Require authority or `oversight` governance authorization for `"court"` revocations.
- **`x/verification`**:
  - Remove lexicographical tie-break bug (`"invalid|..." < "valid|..."`): require strict plurality with
    explicit tally separation; ties remain `"disputed"` or fail `valid=true` resolution.
  - Cache last 256 block hashes in `BeginBlock` and verify `block_header` `ResultHash` on-chain.
  - Track per-verifier strict monotonic nonce across tasks (`LastNonce > 0`, `msg.Nonce > lastNonce`).
  - Index task deadlines for O(expired) `EndBlock` expiration.
- **`x/agent`**:
  - Dynamically verify `identity.IsController(ctx, delegation.AgentDid, signer)` instead of stale snapshot.
  - Check `parent.ExpiresAtHeight` across full delegation chain walk.
  - Add `ChildDelegationKey(parent, child)` index replacing full `GetAllDelegations` scans on revocation.

### 5. Daemons, Reality, SDKs, Web & Mobile
- **`mobilegw`**: Durable JSON-WAL atomic state file for tasks/consumed EVM hashes/webhook events,
  serialized `txMu` around `runTx`, configurable keyring backend & fee/granter flags, release `g.mu`
  before blocking RPC/CLI calls, `http.Client{Timeout}`, minor-unit string parsing (no `float64`),
  timestamped webhook validation, and HTTP tests.
- **`evtwebhook`**: Closed-channel detection + exponential-backoff WebSocket reconnect loop, bounded
  per-subscription async worker queues, redirect disabled, signed `X-POKD-Timestamp` + `X-POKD-Signature`.
- **`node/home`**: Context timeouts on CLI calls, configurable fee/keyring flags, fail-closed startup
  for non-loopback bind without `AdminAPIKey`.
- **`services/reality`**: Register `_ "github.com/lib/pq"`, add `sync.Mutex` + atomic disk state
  to `ManualAdapter`, bind `quote.OfferID`, enforce caller-controller verification for `HumanApproved`,
  checked `int64` arithmetic, fail-closed auth on non-loopback bind + empty actor rejection.
- **`sdk/typescript`, `apps/wallet-explorer`, `explorer`, `mobile/android`**:
  - Strict bech32 checksum + `hexToBytes` validation in `wallet.js`; fee/granter tx options & query
    helpers in `tx.js`.
  - Eliminate all `.innerHTML` XSS sinks (`wallet-explorer/index.html`, `explorer/app.js`), fix
    `/cosmos.bank.v1beta1.MsgSend` typeUrl, and fix `serve.mjs` `path.relative` traversal guard.
  - Add `X-POKD-Token` support, HTTP status checks, and persistent nonce handling in Android verifier.

### 6. Production Operations & Reconciliation (`deploy/mainnet/`, `chain/cmd/reconcile`, `scripts/`)
- Multi-validator mainnet genesis ceremony script (min 5 validators, <=30% power cap, zero mock
  providers, `x/governance` authority, staged `max_settlement_amount` & `min_gas_prices`).
- Container, systemd + Cosmovisor units, Prometheus/Alertmanager rules, Grafana dashboard.
- Cross-module `reconcilectl` CLI auditing `x/settlement`, `x/economics`, `x/nodecapital`, `x/rights`.
