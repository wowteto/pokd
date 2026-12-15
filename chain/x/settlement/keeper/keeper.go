package keeper

import (
	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/settlement/types"
)

// Keeper stores settlement providers and requests. It never custodies funds.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
}

// NewKeeper creates the settlement keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec) Keeper {
	return Keeper{storeService: storeService, cdc: cdc}
}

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

func (k Keeper) setParams(ctx sdk.Context, p *types.Params) error {
	bz, err := k.cdc.Marshal(p)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ParamsKey, bz)
}

func (k Keeper) GetProvider(ctx sdk.Context, id string) (*types.ProviderRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ProviderKey(id))
	if err != nil || bz == nil {
		return nil, false, err
	}
	p := &types.ProviderRecord{}
	if err := k.cdc.Unmarshal(bz, p); err != nil {
		return nil, false, err
	}
	return p, true, nil
}

func (k Keeper) setProvider(ctx sdk.Context, p *types.ProviderRecord) error {
	bz, err := k.cdc.Marshal(p)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ProviderKey(p.ProviderId), bz)
}

func (k Keeper) GetSettlement(ctx sdk.Context, id string) (*types.SettlementRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.SettlementKey(id))
	if err != nil || bz == nil {
		return nil, false, err
	}
	s := &types.SettlementRecord{}
	if err := k.cdc.Unmarshal(bz, s); err != nil {
		return nil, false, err
	}
	return s, true, nil
}

func (k Keeper) setSettlement(ctx sdk.Context, s *types.SettlementRecord) error {
	bz, err := k.cdc.Marshal(s)
	if err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	if err := st.Set(types.SettlementKey(s.SettlementId), bz); err != nil {
		return err
	}
	// Maintain evidence-uniqueness indexes (audit R3-01/R3-02). Indexes are
	// derived state: InitGenesis rebuilds them by re-setting every record,
	// so they survive export/import (R3-10 settlement part).
	if len(s.ConfirmationHash) > 0 {
		if err := st.Set(types.ConfirmationHashKey(s.ConfirmationHash), []byte(s.SettlementId)); err != nil {
			return err
		}
	}
	if s.ProviderRef != "" {
		if err := st.Set(types.ProviderRefKey(s.ProviderId, s.ProviderRef), []byte(s.SettlementId)); err != nil {
			return err
		}
	}
	return nil
}

// settlementByConfirmationHash returns the settlement id that already used
// an evidence hash, if any.
func (k Keeper) settlementByConfirmationHash(ctx sdk.Context, hash []byte) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ConfirmationHashKey(hash))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

// settlementByProviderRef returns the settlement id that already used a
// (provider, provider_ref) pair, if any.
func (k Keeper) settlementByProviderRef(ctx sdk.Context, providerID, providerRef string) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ProviderRefKey(providerID, providerRef))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

// ConsumeSettlement atomically claims a settlement for exactly one
// obligation across all modules (audit R3-04). consumerRef is stable and
// namespaced ("economics:reward:<id>", "nodecapital:revenue:<id>",
// "rights:<id>"). Re-consuming with the same ref is idempotent; a different
// ref is rejected.
func (k Keeper) ConsumeSettlement(ctx sdk.Context, settlementID, consumerRef string) error {
	rec, found, err := k.GetSettlement(ctx, settlementID)
	if err != nil {
		return err
	}
	if !found {
		return errorsmod.Wrapf(types.ErrNotFound, "%s", settlementID)
	}
	if rec.ConsumedBy != "" && rec.ConsumedBy != consumerRef {
		return errorsmod.Wrapf(types.ErrState, "settlement already consumed by %s", rec.ConsumedBy)
	}
	if rec.ConsumedBy == consumerRef {
		return nil
	}
	rec.ConsumedBy = consumerRef
	return k.setSettlement(ctx, rec)
}

// InitGenesis writes settlement state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, p := range gs.Providers {
		if err := k.setProvider(ctx, p); err != nil {
			return err
		}
	}
	for _, s := range gs.Settlements {
		if err := k.setSettlement(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads settlement state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	st := k.storeService.OpenKVStore(ctx)
	providers := make([]*types.ProviderRecord, 0)
	it, err := st.Iterator(types.ProviderKeyPref, types.PrefixEndBytes(types.ProviderKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		p := &types.ProviderRecord{}
		if err := k.cdc.Unmarshal(it.Value(), p); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		providers = append(providers, p)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	settlements := make([]*types.SettlementRecord, 0)
	it, err = st.Iterator(types.SettlementKeyPref, types.PrefixEndBytes(types.SettlementKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		s := &types.SettlementRecord{}
		if err := k.cdc.Unmarshal(it.Value(), s); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		settlements = append(settlements, s)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	return &types.GenesisState{Params: params, Providers: providers, Settlements: settlements}, nil
}
