#!/usr/bin/env bash
set -euo pipefail

# Zero-mock multi-validator POKD mainnet genesis ceremony generator & validator.
MANIFEST=""
OUT_DIR="deploy/mainnet/genesis-out"
POKD_BIN="pokdd"
RECONCILE_BIN="reconcilectl"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --manifest) MANIFEST="$2"; shift 2 ;;
    --out-dir) OUT_DIR="$2"; shift 2 ;;
    --pokdd) POKD_BIN="$2"; shift 2 ;;
    --reconcilectl) RECONCILE_BIN="$2"; shift 2 ;;
    *) echo "Unknown arg: $1" >&2; exit 2 ;;
  esac
done

[[ -n "$MANIFEST" && -f "$MANIFEST" ]] || { echo "Manifest not found: $MANIFEST" >&2; exit 2; }
command -v jq >/dev/null || { echo "jq is required" >&2; exit 2; }
command -v "$POKD_BIN" >/dev/null || { echo "pokdd not found: $POKD_BIN" >&2; exit 2; }
command -v "$RECONCILE_BIN" >/dev/null || { echo "reconcilectl not found: $RECONCILE_BIN" >&2; exit 2; }

CHAIN_ID=$(jq -r '.chain_id // ""' "$MANIFEST")
AUTH_ADDR=$(jq -r '.authority_address // ""' "$MANIFEST")
MAX_BPS=$(jq -r '.max_power_bps // 3000' "$MANIFEST")
VAL_COUNT=$(jq '.validators | length' "$MANIFEST")
GOV_COUNT=$(jq '.governance_members | length' "$MANIFEST")

[[ -n "$CHAIN_ID" ]] || { echo "chain_id required in manifest" >&2; exit 1; }
[[ "$VAL_COUNT" -ge 1 ]] || { echo "Mainnet requires >= 1 validator (got $VAL_COUNT)" >&2; exit 1; }
[[ -n "$AUTH_ADDR" ]] || { echo "authority_address required in manifest" >&2; exit 1; }
[[ "$MAX_BPS" -gt 0 && "$MAX_BPS" -le 3332 ]] || { echo "max_power_bps must be 1..3332" >&2; exit 1; }

rm -rf "$OUT_DIR"
WORK_HOME="$OUT_DIR/work"
"$POKD_BIN" init ceremony-node --chain-id "$CHAIN_ID" --home "$WORK_HOME" >/dev/null

while IFS=$'\t' read -r addr coins; do
  "$POKD_BIN" genesis add-genesis-account "$addr" "$coins" --home "$WORK_HOME" >/dev/null
done < <(jq -r '.accounts[] | [.address, .coins] | @tsv' "$MANIFEST")

GEN_PATH="$WORK_HOME/config/genesis.json"
MIN_VERIFIERS=$(jq -r '.min_verifiers // 3' "$MANIFEST")
VOTING_BLOCKS=$(jq -r '.voting_period_blocks // 17280' "$MANIFEST")
TIMELOCK_BLOCKS=$(jq -r '.timelock_blocks // 3456' "$MANIFEST")
EMERG_BLOCKS=$(jq -r '.emergency_duration_blocks // 17280' "$MANIFEST")

jq --slurpfile m "$MANIFEST" \
   --arg auth "$AUTH_ADDR" \
   --argjson bps "$MAX_BPS" \
   --argjson minv "$MIN_VERIFIERS" \
   --argjson vote "$VOTING_BLOCKS" \
   --argjson tl "$TIMELOCK_BLOCKS" \
   --argjson emerg "$EMERG_BLOCKS" '
  ($m[0]) as $man |
  (if ($man.genesis_time // "") != "" then .genesis_time = $man.genesis_time else . end) |
  .app_state.authority.validators = ($man.validators | map({operator_id, consensus_pubkey, power: (.power|tostring), moniker, metadata_hash})) |
  .app_state.authority.params.max_power_bps = $bps |
  .app_state.authority.params.authority = $auth |
  .app_state.identity.params.authority = $auth |
  .app_state.rights.params.authority = $auth |
  .app_state.verification.params = {authority: $auth, epoch_length: 720, min_verifiers: $minv, max_tasks_per_block: 20} |
  .app_state.sponsorship.params = {authority: $auth, epoch_length: 720} |
  .app_state.settlement.params.authority = $auth |
  .app_state.settlement.providers = ($man.providers // []) |
  .app_state.economics.params.authority = $auth |
  .app_state.nodecapital.params.authority = $auth |
  .app_state.agent.params = {authority: $auth, epoch_length: 720} |
  .app_state.governance.params = {authority: $auth, voting_period_blocks: $vote, timelock_blocks: $tl, emergency_duration_blocks: $emerg} |
  .app_state.governance.bodies = [
    {body_id:"protocol", name:"Protocol Council", mandate:"protocol", quorum_bps:6000, threshold_bps:6667, status:"active"},
    {body_id:"security", name:"Security Committee", mandate:"security", quorum_bps:6000, threshold_bps:6667, status:"active"},
    {body_id:"oversight", name:"Oversight Board", mandate:"oversight", quorum_bps:6000, threshold_bps:6667, status:"active"}
  ] |
  .app_state.governance.members = ($man.governance_members // [])
' "$GEN_PATH" > "$GEN_PATH.tmp" && mv "$GEN_PATH.tmp" "$GEN_PATH"

"$POKD_BIN" genesis validate --home "$WORK_HOME"
cp "$GEN_PATH" "$OUT_DIR/genesis.json"
"$RECONCILE_BIN" check -genesis "$OUT_DIR/genesis.json" -out "$OUT_DIR/reconcile-report.json" >/dev/null
SHA=$(sha256sum "$OUT_DIR/genesis.json" | awk '{print $1}')
echo "$SHA" > "$OUT_DIR/genesis.sha256"
rm -rf "$WORK_HOME"
echo "MAINNET_GENESIS_READY chain=$CHAIN_ID validators=$VAL_COUNT sha256=$SHA out=$OUT_DIR/genesis.json"
