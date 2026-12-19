package keeper

import (
	"context"
	"sort"
	"strings"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"

	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/governance/types"
)

// AuthorityKeeper executes passed governance actions against x/authority.
type AuthorityKeeper interface {
	AddValidator(ctx sdk.Context, msg *authoritytypes.MsgAddValidator) error
	RemoveValidator(ctx sdk.Context, msg *authoritytypes.MsgRemoveValidator) error
	UpdateValidatorPower(ctx sdk.Context, msg *authoritytypes.MsgUpdateValidatorPower) error
	RotateConsensusKey(ctx sdk.Context, msg *authoritytypes.MsgRotateConsensusKey) error
	UpdateParams(ctx sdk.Context, msg *authoritytypes.MsgUpdateParams) error
	GetValidator(ctx sdk.Context, operatorID string) (*authoritytypes.ValidatorRecord, bool, error)
	GetParams(ctx sdk.Context) (*authoritytypes.Params, error)
}

// UpgradeKeeper schedules and cancels coordinated binary upgrades.
type UpgradeKeeper interface {
	ScheduleUpgrade(ctx context.Context, plan upgradetypes.Plan) error
	ClearUpgradePlan(ctx context.Context) error
}

// SettlementKeeper toggles emergency pause / updates settlement params via governance.
type SettlementKeeper interface {
	GetParams(ctx sdk.Context) (*settlementtypes.Params, error)
	SetPaused(ctx sdk.Context, signer string, paused bool) error
}

// Keeper stores governance bodies, members, proposals and votes.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	authority    AuthorityKeeper
	upgrade      UpgradeKeeper
	settlement   SettlementKeeper
}

// NewKeeper creates the governance keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec, authority AuthorityKeeper) Keeper {
	return Keeper{storeService: storeService, cdc: cdc, authority: authority}
}

// WithUpgradeKeeper attaches x/upgrade coordination support.
func (k Keeper) WithUpgradeKeeper(uk UpgradeKeeper) Keeper {
	k.upgrade = uk
	return k
}

// WithSettlementKeeper attaches x/settlement pause coordination support.
func (k Keeper) WithSettlementKeeper(sk SettlementKeeper) Keeper {
	k.settlement = sk
	return k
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

// Bodies

func (k Keeper) GetBody(ctx sdk.Context, id string) (*types.BodyRecord, bool, error) {
	b := &types.BodyRecord{}
	found, err := k.get(ctx, types.BodyKey(id), b)
	return b, found, err
}

func (k Keeper) setBody(ctx sdk.Context, b *types.BodyRecord) error {
	return k.put(ctx, types.BodyKey(b.BodyId), b)
}

// Members

func (k Keeper) GetMember(ctx sdk.Context, bodyID, did string) (*types.MemberRecord, bool, error) {
	m := &types.MemberRecord{}
	found, err := k.get(ctx, types.MemberKey(bodyID, did), m)
	return m, found, err
}

func (k Keeper) setMember(ctx sdk.Context, m *types.MemberRecord) error {
	return k.put(ctx, types.MemberKey(m.BodyId, m.Did), m)
}

// GetActiveMembers returns active members of a body.
func (k Keeper) GetActiveMembers(ctx sdk.Context, bodyID string) ([]*types.MemberRecord, error) {
	out := make([]*types.MemberRecord, 0)
	err := k.iterate(ctx, types.MemberByBodyPrefix(bodyID), func(bz []byte) error {
		m := &types.MemberRecord{}
		if err := k.cdc.Unmarshal(bz, m); err != nil {
			return err
		}
		if m.Status == types.MemberActive {
			out = append(out, m)
		}
		return nil
	})
	return out, err
}

// Proposals

func (k Keeper) GetProposal(ctx sdk.Context, id string) (*types.ProposalRecord, bool, error) {
	p := &types.ProposalRecord{}
	found, err := k.get(ctx, types.ProposalKey(id), p)
	return p, found, err
}

func (k Keeper) setProposal(ctx sdk.Context, p *types.ProposalRecord) error {
	if err := k.put(ctx, types.ProposalKey(p.ProposalId), p); err != nil {
		return err
	}
	// Maintain the EndBlock active index (audit F-12): only Voting and
	// EmergencyActive proposals are indexed; finalized ones are removed so
	// EndBlock cost stays proportional to open proposals, not history.
	st := k.storeService.OpenKVStore(ctx)
	if p.Status == types.ProposalVoting || p.Status == types.ProposalEmergencyActive {
		return st.Set(types.ActiveProposalKey(p.ProposalId), []byte(p.ProposalId))
	}
	return st.Delete(types.ActiveProposalKey(p.ProposalId))
}

// GetActiveProposals returns only proposals EndBlock must process.
func (k Keeper) GetActiveProposals(ctx sdk.Context) ([]*types.ProposalRecord, error) {
	out := make([]*types.ProposalRecord, 0)
	err := k.iterate(ctx, types.ActiveProposalKeyPref, func(bz []byte) error {
		p, found, err := k.GetProposal(ctx, string(bz))
		if err != nil {
			return err
		}
		if found {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// snapshotEligible records the body's active members as the proposal's
// eligible voter set (audit F-12).
func (k Keeper) snapshotEligible(ctx sdk.Context, proposalID, bodyID string) error {
	members, err := k.GetActiveMembers(ctx, bodyID)
	if err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	for _, member := range members {
		if err := st.Set(types.EligibleKey(proposalID, member.Did), []byte{1}); err != nil {
			return err
		}
	}
	return nil
}

// eligibleSet returns the snapshot voter set; ok=false when no snapshot
// exists (genesis-imported proposals fall back to the current roster).
func (k Keeper) eligibleSet(ctx sdk.Context, proposalID string) (map[string]bool, bool, error) {
	prefix := types.EligibleByProposalPrefix(proposalID)
	st := k.storeService.OpenKVStore(ctx)
	it, err := st.Iterator(prefix, types.PrefixEndBytes(prefix))
	if err != nil {
		return nil, false, err
	}
	defer it.Close()
	out := map[string]bool{}
	for ; it.Valid(); it.Next() {
		key := it.Key()
		// key = EligibleKeyPref || proposalID || 0x00 || did || 0x00
		rest := key[len(prefix):]
		if len(rest) > 0 && rest[len(rest)-1] == 0x00 {
			rest = rest[:len(rest)-1]
		}
		out[string(rest)] = true
	}
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}

func (k Keeper) GetAllProposals(ctx sdk.Context) ([]*types.ProposalRecord, error) {
	out := make([]*types.ProposalRecord, 0)
	err := k.iterate(ctx, types.ProposalKeyPref, func(bz []byte) error {
		p := &types.ProposalRecord{}
		if err := k.cdc.Unmarshal(bz, p); err != nil {
			return err
		}
		out = append(out, p)
		return nil
	})
	return out, err
}

// Votes

func (k Keeper) GetVotes(ctx sdk.Context, proposalID string) ([]*types.VoteRecord, error) {
	out := make([]*types.VoteRecord, 0)
	err := k.iterate(ctx, types.VoteByProposalPrefix(proposalID), func(bz []byte) error {
		v := &types.VoteRecord{}
		if err := k.cdc.Unmarshal(bz, v); err != nil {
			return err
		}
		out = append(out, v)
		return nil
	})
	return out, err
}

func (k Keeper) setVote(ctx sdk.Context, v *types.VoteRecord) error {
	return k.put(ctx, types.VoteKey(v.ProposalId, v.MemberDid), v)
}

func (k Keeper) GetEmergencySnapshot(ctx sdk.Context, proposalID string) (*types.EmergencySnapshotRecord, bool, error) {
	s := &types.EmergencySnapshotRecord{}
	found, err := k.get(ctx, types.EmergencySnapshotKey(proposalID), s)
	return s, found, err
}

func (k Keeper) setEmergencySnapshot(ctx sdk.Context, s *types.EmergencySnapshotRecord) error {
	return k.put(ctx, types.EmergencySnapshotKey(s.ProposalId), s)
}

func (k Keeper) deleteEmergencySnapshot(ctx sdk.Context, proposalID string) error {
	return k.storeService.OpenKVStore(ctx).Delete(types.EmergencySnapshotKey(proposalID))
}

// --- genesis ---

// InitGenesis writes governance state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, b := range gs.Bodies {
		if err := k.setBody(ctx, b); err != nil {
			return err
		}
	}
	for _, m := range gs.Members {
		if err := k.setMember(ctx, m); err != nil {
			return err
		}
	}
	for _, p := range gs.Proposals {
		if err := k.setProposal(ctx, p); err != nil {
			return err
		}
	}
	for _, v := range gs.Votes {
		if err := k.setVote(ctx, v); err != nil {
			return err
		}
	}
	for _, snap := range gs.EmergencySnapshots {
		if err := k.setEmergencySnapshot(ctx, snap); err != nil {
			return err
		}
	}
	st := k.storeService.OpenKVStore(ctx)
	for _, ev := range gs.EligibleVoters {
		for _, did := range ev.MemberDids {
			if err := st.Set(types.EligibleKey(ev.ProposalId, did), []byte{1}); err != nil {
				return err
			}
		}
	}
	return nil
}

// ExportGenesis reads governance state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	bodies := make([]*types.BodyRecord, 0)
	if err := k.iterate(ctx, types.BodyKeyPref, func(bz []byte) error {
		b := &types.BodyRecord{}
		if err := k.cdc.Unmarshal(bz, b); err != nil {
			return err
		}
		bodies = append(bodies, b)
		return nil
	}); err != nil {
		return nil, err
	}
	members := make([]*types.MemberRecord, 0)
	if err := k.iterate(ctx, types.MemberKeyPref, func(bz []byte) error {
		m := &types.MemberRecord{}
		if err := k.cdc.Unmarshal(bz, m); err != nil {
			return err
		}
		members = append(members, m)
		return nil
	}); err != nil {
		return nil, err
	}
	proposals, err := k.GetAllProposals(ctx)
	if err != nil {
		return nil, err
	}
	votes := make([]*types.VoteRecord, 0)
	if err := k.iterate(ctx, types.VoteKeyPref, func(bz []byte) error {
		v := &types.VoteRecord{}
		if err := k.cdc.Unmarshal(bz, v); err != nil {
			return err
		}
		votes = append(votes, v)
		return nil
	}); err != nil {
		return nil, err
	}
	snapshots := make([]*types.EmergencySnapshotRecord, 0)
	if err := k.iterate(ctx, types.EmergencySnapshotKeyPref, func(bz []byte) error {
		s := &types.EmergencySnapshotRecord{}
		if err := k.cdc.Unmarshal(bz, s); err != nil {
			return err
		}
		snapshots = append(snapshots, s)
		return nil
	}); err != nil {
		return nil, err
	}
	eligibleMap := map[string][]string{}
	st := k.storeService.OpenKVStore(ctx)
	it, err := st.Iterator(types.EligibleKeyPref, types.PrefixEndBytes(types.EligibleKeyPref))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		raw := string(it.Key()[len(types.EligibleKeyPref):])
		propID, rest, ok := strings.Cut(raw, "\x00")
		if !ok {
			continue
		}
		did := strings.TrimSuffix(rest, "\x00")
		if propID != "" && did != "" {
			eligibleMap[propID] = append(eligibleMap[propID], did)
		}
	}
	propIDs := make([]string, 0, len(eligibleMap))
	for pid := range eligibleMap {
		propIDs = append(propIDs, pid)
	}
	sort.Strings(propIDs)
	eligibleVoters := make([]*types.ProposalVoterSnapshot, 0, len(propIDs))
	for _, pid := range propIDs {
		dids := eligibleMap[pid]
		sort.Strings(dids)
		eligibleVoters = append(eligibleVoters, &types.ProposalVoterSnapshot{
			ProposalId: pid,
			MemberDids: dids,
		})
	}
	return &types.GenesisState{
		Params:             params,
		Bodies:             bodies,
		Members:            members,
		Proposals:          proposals,
		Votes:              votes,
		EmergencySnapshots: snapshots,
		EligibleVoters:     eligibleVoters,
	}, nil
}
