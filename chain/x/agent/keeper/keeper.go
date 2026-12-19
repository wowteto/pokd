package keeper

import (
	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/agent/types"
)

// IdentityKeeper is the subset of x/identity used by agent authorization.
type IdentityKeeper interface {
	IsController(ctx sdk.Context, did, addr string) (bool, error)
}

// Keeper stores agents, delegations, approvals and audit records.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	identity     IdentityKeeper
}

// NewKeeper creates the agent keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, identity IdentityKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, identity: identity}
}

// Epoch returns the current epoch for the block height.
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

// GetAgent returns an agent by DID.
func (k Keeper) GetAgent(ctx sdk.Context, did string) (*types.AgentRecord, bool, error) {
	a := &types.AgentRecord{}
	found, err := k.get(ctx, types.AgentKey(did), a)
	return a, found, err
}

func (k Keeper) setAgent(ctx sdk.Context, a *types.AgentRecord) error {
	return k.put(ctx, types.AgentKey(a.AgentDid), a)
}

// GetDelegation returns a delegation by id.
func (k Keeper) GetDelegation(ctx sdk.Context, id string) (*types.DelegationRecord, bool, error) {
	d := &types.DelegationRecord{}
	found, err := k.get(ctx, types.DelegationKey(id), d)
	return d, found, err
}

func (k Keeper) setDelegation(ctx sdk.Context, d *types.DelegationRecord) error {
	if err := k.put(ctx, types.DelegationKey(d.DelegationId), d); err != nil {
		return err
	}
	if d.ParentDelegationId != "" {
		return k.storeService.OpenKVStore(ctx).Set(
			types.ChildDelegationKey(d.ParentDelegationId, d.DelegationId), []byte(d.DelegationId))
	}
	return nil
}

// GetChildDelegationIDs returns the direct child delegation ids indexed under parentID.
func (k Keeper) GetChildDelegationIDs(ctx sdk.Context, parentID string) ([]string, error) {
	var ids []string
	err := k.iterate(ctx, types.ChildDelegationPrefix(parentID), func(bz []byte) error {
		ids = append(ids, string(bz))
		return nil
	})
	return ids, err
}

// GetApproval returns an approval by id.
func (k Keeper) GetApproval(ctx sdk.Context, id string) (*types.ApprovalRecord, bool, error) {
	a := &types.ApprovalRecord{}
	found, err := k.get(ctx, types.ApprovalKey(id), a)
	return a, found, err
}

func (k Keeper) setApproval(ctx sdk.Context, a *types.ApprovalRecord) error {
	if err := k.put(ctx, types.ApprovalKey(a.ApprovalId), a); err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(
		types.ApprovalByDelegationKey(a.DelegationId, a.ApprovalId), []byte(a.ApprovalId))
}

// GetApprovalsByDelegation returns approvals for a delegation.
func (k Keeper) GetApprovalsByDelegation(ctx sdk.Context, delegationID string) ([]*types.ApprovalRecord, error) {
	out := make([]*types.ApprovalRecord, 0)
	err := k.iterate(ctx, types.ApprovalByDelegationPrefix(delegationID), func(bz []byte) error {
		a, found, err := k.GetApproval(ctx, string(bz))
		if err != nil {
			return err
		}
		if found {
			out = append(out, a)
		}
		return nil
	})
	return out, err
}

// GetAuditByAgent returns audit records for an agent.
func (k Keeper) GetAuditByAgent(ctx sdk.Context, agentDID string) ([]*types.AuditRecord, error) {
	out := make([]*types.AuditRecord, 0)
	err := k.iterate(ctx, types.AuditByAgentPrefix(agentDID), func(bz []byte) error {
		r := &types.AuditRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

// GetAudit returns an audit record by action id.
func (k Keeper) GetAudit(ctx sdk.Context, actionID string) (*types.AuditRecord, bool, error) {
	r := &types.AuditRecord{}
	found, err := k.get(ctx, types.AuditKey(actionID), r)
	return r, found, err
}

// GetAllDelegations returns every delegation record (cascade revocation).
func (k Keeper) GetAllDelegations(ctx sdk.Context) ([]*types.DelegationRecord, error) {
	out := make([]*types.DelegationRecord, 0)
	err := k.iterate(ctx, types.DelegationKeyPref, func(bz []byte) error {
		d := &types.DelegationRecord{}
		if err := k.cdc.Unmarshal(bz, d); err != nil {
			return err
		}
		out = append(out, d)
		return nil
	})
	return out, err
}

func (k Keeper) setAudit(ctx sdk.Context, r *types.AuditRecord) error {
	if err := k.put(ctx, types.AuditKey(r.ActionId), r); err != nil {
		return err
	}
	bz, err := k.cdc.Marshal(r)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.AuditByAgentKey(r.AgentDid, r.ActionId), bz)
}

// InitGenesis writes agent state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, a := range gs.Agents {
		if err := k.setAgent(ctx, a); err != nil {
			return err
		}
	}
	for _, d := range gs.Delegations {
		if err := k.setDelegation(ctx, d); err != nil {
			return err
		}
	}
	for _, a := range gs.Approvals {
		if err := k.setApproval(ctx, a); err != nil {
			return err
		}
	}
	for _, r := range gs.Audit {
		if err := k.setAudit(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads agent state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	agents := make([]*types.AgentRecord, 0)
	if err := k.iterate(ctx, types.AgentKeyPref, func(bz []byte) error {
		a := &types.AgentRecord{}
		if err := k.cdc.Unmarshal(bz, a); err != nil {
			return err
		}
		agents = append(agents, a)
		return nil
	}); err != nil {
		return nil, err
	}
	delegations := make([]*types.DelegationRecord, 0)
	if err := k.iterate(ctx, types.DelegationKeyPref, func(bz []byte) error {
		d := &types.DelegationRecord{}
		if err := k.cdc.Unmarshal(bz, d); err != nil {
			return err
		}
		delegations = append(delegations, d)
		return nil
	}); err != nil {
		return nil, err
	}
	approvals := make([]*types.ApprovalRecord, 0)
	if err := k.iterate(ctx, types.ApprovalKeyPref, func(bz []byte) error {
		a := &types.ApprovalRecord{}
		if err := k.cdc.Unmarshal(bz, a); err != nil {
			return err
		}
		approvals = append(approvals, a)
		return nil
	}); err != nil {
		return nil, err
	}
	audit := make([]*types.AuditRecord, 0)
	if err := k.iterate(ctx, types.AuditKeyPref, func(bz []byte) error {
		r := &types.AuditRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		audit = append(audit, r)
		return nil
	}); err != nil {
		return nil, err
	}
	return &types.GenesisState{Params: params, Agents: agents, Delegations: delegations, Approvals: approvals, Audit: audit}, nil
}
