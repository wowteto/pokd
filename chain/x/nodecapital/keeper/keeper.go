package keeper

import (
	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	economicstypes "github.com/pokd/pokd/chain/x/economics/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/nodecapital/types"
)

// IdentityKeeper is the subset of x/identity used here.
type IdentityKeeper interface {
	IsController(ctx sdk.Context, did, addr string) (bool, error)
	MatchesPartyRef(ctx sdk.Context, did, ref string) (bool, error)
}

// EconomicsKeeper is the subset of x/economics used here.
type EconomicsKeeper interface {
	GetBudget(ctx sdk.Context, id string) (*economicstypes.BudgetRecord, bool, error)
	GetProof(ctx sdk.Context, id string) (*economicstypes.ContributionProofRecord, bool, error)
	IsProofConsumed(ctx sdk.Context, proofID string) (string, bool, error)
	ConsumeProof(ctx sdk.Context, proofID, consumerID string) error
	// SpendBudget debits a budget (audit R3-06).
	SpendBudget(ctx sdk.Context, budgetID string, amount int64) (*economicstypes.BudgetRecord, error)
}

// SettlementKeeper is the subset of x/settlement used here.
type SettlementKeeper interface {
	GetSettlement(ctx sdk.Context, id string) (*settlementtypes.SettlementRecord, bool, error)
	// ConsumeSettlement claims a settlement for exactly one obligation
	// globally (audit R3-04).
	ConsumeSettlement(ctx sdk.Context, settlementID, consumerRef string) error
	IsPaused(ctx sdk.Context) (bool, error)
}

// Keeper stores node-capital registry, orders, revenue and performance state.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	identity     IdentityKeeper
	economics    EconomicsKeeper
	settlement   SettlementKeeper
}

// NewKeeper creates the nodecapital keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, identity IdentityKeeper, economics EconomicsKeeper, settlement SettlementKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, identity: identity, economics: economics, settlement: settlement}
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

func (k Keeper) get(ctx sdk.Context, key []byte, out interface {
	Reset()
	String() string
	ProtoMessage()
}) (bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(key)
	if err != nil || bz == nil {
		return false, err
	}
	if err := k.cdc.Unmarshal(bz, out); err != nil {
		return false, err
	}
	return true, nil
}

func (k Keeper) put(ctx sdk.Context, key []byte, msg interface {
	Reset()
	String() string
	ProtoMessage()
}) error {
	bz, err := k.cdc.Marshal(msg)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(key, bz)
}

func (k Keeper) iterate(ctx sdk.Context, prefix []byte, fn func([]byte) error) error {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(prefix, types.PrefixEndBytes(prefix))
	if err != nil {
		return err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		if err := fn(it.Value()); err != nil {
			return err
		}
	}
	return nil
}

// Nodes

func (k Keeper) GetNode(ctx sdk.Context, id string) (*types.NodeRecord, bool, error) {
	n := &types.NodeRecord{}
	found, err := k.get(ctx, types.NodeKey(id), n)
	return n, found, err
}

func (k Keeper) setNode(ctx sdk.Context, n *types.NodeRecord) error {
	return k.put(ctx, types.NodeKey(n.NodeId), n)
}

// Projects

func (k Keeper) GetProject(ctx sdk.Context, id string) (*types.ProjectRecord, bool, error) {
	p := &types.ProjectRecord{}
	found, err := k.get(ctx, types.ProjectKey(id), p)
	return p, found, err
}

func (k Keeper) setProject(ctx sdk.Context, p *types.ProjectRecord) error {
	return k.put(ctx, types.ProjectKey(p.ProjectId), p)
}

// Intents

func (k Keeper) GetIntent(ctx sdk.Context, id string) (*types.SupportIntentRecord, bool, error) {
	r := &types.SupportIntentRecord{}
	found, err := k.get(ctx, types.IntentKey(id), r)
	return r, found, err
}

func (k Keeper) setIntent(ctx sdk.Context, r *types.SupportIntentRecord) error {
	if err := k.put(ctx, types.IntentKey(r.IntentId), r); err != nil {
		return err
	}
	bz, err := k.cdc.Marshal(r)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.IntentByProjectKey(r.ProjectId, r.IntentId), bz)
}

// GetIntentsByProject returns intents for a project.
func (k Keeper) GetIntentsByProject(ctx sdk.Context, projectID string) ([]*types.SupportIntentRecord, error) {
	out := make([]*types.SupportIntentRecord, 0)
	err := k.iterate(ctx, types.IntentByProjectPrefix(projectID), func(bz []byte) error {
		r := &types.SupportIntentRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

// Orders

func (k Keeper) GetOrder(ctx sdk.Context, id string) (*types.OrderRecord, bool, error) {
	o := &types.OrderRecord{}
	found, err := k.get(ctx, types.OrderKey(id), o)
	return o, found, err
}

func (k Keeper) setOrder(ctx sdk.Context, o *types.OrderRecord) error {
	return k.put(ctx, types.OrderKey(o.OrderId), o)
}

// Revenues

func (k Keeper) GetRevenue(ctx sdk.Context, id string) (*types.RevenueRecord, bool, error) {
	r := &types.RevenueRecord{}
	found, err := k.get(ctx, types.RevenueKey(id), r)
	return r, found, err
}

func (k Keeper) setRevenue(ctx sdk.Context, r *types.RevenueRecord) error {
	return k.put(ctx, types.RevenueKey(r.RevenueId), r)
}

// settlementUsedBy returns the revenue id a settlement was linked to
// (audit F-13d: one settlement settles at most one revenue).
func (k Keeper) settlementUsedBy(ctx sdk.Context, settlementID string) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.SettlementUseKey(settlementID))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

func (k Keeper) markSettlementUsed(ctx sdk.Context, settlementID, revenueID string) error {
	return k.storeService.OpenKVStore(ctx).Set(types.SettlementUseKey(settlementID), []byte(revenueID))
}

// Performance

func (k Keeper) GetPerformance(ctx sdk.Context, nodeID string) (*types.PerformanceRecord, bool, error) {
	p := &types.PerformanceRecord{}
	found, err := k.get(ctx, types.PerformanceKey(nodeID), p)
	return p, found, err
}

func (k Keeper) setPerformance(ctx sdk.Context, p *types.PerformanceRecord) error {
	return k.put(ctx, types.PerformanceKey(p.NodeId), p)
}

// --- genesis ---

// InitGenesis writes nodecapital state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, n := range gs.Nodes {
		if err := k.setNode(ctx, n); err != nil {
			return err
		}
	}
	for _, p := range gs.Projects {
		if err := k.setProject(ctx, p); err != nil {
			return err
		}
	}
	for _, r := range gs.Intents {
		if err := k.setIntent(ctx, r); err != nil {
			return err
		}
	}
	for _, o := range gs.Orders {
		if err := k.setOrder(ctx, o); err != nil {
			return err
		}
	}
	for _, r := range gs.Revenues {
		if err := k.setRevenue(ctx, r); err != nil {
			return err
		}
		// Rebuild settlement-use index (audit R3-10).
		if r.SettlementId != "" {
			if err := k.markSettlementUsed(ctx, r.SettlementId, r.RevenueId); err != nil {
				return err
			}
		}
	}
	for _, p := range gs.Performances {
		if err := k.setPerformance(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads nodecapital state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make([]*types.NodeRecord, 0)
	if err := k.iterate(ctx, types.NodeKeyPref, func(bz []byte) error {
		n := &types.NodeRecord{}
		if err := k.cdc.Unmarshal(bz, n); err != nil {
			return err
		}
		nodes = append(nodes, n)
		return nil
	}); err != nil {
		return nil, err
	}
	projects := make([]*types.ProjectRecord, 0)
	if err := k.iterate(ctx, types.ProjectKeyPref, func(bz []byte) error {
		p := &types.ProjectRecord{}
		if err := k.cdc.Unmarshal(bz, p); err != nil {
			return err
		}
		projects = append(projects, p)
		return nil
	}); err != nil {
		return nil, err
	}
	intents := make([]*types.SupportIntentRecord, 0)
	if err := k.iterate(ctx, types.IntentKeyPref, func(bz []byte) error {
		r := &types.SupportIntentRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		intents = append(intents, r)
		return nil
	}); err != nil {
		return nil, err
	}
	orders := make([]*types.OrderRecord, 0)
	if err := k.iterate(ctx, types.OrderKeyPref, func(bz []byte) error {
		o := &types.OrderRecord{}
		if err := k.cdc.Unmarshal(bz, o); err != nil {
			return err
		}
		orders = append(orders, o)
		return nil
	}); err != nil {
		return nil, err
	}
	revenues := make([]*types.RevenueRecord, 0)
	if err := k.iterate(ctx, types.RevenueKeyPref, func(bz []byte) error {
		r := &types.RevenueRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		revenues = append(revenues, r)
		return nil
	}); err != nil {
		return nil, err
	}
	performances := make([]*types.PerformanceRecord, 0)
	if err := k.iterate(ctx, types.PerformanceKeyPref, func(bz []byte) error {
		p := &types.PerformanceRecord{}
		if err := k.cdc.Unmarshal(bz, p); err != nil {
			return err
		}
		performances = append(performances, p)
		return nil
	}); err != nil {
		return nil, err
	}
	return &types.GenesisState{
		Params:       params,
		Nodes:        nodes,
		Projects:     projects,
		Intents:      intents,
		Orders:       orders,
		Revenues:     revenues,
		Performances: performances,
	}, nil
}
