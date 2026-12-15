package keeper

import (
	"context"
	"encoding/binary"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"

	"github.com/pokd/pokd/chain/x/sponsorship/types"
)

// GrantInfo is a live feegrant allowance snapshot for outstanding accounting.
type GrantInfo struct {
	GranteeAddress  string
	SpendLimitUpokd int64
	ExpiresAtUnix   int64 // 0 = no expiry
}

// FeeGrantKeeper is the subset of x/feegrant used by sponsorship.
type FeeGrantKeeper interface {
	GrantAllowance(ctx context.Context, granter, grantee sdk.AccAddress, feeAllowance feegranttypes.FeeAllowanceI) error
	RevokeAllowance(ctx context.Context, granter, grantee sdk.AccAddress) error
	// ListAllowances returns live allowances of granter for the given
	// grantees (audit R3-09: outstanding accounting derives from real
	// feegrant state, not a stale local tracker, and survives export/import
	// via x/feegrant genesis).
	ListAllowances(ctx context.Context, granter sdk.AccAddress, grantees []sdk.AccAddress) ([]GrantInfo, error)
}

// BankKeeper is the subset of x/bank used to verify sponsor backing (R3-09).
type BankKeeper interface {
	GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin
}

// Keeper stores sponsorship budgets and accounting.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	feegrant     FeeGrantKeeper
	bank         BankKeeper
}

// NewKeeper creates the sponsorship keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, feegrant FeeGrantKeeper, bank BankKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, feegrant: feegrant, bank: bank}
}

// Epoch returns the current epoch index for a height.
func (k Keeper) Epoch(ctx sdk.Context) uint64 {
	params, err := k.GetParams(ctx)
	if err != nil || params.EpochLength <= 0 {
		return 0
	}
	height := ctx.BlockHeight()
	if height < 0 {
		return 0
	}
	return uint64(height) / uint64(params.EpochLength) // #nosec G115 -- height checked non-negative; EpochLength checked positive above
}

// GetParams returns sponsorship params.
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

// GetSponsor returns a sponsor by id.
func (k Keeper) GetSponsor(ctx sdk.Context, id string) (*types.SponsorRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.SponsorKey(id))
	if err != nil || bz == nil {
		return nil, false, err
	}
	s := &types.SponsorRecord{}
	if err := k.cdc.Unmarshal(bz, s); err != nil {
		return nil, false, err
	}
	return s, true, nil
}

func (k Keeper) setSponsor(ctx sdk.Context, s *types.SponsorRecord) error {
	bz, err := k.cdc.Marshal(s)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.SponsorKey(s.SponsorId), bz)
}

// GetUsage returns epoch usage for a sponsor.
func (k Keeper) GetUsage(ctx sdk.Context, id string, epoch uint64) (*types.UsageRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.UsageKey(id, epoch))
	if err != nil || bz == nil {
		return &types.UsageRecord{SponsorId: id, Epoch: epoch}, false, err
	}
	u := &types.UsageRecord{}
	if err := k.cdc.Unmarshal(bz, u); err != nil {
		return nil, false, err
	}
	return u, true, nil
}

func (k Keeper) setUsage(ctx sdk.Context, u *types.UsageRecord) error {
	bz, err := k.cdc.Marshal(u)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.UsageKey(u.SponsorId, u.Epoch), bz)
}

// grantOutstanding returns the outstanding feegrant limit tracked for
// (sponsor, grantee) — zero if none (audit F-11).
func (k Keeper) grantOutstanding(ctx sdk.Context, sponsorID, grantee string) (int64, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.GrantKey(sponsorID, grantee))
	if err != nil || bz == nil {
		return 0, err
	}
	if len(bz) != 8 {
		return 0, nil
	}
	return int64(binary.BigEndian.Uint64(bz)), nil // #nosec G115 -- values written by setGrantOutstanding from validated non-negative spend limits
}

func (k Keeper) setGrantOutstanding(ctx sdk.Context, sponsorID, grantee string, amount, expiryUnix int64) error {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], uint64(amount))     // #nosec G115 -- amount is a validated non-negative spend limit (bit-pattern encoding)
	binary.BigEndian.PutUint64(b[8:], uint64(expiryUnix)) // #nosec G115 -- unix expiry, non-negative by validation
	return k.storeService.OpenKVStore(ctx).Set(types.GrantKey(sponsorID, grantee), b[:])
}

func (k Keeper) deleteGrantOutstanding(ctx sdk.Context, sponsorID, grantee string) error {
	return k.storeService.OpenKVStore(ctx).Delete(types.GrantKey(sponsorID, grantee))
}

// liveOutstanding derives outstanding allowances from live x/feegrant state
// (audit R3-09): expired allowances no longer count, consumed/revoked ones
// disappear automatically, and the derivation survives export/import because
// x/feegrant allowances are part of exported genesis. Returns total and a
// per-grantee map of unexpired limits.
func (k Keeper) liveOutstanding(ctx sdk.Context, sponsor *types.SponsorRecord) (int64, map[string]int64, error) {
	granter, err := sdk.AccAddressFromBech32(sponsor.AccountAddress)
	if err != nil {
		return 0, nil, err
	}
	granteeAddrs := make([]sdk.AccAddress, 0, len(sponsor.Grantees))
	for _, g := range sponsor.Grantees {
		if addr, err := sdk.AccAddressFromBech32(g); err == nil {
			granteeAddrs = append(granteeAddrs, addr)
		}
	}
	grants, err := k.feegrant.ListAllowances(ctx, granter, granteeAddrs)
	if err != nil {
		return 0, nil, err
	}
	now := ctx.BlockTime().Unix()
	var total int64
	perGrantee := map[string]int64{}
	for _, g := range grants {
		if g.ExpiresAtUnix > 0 && g.ExpiresAtUnix <= now {
			continue // expired: no longer outstanding
		}
		if g.SpendLimitUpokd < 0 {
			continue
		}
		// Overflow-checked accumulation against the sponsor budget scale.
		if g.SpendLimitUpokd > sponsor.BudgetUpokd-total && total >= 0 {
			// Sum already exceeds any sane budget; cap reporting at budget
			// scale — the grant-time available computation will reject.
			total = sponsor.BudgetUpokd
			perGrantee[g.GranteeAddress] += g.SpendLimitUpokd
			continue
		}
		total += g.SpendLimitUpokd
		perGrantee[g.GranteeAddress] += g.SpendLimitUpokd
	}
	return total, perGrantee, nil
}

// InitGenesis writes the sponsorship state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, s := range gs.Sponsors {
		if err := k.setSponsor(ctx, s); err != nil {
			return err
		}
		// Rebuild the outstanding-grant audit trail from live feegrant state
		// (audit R3-10). Grant-time caps derive live anyway; this keeps the
		// KV record consistent after import. Best-effort: feegrant genesis
		// may import after sponsorship depending on module order.
		if k.feegrant != nil {
			if granter, err := sdk.AccAddressFromBech32(s.AccountAddress); err == nil {
				granteeAddrs := make([]sdk.AccAddress, 0, len(s.Grantees))
				for _, g := range s.Grantees {
					if addr, err := sdk.AccAddressFromBech32(g); err == nil {
						granteeAddrs = append(granteeAddrs, addr)
					}
				}
				if grants, err := k.feegrant.ListAllowances(ctx, granter, granteeAddrs); err == nil {
					for _, g := range grants {
						_ = k.setGrantOutstanding(ctx, s.SponsorId, g.GranteeAddress, g.SpendLimitUpokd, g.ExpiresAtUnix)
					}
				}
			}
		}
	}
	for _, u := range gs.Usages {
		if err := k.setUsage(ctx, u); err != nil {
			return err
		}
		// Rebuild usage-tx idempotency index (audit R3-10).
		for _, txHash := range u.TxHashes {
			if err := k.storeService.OpenKVStore(ctx).Set(types.UsageTxKey(u.SponsorId, txHash), []byte{1}); err != nil {
				return err
			}
		}
	}
	return nil
}

// ExportGenesis reads the sponsorship state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	st := k.storeService.OpenKVStore(ctx)
	sponsors := make([]*types.SponsorRecord, 0)
	it, err := st.Iterator(types.SponsorKeyPref, types.PrefixEndBytes(types.SponsorKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		s := &types.SponsorRecord{}
		if err := k.cdc.Unmarshal(it.Value(), s); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		sponsors = append(sponsors, s)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	usages := make([]*types.UsageRecord, 0)
	it, err = st.Iterator(types.UsageKeyPref, types.PrefixEndBytes(types.UsageKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		u := &types.UsageRecord{}
		if err := k.cdc.Unmarshal(it.Value(), u); err != nil {
			_ = it.Close() // original unmarshal error takes precedence
			return nil, err
		}
		usages = append(usages, u)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	return &types.GenesisState{Params: params, Sponsors: sponsors, Usages: usages}, nil
}

// GrantFeeAllowance is implemented by the real feegrant keeper in app wiring via
// an adapter; see keeper/feegrant_adapter.go.
