package keeper

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sort"

	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/authority/types"
)

// Keeper manages the authorized validator set. It never reads stake.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
}

// NewKeeper creates the authority keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec) Keeper {
	return Keeper{storeService: storeService, cdc: cdc}
}

// --- params ---

// GetParams returns the stored authority parameters.
func (k Keeper) GetParams(ctx sdk.Context) (*types.Params, error) {
	st := k.storeService.OpenKVStore(ctx)
	bz, err := st.Get(types.ParamsKey)
	if err != nil {
		return nil, err
	}
	if bz == nil {
		return types.DefaultParams(), nil
	}
	params := &types.Params{}
	if err := k.cdc.Unmarshal(bz, params); err != nil {
		return nil, fmt.Errorf("authority: decode params: %w", err)
	}
	return params, nil
}

func (k Keeper) setParams(ctx sdk.Context, params *types.Params) error {
	bz, err := k.cdc.Marshal(params)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ParamsKey, bz)
}

// --- validators ---

// GetValidator returns a validator record by operator id.
func (k Keeper) GetValidator(ctx sdk.Context, operatorID string) (*types.ValidatorRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ValidatorKey(operatorID))
	if err != nil {
		return nil, false, err
	}
	if bz == nil {
		return nil, false, nil
	}
	v := &types.ValidatorRecord{}
	if err := k.cdc.Unmarshal(bz, v); err != nil {
		return nil, false, err
	}
	return v, true, nil
}

// GetOperatorByPubkey resolves a consensus pubkey to an operator id.
func (k Keeper) GetOperatorByPubkey(ctx sdk.Context, pubkey []byte) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.PubkeyIndexKey(pubkey))
	if err != nil {
		return "", false, err
	}
	return string(bz), bz != nil, err
}

// GetAllValidators returns every validator record ordered by operator id.
func (k Keeper) GetAllValidators(ctx sdk.Context) ([]*types.ValidatorRecord, error) {
	st := k.storeService.OpenKVStore(ctx)
	it, err := st.Iterator(types.ValidatorKeyPrefix, types.PrefixEndBytes(types.ValidatorKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	validators := make([]*types.ValidatorRecord, 0)
	for ; it.Valid(); it.Next() {
		v := &types.ValidatorRecord{}
		if err := k.cdc.Unmarshal(it.Value(), v); err != nil {
			return nil, err
		}
		validators = append(validators, v)
	}
	sort.Slice(validators, func(i, j int) bool { return validators[i].OperatorId < validators[j].OperatorId })
	return validators, nil
}

func (k Keeper) setValidator(ctx sdk.Context, v *types.ValidatorRecord) error {
	st := k.storeService.OpenKVStore(ctx)
	bz, err := k.cdc.Marshal(v)
	if err != nil {
		return err
	}
	return st.Set(types.ValidatorKey(v.OperatorId), bz)
}

func (k Keeper) deleteValidator(ctx sdk.Context, operatorID string) error {
	return k.storeService.OpenKVStore(ctx).Delete(types.ValidatorKey(operatorID))
}

// --- equivocation evidence (C6) ---

func (k Keeper) setEvidence(ctx sdk.Context, ev *types.EquivocationEvidenceRecord) error {
	bz, err := k.cdc.Marshal(ev)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.EquivocationKey(ev.EvidenceId), bz)
}

// GetEvidence returns an evidence record by id.
func (k Keeper) GetEvidence(ctx sdk.Context, evidenceID string) (*types.EquivocationEvidenceRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.EquivocationKey(evidenceID))
	if err != nil || bz == nil {
		return nil, false, err
	}
	ev := &types.EquivocationEvidenceRecord{}
	if err := k.cdc.Unmarshal(bz, ev); err != nil {
		return nil, false, err
	}
	return ev, true, nil
}

// GetAllEvidence returns every recorded evidence record.
func (k Keeper) GetAllEvidence(ctx sdk.Context) ([]*types.EquivocationEvidenceRecord, error) {
	st := k.storeService.OpenKVStore(ctx)
	it, err := st.Iterator(types.EquivocationKeyPrefix, types.PrefixEndBytes(types.EquivocationKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	out := make([]*types.EquivocationEvidenceRecord, 0)
	for ; it.Valid(); it.Next() {
		ev := &types.EquivocationEvidenceRecord{}
		if err := k.cdc.Unmarshal(it.Value(), ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EvidenceId < out[j].EvidenceId })
	return out, nil
}

func (k Keeper) validateSet(ctx sdk.Context, validators []*types.ValidatorRecord) (*types.Params, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	gs := &types.GenesisState{Validators: validators, Params: params}
	if err := gs.Validate(); err != nil {
		return nil, err
	}
	return params, nil
}

// --- genesis ---

// InitGenesis validates and stores the validator set, returning the CometBFT
// validator updates for InitChain.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) ([]abci.ValidatorUpdate, error) {
	if err := gs.Validate(); err != nil {
		return nil, err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return nil, err
	}

	st := k.storeService.OpenKVStore(ctx)
	updates := make([]abci.ValidatorUpdate, 0, len(gs.Validators))
	for _, v := range gs.Validators {
		bz, err := k.cdc.Marshal(v)
		if err != nil {
			return nil, err
		}
		if err := st.Set(types.ValidatorKey(v.OperatorId), bz); err != nil {
			return nil, err
		}
		if err := st.Set(types.PubkeyIndexKey(v.ConsensusPubkey), []byte(v.OperatorId)); err != nil {
			return nil, err
		}
		if err := st.Set(types.AppliedPowerKey(v.ConsensusPubkey), encodePower(v.Power)); err != nil {
			return nil, err
		}
		updates = append(updates, abci.Ed25519ValidatorUpdate(v.ConsensusPubkey, v.Power))
	}
	for _, ev := range gs.EquivocationEvidence {
		if err := k.setEvidence(ctx, ev); err != nil {
			return nil, err
		}
	}

	sortUpdates(updates)
	return updates, nil
}

// ExportGenesis reconstructs the authority genesis state from the store.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return nil, err
	}
	evidence, err := k.GetAllEvidence(ctx)
	if err != nil {
		return nil, err
	}
	return &types.GenesisState{Validators: validators, Params: params, EquivocationEvidence: evidence}, nil
}

// --- end blocker ---

// EndBlock reconciles the desired validator set with the set last sent to
// CometBFT and returns the difference as validator updates.
func (k Keeper) EndBlock(ctx context.Context) ([]abci.ValidatorUpdate, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	validators, err := k.GetAllValidators(sdkCtx)
	if err != nil {
		return nil, err
	}
	st := k.storeService.OpenKVStore(sdkCtx)

	desired := make(map[string]int64, len(validators))
	for _, v := range validators {
		desired[string(v.ConsensusPubkey)] = v.Power
	}

	applied, err := k.getAppliedPowers(sdkCtx)
	if err != nil {
		return nil, err
	}

	updates := make([]abci.ValidatorUpdate, 0)
	changed := false
	for pubkey, power := range desired {
		if applied[pubkey] != power {
			updates = append(updates, abci.Ed25519ValidatorUpdate([]byte(pubkey), power))
			changed = true
		}
	}
	for pubkey := range applied {
		if _, ok := desired[pubkey]; !ok {
			updates = append(updates, abci.Ed25519ValidatorUpdate([]byte(pubkey), 0))
			changed = true
		}
	}

	if changed {
		for pubkey := range applied {
			if _, ok := desired[pubkey]; !ok {
				if err := st.Delete(types.AppliedPowerKey([]byte(pubkey))); err != nil {
					return nil, err
				}
			}
		}
		for pubkey, power := range desired {
			if err := st.Set(types.AppliedPowerKey([]byte(pubkey)), encodePower(power)); err != nil {
				return nil, err
			}
		}
	}

	sortUpdates(updates)
	return updates, nil
}

func (k Keeper) getAppliedPowers(ctx sdk.Context) (map[string]int64, error) {
	st := k.storeService.OpenKVStore(ctx)
	it, err := st.Iterator(types.AppliedPowerKeyPrefix, types.PrefixEndBytes(types.AppliedPowerKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	powers := make(map[string]int64)
	for ; it.Valid(); it.Next() {
		key := it.Key()
		pubkey := key[len(types.AppliedPowerKeyPrefix):]
		powers[string(pubkey)] = decodePower(it.Value())
	}
	return powers, nil
}

// --- authorized updates ---

// checkAuthority rejects messages not signed by the configured authority.
func (k Keeper) checkAuthority(ctx sdk.Context, authority string) error {
	params, err := k.GetParams(ctx)
	if err != nil {
		return err
	}
	if authority != params.Authority {
		return errorsmod.Wrapf(types.ErrUnauthorized, "expected %s, got %s", params.Authority, authority)
	}
	return nil
}

// AddValidator admits a new validator to the desired set.
func (k Keeper) AddValidator(ctx sdk.Context, msg *types.MsgAddValidator) error {
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	if _, found, err := k.GetValidator(ctx, msg.OperatorId); err != nil {
		return err
	} else if found {
		return errorsmod.Wrapf(types.ErrDuplicate, "operator %s already exists", msg.OperatorId)
	}
	if op, found, err := k.GetOperatorByPubkey(ctx, msg.ConsensusPubkey); err != nil {
		return err
	} else if found {
		return errorsmod.Wrapf(types.ErrDuplicate, "consensus key already belongs to %s", op)
	}

	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return err
	}
	record := &types.ValidatorRecord{
		OperatorId:      msg.OperatorId,
		ConsensusPubkey: msg.ConsensusPubkey,
		Power:           msg.Power,
		Moniker:         msg.Moniker,
		MetadataHash:    msg.MetadataHash,
	}
	if _, err := k.validateSet(ctx, append(validators, record)); err != nil {
		return err
	}

	if err := k.setValidator(ctx, record); err != nil {
		return err
	}
	if err := k.storeService.OpenKVStore(ctx).Set(types.PubkeyIndexKey(record.ConsensusPubkey), []byte(record.OperatorId)); err != nil {
		return err
	}
	emit(ctx, types.EventValidatorAdded,
		sdk.NewAttribute(types.AttributeOperatorID, record.OperatorId),
		sdk.NewAttribute(types.AttributePubkey, fmt.Sprintf("%X", record.ConsensusPubkey)),
		sdk.NewAttribute(types.AttributePower, fmt.Sprintf("%d", record.Power)),
	)
	return nil
}

// RemoveValidator removes a validator from the desired set. CometBFT receives a
// power-0 update in EndBlock.
func (k Keeper) RemoveValidator(ctx sdk.Context, msg *types.MsgRemoveValidator) error {
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	record, found, err := k.GetValidator(ctx, msg.OperatorId)
	if err != nil {
		return err
	}
	if !found {
		return errorsmod.Wrapf(types.ErrNotFound, "operator %s", msg.OperatorId)
	}
	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return err
	}
	remaining := make([]*types.ValidatorRecord, 0, len(validators)-1)
	for _, v := range validators {
		if v.OperatorId != msg.OperatorId {
			remaining = append(remaining, v)
		}
	}
	if _, err := k.validateSet(ctx, remaining); err != nil {
		return err
	}
	if err := k.deleteValidator(ctx, msg.OperatorId); err != nil {
		return err
	}
	if err := k.storeService.OpenKVStore(ctx).Delete(types.PubkeyIndexKey(record.ConsensusPubkey)); err != nil {
		return err
	}
	emit(ctx, types.EventValidatorRemoved,
		sdk.NewAttribute(types.AttributeOperatorID, record.OperatorId),
		sdk.NewAttribute(types.AttributePubkey, fmt.Sprintf("%X", record.ConsensusPubkey)),
	)
	return nil
}

// UpdateValidatorPower changes an existing validator's power.
func (k Keeper) UpdateValidatorPower(ctx sdk.Context, msg *types.MsgUpdateValidatorPower) error {
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	record, found, err := k.GetValidator(ctx, msg.OperatorId)
	if err != nil {
		return err
	}
	if !found {
		return errorsmod.Wrapf(types.ErrNotFound, "operator %s", msg.OperatorId)
	}
	oldPower := record.Power
	record.Power = msg.Power

	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return err
	}
	for i, v := range validators {
		if v.OperatorId == record.OperatorId {
			validators[i] = record
		}
	}
	if _, err := k.validateSet(ctx, validators); err != nil {
		return err
	}
	if err := k.setValidator(ctx, record); err != nil {
		return err
	}
	emit(ctx, types.EventPowerUpdated,
		sdk.NewAttribute(types.AttributeOperatorID, record.OperatorId),
		sdk.NewAttribute(types.AttributePower, fmt.Sprintf("%d->%d", oldPower, record.Power)),
	)
	return nil
}

// RotateConsensusKey replaces a validator's consensus key.
func (k Keeper) RotateConsensusKey(ctx sdk.Context, msg *types.MsgRotateConsensusKey) error {
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	if len(msg.NewConsensusPubkey) != 32 {
		return errorsmod.Wrapf(types.ErrInvalidValidator, "consensus pubkey must be 32 bytes, got %d", len(msg.NewConsensusPubkey))
	}
	record, found, err := k.GetValidator(ctx, msg.OperatorId)
	if err != nil {
		return err
	}
	if !found {
		return errorsmod.Wrapf(types.ErrNotFound, "operator %s", msg.OperatorId)
	}
	if op, found, err := k.GetOperatorByPubkey(ctx, msg.NewConsensusPubkey); err != nil {
		return err
	} else if found {
		return errorsmod.Wrapf(types.ErrDuplicate, "consensus key already belongs to %s", op)
	}

	oldPubkey := record.ConsensusPubkey
	record.ConsensusPubkey = msg.NewConsensusPubkey
	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return err
	}
	for i, v := range validators {
		if v.OperatorId == record.OperatorId {
			validators[i] = record
		}
	}
	if _, err := k.validateSet(ctx, validators); err != nil {
		return err
	}
	if err := k.setValidator(ctx, record); err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	if err := st.Delete(types.PubkeyIndexKey(oldPubkey)); err != nil {
		return err
	}
	if err := st.Set(types.PubkeyIndexKey(record.ConsensusPubkey), []byte(record.OperatorId)); err != nil {
		return err
	}
	emit(ctx, types.EventKeyRotated,
		sdk.NewAttribute(types.AttributeOperatorID, record.OperatorId),
		sdk.NewAttribute(types.AttributePubkey, fmt.Sprintf("%X->%X", oldPubkey, record.ConsensusPubkey)),
	)
	return nil
}

// RecordEquivocationEvidence stores cryptographic double-signing evidence
// for an operator (C6). Authority-only. Recording evidence does not remove
// the validator by itself: the authority removes the operator via the normal
// removal path citing this evidence id (detect -> record -> remove).
func (k Keeper) RecordEquivocationEvidence(ctx sdk.Context, msg *types.MsgRecordEquivocationEvidence) (string, error) {
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return "", err
	}
	if _, found, err := k.GetValidator(ctx, msg.OperatorId); err != nil {
		return "", err
	} else if !found {
		return "", errorsmod.Wrapf(types.ErrNotFound, "operator %s", msg.OperatorId)
	}
	record := &types.EquivocationEvidenceRecord{
		EvidenceId:     types.EquivocationEvidenceID(msg.OperatorId, msg.Height, msg.Round, msg.VoteAHash, msg.VoteBHash),
		OperatorId:     msg.OperatorId,
		Height:         msg.Height,
		Round:          msg.Round,
		VoteAHash:      msg.VoteAHash,
		VoteBHash:      msg.VoteBHash,
		RecordedHeight: ctx.BlockHeight(),
	}
	if err := record.Validate(); err != nil {
		return "", errorsmod.Wrap(types.ErrInvalidEvidence, err.Error())
	}
	if _, found, err := k.GetEvidence(ctx, record.EvidenceId); err != nil {
		return "", err
	} else if found {
		return "", errorsmod.Wrapf(types.ErrDuplicate, "evidence %s", record.EvidenceId)
	}
	if err := k.setEvidence(ctx, record); err != nil {
		return "", err
	}
	emit(ctx, types.EventEquivocation,
		sdk.NewAttribute(types.AttributeEvidenceID, record.EvidenceId),
		sdk.NewAttribute(types.AttributeOperatorID, record.OperatorId),
		sdk.NewAttribute("height", fmt.Sprintf("%d", record.Height)),
		sdk.NewAttribute("round", fmt.Sprintf("%d", record.Round)),
	)
	return record.EvidenceId, nil
}

// UpdateParams updates authority operational parameters; authority rotation
// requires MsgRotateAuthority so operational updates cannot sneakily reassign authority.
func (k Keeper) UpdateParams(ctx sdk.Context, msg *types.MsgUpdateParams) error {
	if msg == nil || msg.Params == nil {
		return errorsmod.Wrap(types.ErrInvalidParams, "params are required")
	}
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	current, err := k.GetParams(ctx)
	if err != nil {
		return err
	}
	if msg.Params.Authority != current.Authority {
		return errorsmod.Wrap(types.ErrInvalidParams, "params.authority must equal current authority; use RotateAuthority")
	}
	if err := msg.Params.Validate(); err != nil {
		return errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	validators, err := k.GetAllValidators(ctx)
	if err != nil {
		return err
	}
	gs := &types.GenesisState{Validators: validators, Params: msg.Params}
	if err := gs.Validate(); err != nil {
		return errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	if err := k.setParams(ctx, msg.Params); err != nil {
		return err
	}
	emit(ctx, "authority_params_updated",
		sdk.NewAttribute("authority", msg.Params.Authority),
		sdk.NewAttribute("max_power_bps", fmt.Sprintf("%d", msg.Params.MaxPowerBps)),
	)
	return nil
}

// RotateAuthority transfers authority ownership to a confirmed new bech32 address.
func (k Keeper) RotateAuthority(ctx sdk.Context, msg *types.MsgRotateAuthority) error {
	if msg == nil {
		return errorsmod.Wrap(types.ErrInvalidParams, "message is required")
	}
	if err := k.checkAuthority(ctx, msg.Authority); err != nil {
		return err
	}
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority {
		return errorsmod.Wrap(types.ErrInvalidParams, "new_authority and confirm_new_authority must match and be non-empty")
	}
	if msg.NewAuthority == msg.Authority {
		return errorsmod.Wrap(types.ErrInvalidParams, "new_authority equals current authority")
	}
	if _, err := sdk.AccAddressFromBech32(msg.NewAuthority); err != nil {
		return errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	current, err := k.GetParams(ctx)
	if err != nil {
		return err
	}
	next := &types.Params{
		MaxPowerBps: current.MaxPowerBps,
		Authority:   msg.NewAuthority,
	}
	if err := next.Validate(); err != nil {
		return errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	if err := k.setParams(ctx, next); err != nil {
		return err
	}
	emit(ctx, "authority_rotated",
		sdk.NewAttribute("old_authority", msg.Authority),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	)
	return nil
}

// --- helpers ---

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}

// encodePower stores a validator power as 8-byte big-endian. Powers reaching
// this function are validated to [1, MaxValidatorPower] at genesis and in the
// keeper update paths; the conversion is a bit-pattern encoding, round-tripped
// by decodePower.
func encodePower(power int64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, uint64(power)) // #nosec G115 -- power validated to [1, MaxValidatorPower] before reaching here
	return bz
}

func decodePower(bz []byte) int64 {
	// Values are written only by encodePower from this module's own store.
	return int64(binary.BigEndian.Uint64(bz)) // #nosec G115 -- bit-pattern decode of encodePower output
}

func sortUpdates(updates []abci.ValidatorUpdate) {
	sort.Slice(updates, func(i, j int) bool {
		return bytes.Compare(updates[i].PubKey.GetEd25519(), updates[j].PubKey.GetEd25519()) < 0
	})
}
