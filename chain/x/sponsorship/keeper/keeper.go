package keeper

import (
	"context"
	"encoding/binary"
	"strings"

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

// grantOutstanding returns the last tracked feegrant limit baseline for
// (sponsor, grantee) — zero if none (audit F-11).
func (k Keeper) grantOutstanding(ctx sdk.Context, sponsorID, grantee string) (int64, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.GrantKey(sponsorID, grantee))
	if err != nil || bz == nil {
		return 0, err
	}
	if len(bz) < 8 {
		return 0, nil
	}
	return int64(binary.BigEndian.Uint64(bz[:8])), nil // #nosec G115 -- values written by setGrantOutstanding from validated non-negative spend limits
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

func (k Keeper) GetAccountReserved(ctx sdk.Context, accountAddress string) (int64, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.AccountReservedKey(accountAddress))
	if err != nil || len(bz) != 8 {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(bz)), nil // #nosec G115 -- non-negative reserved budget encoded via setAccountReserved
}

func (k Keeper) setAccountReserved(ctx sdk.Context, accountAddress string, amount int64) error {
	if amount < 0 {
		amount = 0
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(amount)) // #nosec G115 -- non-negative reserved budget
	return k.storeService.OpenKVStore(ctx).Set(types.AccountReservedKey(accountAddress), b[:])
}

func (k Keeper) addAccountReserved(ctx sdk.Context, accountAddress string, delta int64) error {
	cur, err := k.GetAccountReserved(ctx, accountAddress)
	if err != nil {
		return err
	}
	return k.setAccountReserved(ctx, accountAddress, cur+delta)
}

func (k Keeper) releaseAccountReserved(ctx sdk.Context, accountAddress string, delta int64) error {
	if delta <= 0 {
		return nil
	}
	cur, err := k.GetAccountReserved(ctx, accountAddress)
	if err != nil {
		return err
	}
	next := cur - delta
	if next < 0 {
		next = 0
	}
	return k.setAccountReserved(ctx, accountAddress, next)
}

func (k Keeper) GetSyncedFeeSpent(ctx sdk.Context, sponsorID string) (int64, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.SyncedFeeKey(sponsorID))
	if err != nil || len(bz) != 8 {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(bz)), nil // #nosec G115 -- non-negative synced spend encoded via setSyncedFeeSpent
}

func (k Keeper) setSyncedFeeSpent(ctx sdk.Context, sponsorID string, amount int64) error {
	if amount < 0 {
		amount = 0
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(amount)) // #nosec G115 -- non-negative synced spend
	return k.storeService.OpenKVStore(ctx).Set(types.SyncedFeeKey(sponsorID), b[:])
}

// effectiveSpent returns the greater of explicitly reported usage and observed
// on-chain x/feegrant deductions so spent allowances can never be re-granted
// while avoiding double-penalizing sponsors whose usage is reported explicitly.
func (k Keeper) effectiveSpent(ctx sdk.Context, sponsor *types.SponsorRecord) (int64, error) {
	synced, err := k.GetSyncedFeeSpent(ctx, sponsor.SponsorId)
	if err != nil {
		return 0, err
	}
	if synced > sponsor.SpentTotalUpokd {
		return synced, nil
	}
	return sponsor.SpentTotalUpokd, nil
}

// syncSponsorFeeSpend inspects current feegrant spend limits against stored
// per-grantee grant baselines and advances SyncedFeeSpent on spend decreases.
func (k Keeper) syncSponsorFeeSpend(ctx sdk.Context, sponsor *types.SponsorRecord) (int64, map[string]int64, error) {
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
	var totalOutstanding int64
	perGrantee := map[string]int64{}
	liveAll := map[string]GrantInfo{}
	for _, g := range grants {
		liveAll[g.GranteeAddress] = g
		if g.ExpiresAtUnix > 0 && g.ExpiresAtUnix <= now {
			continue
		}
		if g.SpendLimitUpokd < 0 {
			continue
		}
		perGrantee[g.GranteeAddress] += g.SpendLimitUpokd
		if g.SpendLimitUpokd > sponsor.BudgetUpokd-totalOutstanding && totalOutstanding >= 0 {
			totalOutstanding = sponsor.BudgetUpokd
			continue
		}
		totalOutstanding += g.SpendLimitUpokd
	}

	synced, err := k.GetSyncedFeeSpent(ctx, sponsor.SponsorId)
	if err != nil {
		return 0, nil, err
	}
	var addedFeeSpend int64
	for _, gStr := range sponsor.Grantees {
		baseline, err := k.grantOutstanding(ctx, sponsor.SponsorId, gStr)
		if err != nil || baseline <= 0 {
			continue
		}
		info, exists := liveAll[gStr]
		if exists && info.SpendLimitUpokd >= 0 && info.SpendLimitUpokd < baseline {
			delta := baseline - info.SpendLimitUpokd
			addedFeeSpend += delta
			if err := k.setGrantOutstanding(ctx, sponsor.SponsorId, gStr, info.SpendLimitUpokd, info.ExpiresAtUnix); err != nil {
				return 0, nil, err
			}
		} else if !exists {
			// Allowance exhausted or removed by x/feegrant after spend -> mark delta.
			addedFeeSpend += baseline
			_ = k.deleteGrantOutstanding(ctx, sponsor.SponsorId, gStr)
		}
	}
	if addedFeeSpend > 0 {
		synced += addedFeeSpend
		if synced > sponsor.BudgetUpokd {
			synced = sponsor.BudgetUpokd
		}
		if err := k.setSyncedFeeSpent(ctx, sponsor.SponsorId, synced); err != nil {
			return 0, nil, err
		}
	}
	return totalOutstanding, perGrantee, nil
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
	st := k.storeService.OpenKVStore(ctx)
	for _, u := range gs.Usages {
		if err := k.setUsage(ctx, u); err != nil {
			return err
		}
		// Rebuild usage-tx idempotency index (audit R3-10 / legacy compatibility).
		var eb [8]byte
		binary.BigEndian.PutUint64(eb[:], u.Epoch)
		for _, txHash := range u.TxHashes {
			if err := st.Set(types.UsageTxKey(u.SponsorId, txHash), eb[:]); err != nil {
				return err
			}
		}
	}
	for _, utx := range gs.UsageTxs {
		var eb [8]byte
		binary.BigEndian.PutUint64(eb[:], utx.Epoch)
		if err := st.Set(types.UsageTxKey(utx.SponsorId, utx.TxHash), eb[:]); err != nil {
			return err
		}
	}
	for _, rb := range gs.ReservedBudgets {
		if err := k.setAccountReserved(ctx, rb.AccountAddress, rb.ReservedUpokd); err != nil {
			return err
		}
	}
	for _, gg := range gs.GranteeGrants {
		if err := k.setGrantOutstanding(ctx, gg.SponsorId, gg.GranteeAddress, gg.GrantedUpokd, 0); err != nil {
			return err
		}
	}
	// If no explicit reserved_budgets were imported, derive safely from active sponsors.
	if len(gs.ReservedBudgets) == 0 {
		for _, s := range gs.Sponsors {
			if s.Status == types.StatusActive {
				rem := s.BudgetUpokd - s.SpentTotalUpokd
				if rem > 0 {
					if err := k.addAccountReserved(ctx, s.AccountAddress, rem); err != nil {
						return err
					}
				}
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
	usageTxs := make([]*types.UsageTxRecord, 0)
	it, err = st.Iterator(types.UsageTxKeyPref, types.PrefixEndBytes(types.UsageTxKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		raw := string(it.Key()[len(types.UsageTxKeyPref):])
		spID, txHash, ok := strings.Cut(raw, "\x00")
		if !ok {
			continue
		}
		var ep uint64
		if len(it.Value()) == 8 {
			ep = binary.BigEndian.Uint64(it.Value())
		}
		usageTxs = append(usageTxs, &types.UsageTxRecord{SponsorId: spID, Epoch: ep, TxHash: txHash})
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	reservedBudgets := make([]*types.AccountReservedBudget, 0)
	it, err = st.Iterator(types.AccountReservedKeyPref, types.PrefixEndBytes(types.AccountReservedKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		addr := string(it.Key()[len(types.AccountReservedKeyPref):])
		if len(it.Value()) == 8 {
			amt := int64(binary.BigEndian.Uint64(it.Value())) // #nosec G115
			reservedBudgets = append(reservedBudgets, &types.AccountReservedBudget{
				AccountAddress: addr,
				ReservedUpokd:  amt,
			})
		}
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	granteeGrants := make([]*types.GranteeGrantRecord, 0)
	it, err = st.Iterator(types.GrantKeyPref, types.PrefixEndBytes(types.GrantKeyPref))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		raw := string(it.Key()[len(types.GrantKeyPref):])
		spID, gAddr, ok := strings.Cut(raw, "\x00")
		if !ok || len(it.Value()) < 8 {
			continue
		}
		amt := int64(binary.BigEndian.Uint64(it.Value()[:8])) // #nosec G115
		granteeGrants = append(granteeGrants, &types.GranteeGrantRecord{
			SponsorId:      spID,
			GranteeAddress: gAddr,
			GrantedUpokd:   amt,
		})
	}
	if err := it.Close(); err != nil {
		return nil, err
	}
	return &types.GenesisState{
		Params:          params,
		Sponsors:        sponsors,
		Usages:          usages,
		UsageTxs:        usageTxs,
		ReservedBudgets: reservedBudgets,
		GranteeGrants:   granteeGrants,
	}, nil
}

// GrantFeeAllowance is implemented by the real feegrant keeper in app wiring via
// an adapter; see keeper/feegrant_adapter.go.
