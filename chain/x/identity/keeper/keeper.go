package keeper

import (
	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/identity/types"
)

// Keeper stores authorized issuers. It never reads stake.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
}

// NewKeeper creates the identity keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec) Keeper {
	return Keeper{storeService: storeService, cdc: cdc}
}

// InitGenesis writes the issuer registry.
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
	for _, issuer := range gs.Issuers {
		if err := k.SetIssuer(ctx, issuer); err != nil {
			return err
		}
	}
	for _, party := range gs.Parties {
		if err := k.SetParty(ctx, party); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads the issuer registry.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	st := k.storeService.OpenKVStore(ctx)
	paramsBz, err := st.Get(types.ParamsKey)
	if err != nil {
		return nil, err
	}
	params := &types.Params{}
	if paramsBz != nil {
		if err := k.cdc.Unmarshal(paramsBz, params); err != nil {
			return nil, err
		}
	}
	it, err := st.Iterator(types.IssuerKeyPrefix, types.PrefixEndBytes(types.IssuerKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	issuers := make([]*types.IssuerRecord, 0)
	for ; it.Valid(); it.Next() {
		issuer := &types.IssuerRecord{}
		if err := k.cdc.Unmarshal(it.Value(), issuer); err != nil {
			return nil, err
		}
		issuers = append(issuers, issuer)
	}
	partyIt, err := st.Iterator(types.PartyKeyPrefix, types.PrefixEndBytes(types.PartyKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer partyIt.Close()
	parties := make([]*types.PartyRecord, 0)
	for ; partyIt.Valid(); partyIt.Next() {
		party := &types.PartyRecord{}
		if err := k.cdc.Unmarshal(partyIt.Value(), party); err != nil {
			return nil, err
		}
		parties = append(parties, party)
	}
	return &types.GenesisState{Issuers: issuers, Params: params, Parties: parties}, nil
}

// SetIssuer stores an issuer record and its payment address indexes.
func (k Keeper) SetIssuer(ctx sdk.Context, issuer *types.IssuerRecord) error {
	bz, err := k.cdc.Marshal(issuer)
	if err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	if err := st.Set(types.IssuerKey(issuer.Did), bz); err != nil {
		return err
	}
	for _, pa := range issuer.PaymentAddresses {
		r, a, err := types.NormalizePaymentAddress(pa.Rail, pa.Address)
		if err != nil {
			return err
		}
		if err := st.Set(types.PaymentAddrKey(r, a), []byte(issuer.Did)); err != nil {
			return err
		}
	}
	return nil
}

// SetParty stores a party record and its payment address indexes.
func (k Keeper) SetParty(ctx sdk.Context, party *types.PartyRecord) error {
	bz, err := k.cdc.Marshal(party)
	if err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	if err := st.Set(types.PartyKey(party.Did), bz); err != nil {
		return err
	}
	for _, pa := range party.PaymentAddresses {
		r, a, err := types.NormalizePaymentAddress(pa.Rail, pa.Address)
		if err != nil {
			return err
		}
		if err := st.Set(types.PaymentAddrKey(r, a), []byte(party.Did)); err != nil {
			return err
		}
	}
	return nil
}

// GetParty returns a party by DID.
func (k Keeper) GetParty(ctx sdk.Context, did string) (*types.PartyRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.PartyKey(did))
	if err != nil || bz == nil {
		return nil, false, err
	}
	party := &types.PartyRecord{}
	if err := k.cdc.Unmarshal(bz, party); err != nil {
		return nil, false, err
	}
	return party, true, nil
}

// HasDid reports whether did is a registered issuer or party.
func (k Keeper) HasDid(ctx sdk.Context, did string) (bool, error) {
	if _, found, err := k.GetIssuer(ctx, did); err != nil || found {
		return found, err
	}
	_, found, err := k.GetParty(ctx, did)
	return found, err
}

// GetIssuer returns an issuer by DID.
func (k Keeper) GetIssuer(ctx sdk.Context, did string) (*types.IssuerRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.IssuerKey(did))
	if err != nil || bz == nil {
		return nil, false, err
	}
	issuer := &types.IssuerRecord{}
	if err := k.cdc.Unmarshal(bz, issuer); err != nil {
		return nil, false, err
	}
	return issuer, true, nil
}

// IsActiveIssuer reports whether did exists, is active, and may use profile.
func (k Keeper) IsActiveIssuer(ctx sdk.Context, did, profile string) (bool, error) {
	issuer, found, err := k.GetIssuer(ctx, did)
	if err != nil || !found {
		return false, err
	}
	if issuer.Status != types.IssuerActive {
		return false, nil
	}
	for _, p := range issuer.Profiles {
		if p == profile {
			return true, nil
		}
	}
	return false, nil
}

// IsController reports whether addr may sign for the did, either as an issuer
// controller or as a registered party controller.
func (k Keeper) IsController(ctx sdk.Context, did, addr string) (bool, error) {
	issuer, found, err := k.GetIssuer(ctx, did)
	if err != nil {
		return false, err
	}
	if found {
		for _, controller := range issuer.ControllerAddresses {
			if controller == addr {
				return true, nil
			}
		}
	}

	st := k.storeService.OpenKVStore(ctx)
	bz, err := st.Get(types.PartyKey(did))
	if err != nil {
		return false, err
	}
	if bz != nil {
		party := &types.PartyRecord{}
		if err := k.cdc.Unmarshal(bz, party); err != nil {
			return false, err
		}
		for _, controller := range party.ControllerAddresses {
			if controller == addr {
				return true, nil
			}
		}
	}
	return false, nil
}

// GetParams returns identity module parameters.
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

// SetParams writes identity module parameters.
func (k Keeper) SetParams(ctx sdk.Context, params *types.Params) error {
	bz, err := k.cdc.Marshal(params)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ParamsKey, bz)
}

// GetAuthority returns the identity authority address.
func (k Keeper) GetAuthority(ctx sdk.Context) (string, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return "", err
	}
	return params.Authority, nil
}

// GetDidByPaymentAddress resolves a (rail, address) pair to its owning DID.
func (k Keeper) GetDidByPaymentAddress(ctx sdk.Context, rail, address string) (string, bool, error) {
	r, a, err := types.NormalizePaymentAddress(rail, address)
	if err != nil {
		return "", false, err
	}
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.PaymentAddrKey(r, a))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

// MatchesPartyRef verifies whether an external settlement ref (a DID directly
// or an explicit bound payment account such as an EVM 0x... address) belongs
// to the expected party DID.
func (k Keeper) MatchesPartyRef(ctx sdk.Context, did, ref string) (bool, error) {
	if did == "" || ref == "" {
		return false, nil
	}
	if ref == did {
		return true, nil
	}
	if types.IsEVMAddress(ref) {
		owner, found, err := k.GetDidByPaymentAddress(ctx, "evm", ref)
		if err != nil {
			return false, err
		}
		return found && owner == did, nil
	}
	issuer, found, err := k.GetIssuer(ctx, did)
	if err != nil {
		return false, err
	}
	if found {
		for _, pa := range issuer.PaymentAddresses {
			if pa != nil && pa.Address == ref {
				return true, nil
			}
		}
	}
	party, found, err := k.GetParty(ctx, did)
	if err != nil {
		return false, err
	}
	if found {
		for _, pa := range party.PaymentAddresses {
			if pa != nil && pa.Address == ref {
				return true, nil
			}
		}
	}
	return false, nil
}
