package keeper

import (
	"encoding/binary"

	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/rights/types"
)

// IdentityKeeper is the subset of x/identity used by rights.
type IdentityKeeper interface {
	IsActiveIssuer(ctx sdk.Context, did, profile string) (bool, error)
	IsController(ctx sdk.Context, did, addr string) (bool, error)
	GetAuthority(ctx sdk.Context) (string, error)
	HasDid(ctx sdk.Context, did string) (bool, error)
}

// SettlementKeeper is the subset of x/settlement used for right settlement.
type SettlementKeeper interface {
	GetSettlement(ctx sdk.Context, id string) (*settlementtypes.SettlementRecord, bool, error)
	GetProvider(ctx sdk.Context, id string) (*settlementtypes.ProviderRecord, bool, error)
	// ConsumeSettlement claims a settlement for exactly one obligation
	// globally (audit R3-04).
	ConsumeSettlement(ctx sdk.Context, settlementID, consumerRef string) error
}

// Keeper stores PER rights commitments and lifecycle state.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	identity     IdentityKeeper
	settlement   SettlementKeeper
}

// NewKeeper creates the rights keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, identity IdentityKeeper, settlement SettlementKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, identity: identity, settlement: settlement}
}

// InitGenesis writes the rights registry.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	paramsBz, err := k.cdc.Marshal(gs.Params)
	if err != nil {
		return err
	}
	if err := st.Set(types.ParamsKey, paramsBz); err != nil {
		return err
	}
	for _, r := range gs.Rights {
		bz, err := k.cdc.Marshal(r)
		if err != nil {
			return err
		}
		if err := st.Set(types.RightKey(r.RightsId), bz); err != nil {
			return err
		}
	}
	for _, c := range gs.Compositions {
		bz, err := k.cdc.Marshal(c)
		if err != nil {
			return err
		}
		if err := st.Set(types.CompositionKey(c.AggregateId), bz); err != nil {
			return err
		}
	}
	for _, d := range gs.Delegations {
		if err := k.setDelegation(ctx, d); err != nil {
			return err
		}
	}
	// Approvals are anti-replay state: restore them so a migrated chain
	// cannot re-count the same approvals (audit R3-10).
	for _, a := range gs.Approvals {
		if err := st.Set(types.ApprovalKey(a.RightsId, a.RuleIndex, a.Approver), []byte{1}); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads the rights registry.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	st := k.storeService.OpenKVStore(ctx)
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}

	rights := make([]*types.RightsRecord, 0)
	it, err := st.Iterator(types.RightKeyPrefix, types.PrefixEndBytes(types.RightKeyPrefix))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		r := &types.RightsRecord{}
		if err := k.cdc.Unmarshal(it.Value(), r); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		rights = append(rights, r)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}

	compositions := make([]*types.CompositionRecord, 0)
	it, err = st.Iterator(types.CompositionKeyPrefix, types.PrefixEndBytes(types.CompositionKeyPrefix))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		c := &types.CompositionRecord{}
		if err := k.cdc.Unmarshal(it.Value(), c); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		compositions = append(compositions, c)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}

	delegations := make([]*types.DelegationRecord, 0)
	it, err = st.Iterator(types.DelegationKeyPrefix, types.PrefixEndBytes(types.DelegationKeyPrefix))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		d := &types.DelegationRecord{}
		if err := k.cdc.Unmarshal(it.Value(), d); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		delegations = append(delegations, d)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}

	approvals := make([]*types.ApprovalRecord, 0)
	it, err = st.Iterator(types.ApprovalKeyPrefix, types.PrefixEndBytes(types.ApprovalKeyPrefix))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		rec, err := parseApprovalKey(it.Key())
		if err != nil {
			_ = it.Close()
			return nil, err
		}
		approvals = append(approvals, rec)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}

	return &types.GenesisState{Rights: rights, Compositions: compositions, Params: params, Delegations: delegations, Approvals: approvals}, nil
}

// parseApprovalKey decodes ApprovalKey layout:
// pref || rightsID || 0x00 || be32(ruleIndex) || 0x00 || approver
func parseApprovalKey(key []byte) (*types.ApprovalRecord, error) {
	rest := key[len(types.ApprovalKeyPrefix):]
	sep := -1
	for i, b := range rest {
		if b == 0x00 {
			sep = i
			break
		}
	}
	if sep < 0 || len(rest) < sep+1+4+1 {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "malformed approval key")
	}
	rightsID := string(rest[:sep])
	ruleIndex := binary.BigEndian.Uint32(rest[sep+1 : sep+5])
	if rest[sep+5] != 0x00 {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "malformed approval key separator")
	}
	return &types.ApprovalRecord{RightsId: rightsID, RuleIndex: ruleIndex, Approver: string(rest[sep+6:])}, nil
}

// GetRight returns a rights record by id.
func (k Keeper) GetRight(ctx sdk.Context, rightsID string) (*types.RightsRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.RightKey(rightsID))
	if err != nil || bz == nil {
		return nil, false, err
	}
	r := &types.RightsRecord{}
	if err := k.cdc.Unmarshal(bz, r); err != nil {
		return nil, false, err
	}
	return r, true, nil
}

func (k Keeper) setRight(ctx sdk.Context, r *types.RightsRecord) error {
	bz, err := k.cdc.Marshal(r)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.RightKey(r.RightsId), bz)
}

// GetComposition returns a composition record by aggregate id.
func (k Keeper) GetComposition(ctx sdk.Context, aggregateID string) (*types.CompositionRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.CompositionKey(aggregateID))
	if err != nil || bz == nil {
		return nil, false, err
	}
	c := &types.CompositionRecord{}
	if err := k.cdc.Unmarshal(bz, c); err != nil {
		return nil, false, err
	}
	return c, true, nil
}

func (k Keeper) setComposition(ctx sdk.Context, c *types.CompositionRecord) error {
	bz, err := k.cdc.Marshal(c)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.CompositionKey(c.AggregateId), bz)
}

// GetRightsByHolder returns rights whose current holder matches holderRef.
func (k Keeper) GetRightsByHolder(ctx sdk.Context, holderRef string) ([]*types.RightsRecord, error) {
	out := make([]*types.RightsRecord, 0)
	it, err := k.storeService.OpenKVStore(ctx).Iterator(types.RightKeyPrefix, types.PrefixEndBytes(types.RightKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		r := &types.RightsRecord{}
		if err := k.cdc.Unmarshal(it.Value(), r); err != nil {
			return nil, err
		}
		if r.HolderRef == holderRef {
			out = append(out, r)
		}
	}
	return out, nil
}

// GetDelegation returns a delegation record by id.
func (k Keeper) GetDelegation(ctx sdk.Context, delegationID string) (*types.DelegationRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.DelegationKey(delegationID))
	if err != nil || bz == nil {
		return nil, false, err
	}
	d := &types.DelegationRecord{}
	if err := k.cdc.Unmarshal(bz, d); err != nil {
		return nil, false, err
	}
	return d, true, nil
}

func (k Keeper) setDelegation(ctx sdk.Context, d *types.DelegationRecord) error {
	bz, err := k.cdc.Marshal(d)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.DelegationKey(d.DelegationId), bz)
}

// GetActiveDelegationFor returns an active delegation from holder to delegate
// for a right, or nil if none exists.
func (k Keeper) GetActiveDelegation(ctx sdk.Context, rightsID, delegateDID string) (*types.DelegationRecord, bool, error) {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(types.DelegationKeyPrefix, types.PrefixEndBytes(types.DelegationKeyPrefix))
	if err != nil {
		return nil, false, err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		d := &types.DelegationRecord{}
		if err := k.cdc.Unmarshal(it.Value(), d); err != nil {
			return nil, false, err
		}
		if d.RightsId == rightsID && d.DelegateDid == delegateDID && d.Status == types.DelegationActive {
			return d, true, nil
		}
	}
	return nil, false, nil
}

// GetDelegationsForRight returns all delegations for a right.
func (k Keeper) GetDelegationsForRight(ctx sdk.Context, rightsID string) ([]*types.DelegationRecord, error) {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(types.DelegationKeyPrefix, types.PrefixEndBytes(types.DelegationKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	out := make([]*types.DelegationRecord, 0)
	for ; it.Valid(); it.Next() {
		d := &types.DelegationRecord{}
		if err := k.cdc.Unmarshal(it.Value(), d); err != nil {
			return nil, err
		}
		if d.RightsId == rightsID {
			out = append(out, d)
		}
	}
	return out, nil
}

// GetParams returns the stored rights params.
func (k Keeper) GetParams(ctx sdk.Context) (*types.Params, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ParamsKey)
	if err != nil {
		return nil, err
	}
	params := &types.Params{}
	if bz != nil {
		if err := k.cdc.Unmarshal(bz, params); err != nil {
			return nil, err
		}
	}
	return params, nil
}

// GetAuthority returns the rights authority address.
func (k Keeper) GetAuthority(ctx sdk.Context) (string, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return "", err
	}
	return params.Authority, nil
}
