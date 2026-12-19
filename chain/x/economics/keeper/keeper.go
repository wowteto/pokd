package keeper

import (
	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
	verificationtypes "github.com/pokd/pokd/chain/x/verification/types"

	"github.com/pokd/pokd/chain/x/economics/types"
)

// IdentityKeeper is the subset of x/identity used by economics.
type IdentityKeeper interface {
	IsController(ctx sdk.Context, did, addr string) (bool, error)
	MatchesPartyRef(ctx sdk.Context, did, ref string) (bool, error)
}

// SettlementKeeper is the subset of x/settlement used by economics.
type SettlementKeeper interface {
	GetSettlement(ctx sdk.Context, id string) (*settlementtypes.SettlementRecord, bool, error)
	// ConsumeSettlement claims a settlement for exactly one obligation
	// across all modules (audit R3-04).
	ConsumeSettlement(ctx sdk.Context, settlementID, consumerRef string) error
	IsPaused(ctx sdk.Context) (bool, error)
}

// VerificationKeeper is the subset of x/verification used to bind PoMV
// contribution proofs to real on-chain verification records (audit F-07).
type VerificationKeeper interface {
	GetPomv(ctx sdk.Context, taskID string) ([]*verificationtypes.PomvRecord, error)
	GetVerifierByPubkey(ctx sdk.Context, pubkey []byte) (*verificationtypes.VerifierRecord, bool, error)
}

// Keeper stores budgets, contribution proofs, service tasks and rewards.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	identity     IdentityKeeper
	settlement   SettlementKeeper
	verification VerificationKeeper
}

// NewKeeper creates the economics keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, identity IdentityKeeper, settlement SettlementKeeper, verification VerificationKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, identity: identity, settlement: settlement, verification: verification}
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

// Budgets

func (k Keeper) GetBudget(ctx sdk.Context, id string) (*types.BudgetRecord, bool, error) {
	b := &types.BudgetRecord{}
	found, err := k.get(ctx, types.BudgetKey(id), b)
	return b, found, err
}

func (k Keeper) setBudget(ctx sdk.Context, b *types.BudgetRecord) error {
	return k.put(ctx, types.BudgetKey(b.BudgetId), b)
}

// Goodness

func (k Keeper) GetGoodness(ctx sdk.Context, did string) (*types.GoodnessRecord, bool, error) {
	g := &types.GoodnessRecord{Did: did}
	found, err := k.get(ctx, types.GoodnessKey(did), g)
	return g, found, err
}

func (k Keeper) setGoodness(ctx sdk.Context, g *types.GoodnessRecord) error {
	return k.put(ctx, types.GoodnessKey(g.Did), g)
}

// Proofs

func (k Keeper) GetProof(ctx sdk.Context, id string) (*types.ContributionProofRecord, bool, error) {
	p := &types.ContributionProofRecord{}
	found, err := k.get(ctx, types.ProofKey(id), p)
	return p, found, err
}

func (k Keeper) setProof(ctx sdk.Context, p *types.ContributionProofRecord) error {
	if err := k.put(ctx, types.ProofKey(p.ProofId), p); err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ProofByDidKey(p.Did, p.ProofId), []byte(p.ProofId))
}

// proofConsumedBy returns the consuming task id for a spent proof (audit
// F-07: a proof may complete at most one service task/order).
func (k Keeper) proofConsumedBy(ctx sdk.Context, proofID string) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ConsumedProofKey(proofID))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

func (k Keeper) markProofConsumed(ctx sdk.Context, proofID, taskID string) error {
	return k.storeService.OpenKVStore(ctx).Set(types.ConsumedProofKey(proofID), []byte(taskID))
}

// proofSourceUsedBy returns the proof id minted from a PoMV source, if any
// (audit R3-07: one PoMV attestation mints at most one proof).
func (k Keeper) proofSourceUsedBy(ctx sdk.Context, did, taskID string, pubkey []byte) (string, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ProofSourceKey(did, taskID, pubkey))
	if err != nil || bz == nil {
		return "", false, err
	}
	return string(bz), true, nil
}

func (k Keeper) markProofSource(ctx sdk.Context, p *types.ContributionProofRecord) error {
	return k.storeService.OpenKVStore(ctx).Set(types.ProofSourceKey(p.Did, p.TaskId, p.VerifierPubkey), []byte(p.ProofId))
}

// SpendBudget debits a budget by amount with active/expiry/remaining checks.
// Used by x/nodecapital order revenue recording (audit R3-06): order money
// must actually consume the referenced budget.
func (k Keeper) SpendBudget(ctx sdk.Context, budgetID string, amount int64) (*types.BudgetRecord, error) {
	if amount <= 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "spend amount must be positive")
	}
	budget, found, err := k.GetBudget(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "budget %s", budgetID)
	}
	if budget.Status != types.BudgetActive {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget is not active")
	}
	if budget.ExpiresAtUnix > 0 && ctx.BlockTime().Unix() > budget.ExpiresAtUnix {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget expired")
	}
	if budget.SpentAmount > budget.TotalAmount || amount > budget.TotalAmount-budget.SpentAmount {
		return nil, errorsmod.Wrap(types.ErrBudget, "spend exceeds remaining budget")
	}
	budget.SpentAmount += amount
	if err := k.setBudget(ctx, budget); err != nil {
		return nil, err
	}
	return budget, nil
}

// IsProofConsumed reports the consumer id of a spent proof (audit F-07
// cross-module single-use). Exported for x/nodecapital order completion.
func (k Keeper) IsProofConsumed(ctx sdk.Context, proofID string) (string, bool, error) {
	return k.proofConsumedBy(ctx, proofID)
}

// ConsumeProof marks a proof spent by the given consumer (task/order id).
func (k Keeper) ConsumeProof(ctx sdk.Context, proofID, consumerID string) error {
	return k.markProofConsumed(ctx, proofID, consumerID)
}

// GetProofsByDid returns all proofs for a DID.
func (k Keeper) GetProofsByDid(ctx sdk.Context, did string) ([]*types.ContributionProofRecord, error) {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(types.ProofByDidPrefix(did), types.PrefixEndBytes(types.ProofByDidPrefix(did)))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	proofs := make([]*types.ContributionProofRecord, 0)
	for ; it.Valid(); it.Next() {
		p, found, err := k.GetProof(ctx, string(it.Value()))
		if err != nil {
			return nil, err
		}
		if found {
			proofs = append(proofs, p)
		}
	}
	return proofs, nil
}

// Tasks

func (k Keeper) GetTask(ctx sdk.Context, id string) (*types.ServiceTaskRecord, bool, error) {
	t := &types.ServiceTaskRecord{}
	found, err := k.get(ctx, types.TaskKey(id), t)
	return t, found, err
}

func (k Keeper) setTask(ctx sdk.Context, t *types.ServiceTaskRecord) error {
	return k.put(ctx, types.TaskKey(t.TaskId), t)
}

// Rewards

func (k Keeper) GetReward(ctx sdk.Context, id string) (*types.RewardRecord, bool, error) {
	r := &types.RewardRecord{}
	found, err := k.get(ctx, types.RewardKey(id), r)
	return r, found, err
}

func (k Keeper) setReward(ctx sdk.Context, r *types.RewardRecord) error {
	return k.put(ctx, types.RewardKey(r.RewardId), r)
}

// Badges

func (k Keeper) GetBadge(ctx sdk.Context, id string) (*types.BadgeRecord, bool, error) {
	b := &types.BadgeRecord{}
	found, err := k.get(ctx, types.BadgeKey(id), b)
	return b, found, err
}

func (k Keeper) setBadge(ctx sdk.Context, b *types.BadgeRecord) error {
	if err := k.put(ctx, types.BadgeKey(b.BadgeId), b); err != nil {
		return err
	}
	bz, err := k.cdc.Marshal(b)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.BadgeByDidKey(b.Did, b.BadgeId), bz)
}

// GetBadgesByDid returns badges for a DID.
func (k Keeper) GetBadgesByDid(ctx sdk.Context, did string) ([]*types.BadgeRecord, error) {
	out := make([]*types.BadgeRecord, 0)
	err := k.iterate(ctx, types.BadgeByDidPrefix(did), func(bz []byte) error {
		b := &types.BadgeRecord{}
		if err := k.cdc.Unmarshal(bz, b); err != nil {
			return err
		}
		out = append(out, b)
		return nil
	})
	return out, err
}

// Reputation

func (k Keeper) GetReputation(ctx sdk.Context, did string) (*types.ReputationRecord, bool, error) {
	r := &types.ReputationRecord{Did: did}
	found, err := k.get(ctx, types.ReputationKey(did), r)
	return r, found, err
}

func (k Keeper) setReputation(ctx sdk.Context, r *types.ReputationRecord) error {
	return k.put(ctx, types.ReputationKey(r.Did), r)
}

// Eligibility

func (k Keeper) GetEligibility(ctx sdk.Context, did string, criteriaHash []byte) (*types.EligibilityRecord, bool, error) {
	r := &types.EligibilityRecord{Did: did, CriteriaHash: criteriaHash}
	found, err := k.get(ctx, types.EligibilityKey(did, criteriaHash), r)
	return r, found, err
}

func (k Keeper) setEligibility(ctx sdk.Context, r *types.EligibilityRecord) error {
	return k.put(ctx, types.EligibilityKey(r.Did, r.CriteriaHash), r)
}

// --- genesis ---

// InitGenesis writes economics state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, b := range gs.Budgets {
		if err := k.setBudget(ctx, b); err != nil {
			return err
		}
	}
	for _, g := range gs.Goodness {
		if err := k.setGoodness(ctx, g); err != nil {
			return err
		}
	}
	for _, p := range gs.Proofs {
		if err := k.setProof(ctx, p); err != nil {
			return err
		}
	}
	for _, t := range gs.Tasks {
		if err := k.setTask(ctx, t); err != nil {
			return err
		}
		// Rebuild consumed-proof index (audit R3-10): tasks that completed
		// with a proof keep that proof spent across export/import.
		if t.ProofId != "" {
			if err := k.markProofConsumed(ctx, t.ProofId, t.TaskId); err != nil {
				return err
			}
		}
	}
	for _, p := range gs.Proofs {
		if p.Kind != "manual" && len(p.VerifierPubkey) == 32 && p.TaskId != "" {
			if err := k.markProofSource(ctx, p); err != nil {
				return err
			}
		}
	}
	for _, r := range gs.Rewards {
		if err := k.setReward(ctx, r); err != nil {
			return err
		}
	}
	for _, b := range gs.Badges {
		if err := k.setBadge(ctx, b); err != nil {
			return err
		}
	}
	for _, r := range gs.Reputations {
		if err := k.setReputation(ctx, r); err != nil {
			return err
		}
	}
	for _, e := range gs.Eligibilities {
		if err := k.setEligibility(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads economics state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	st := k.storeService.OpenKVStore(ctx)

	budgets := make([]*types.BudgetRecord, 0)
	if err := k.iterate(ctx, types.BudgetKeyPref, func(bz []byte) error {
		b := &types.BudgetRecord{}
		if err := k.cdc.Unmarshal(bz, b); err != nil {
			return err
		}
		budgets = append(budgets, b)
		return nil
	}); err != nil {
		return nil, err
	}

	goodness := make([]*types.GoodnessRecord, 0)
	if err := k.iterate(ctx, types.GoodnessKeyPref, func(bz []byte) error {
		g := &types.GoodnessRecord{}
		if err := k.cdc.Unmarshal(bz, g); err != nil {
			return err
		}
		goodness = append(goodness, g)
		return nil
	}); err != nil {
		return nil, err
	}

	proofs := make([]*types.ContributionProofRecord, 0)
	if err := k.iterate(ctx, types.ProofKeyPref, func(bz []byte) error {
		p := &types.ContributionProofRecord{}
		if err := k.cdc.Unmarshal(bz, p); err != nil {
			return err
		}
		proofs = append(proofs, p)
		return nil
	}); err != nil {
		return nil, err
	}

	tasks := make([]*types.ServiceTaskRecord, 0)
	if err := k.iterate(ctx, types.TaskKeyPref, func(bz []byte) error {
		t := &types.ServiceTaskRecord{}
		if err := k.cdc.Unmarshal(bz, t); err != nil {
			return err
		}
		tasks = append(tasks, t)
		return nil
	}); err != nil {
		return nil, err
	}

	rewards := make([]*types.RewardRecord, 0)
	if err := k.iterate(ctx, types.RewardKeyPref, func(bz []byte) error {
		r := &types.RewardRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		rewards = append(rewards, r)
		return nil
	}); err != nil {
		return nil, err
	}

	badges := make([]*types.BadgeRecord, 0)
	if err := k.iterate(ctx, types.BadgeKeyPref, func(bz []byte) error {
		b := &types.BadgeRecord{}
		if err := k.cdc.Unmarshal(bz, b); err != nil {
			return err
		}
		badges = append(badges, b)
		return nil
	}); err != nil {
		return nil, err
	}
	reputations := make([]*types.ReputationRecord, 0)
	if err := k.iterate(ctx, types.ReputationKeyPref, func(bz []byte) error {
		r := &types.ReputationRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		reputations = append(reputations, r)
		return nil
	}); err != nil {
		return nil, err
	}
	eligibilities := make([]*types.EligibilityRecord, 0)
	if err := k.iterate(ctx, types.EligibilityKeyPref, func(bz []byte) error {
		r := &types.EligibilityRecord{}
		if err := k.cdc.Unmarshal(bz, r); err != nil {
			return err
		}
		eligibilities = append(eligibilities, r)
		return nil
	}); err != nil {
		return nil, err
	}
	_ = st
	return &types.GenesisState{
		Params:        params,
		Budgets:       budgets,
		Goodness:      goodness,
		Proofs:        proofs,
		Tasks:         tasks,
		Rewards:       rewards,
		Badges:        badges,
		Reputations:   reputations,
		Eligibilities: eligibilities,
	}, nil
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
