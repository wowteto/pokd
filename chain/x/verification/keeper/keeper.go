package keeper

import (
	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/verification/types"
)

// Keeper stores the mobile verification network state.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
}

// NewKeeper creates the verification keeper.
func NewKeeper(storeService store.KVStoreService, cdc codec.BinaryCodec) Keeper {
	return Keeper{storeService: storeService, cdc: cdc}
}

// --- params ---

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

func (k Keeper) setParams(ctx sdk.Context, params *types.Params) error {
	bz, err := k.cdc.Marshal(params)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ParamsKey, bz)
}

// --- verifiers ---

func (k Keeper) GetVerifier(ctx sdk.Context, did string) (*types.VerifierRecord, bool, error) {
	return get[types.VerifierRecord](k, ctx, types.VerifierKey(did))
}

func (k Keeper) GetVerifierByPubkey(ctx sdk.Context, pubkey []byte) (*types.VerifierRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.VerifierPubkeyKey(pubkey))
	if err != nil || bz == nil {
		return nil, false, err
	}
	return k.GetVerifier(ctx, string(bz))
}

func (k Keeper) setVerifier(ctx sdk.Context, v *types.VerifierRecord) error {
	return put(k, ctx, types.VerifierKey(v.Did), v)
}

// GetAllVerifiers returns every verifier record.
func (k Keeper) GetAllVerifiers(ctx sdk.Context) ([]*types.VerifierRecord, error) {
	return all[types.VerifierRecord](k, ctx, types.VerifierKeyPrefix)
}

// GetActiveVerifiers returns active verifiers ordered by DID.
func (k Keeper) GetActiveVerifiers(ctx sdk.Context) ([]*types.VerifierRecord, error) {
	records, err := k.GetAllVerifiers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*types.VerifierRecord, 0, len(records))
	for _, r := range records {
		if r.Status == types.StatusActive {
			out = append(out, r)
		}
	}
	return out, nil
}

// --- tasks ---

func (k Keeper) GetTask(ctx sdk.Context, taskID string) (*types.TaskRecord, bool, error) {
	return get[types.TaskRecord](k, ctx, types.TaskKey(taskID))
}

func (k Keeper) setTask(ctx sdk.Context, task *types.TaskRecord) error {
	return put(k, ctx, types.TaskKey(task.TaskId), task)
}

func (k Keeper) GetAllTasks(ctx sdk.Context) ([]*types.TaskRecord, error) {
	return all[types.TaskRecord](k, ctx, types.TaskKeyPrefix)
}

// --- attestations ---

func (k Keeper) GetAttestation(ctx sdk.Context, taskID string, pubkey []byte) (*types.AttestationRecord, bool, error) {
	return get[types.AttestationRecord](k, ctx, types.AttestationKey(taskID, pubkey))
}

func (k Keeper) setAttestation(ctx sdk.Context, a *types.AttestationRecord) error {
	return put(k, ctx, types.AttestationKey(a.TaskId, a.VerifierPubkey), a)
}

// GetAttestations returns all attestations for a task.
func (k Keeper) GetAttestations(ctx sdk.Context, taskID string) ([]*types.AttestationRecord, error) {
	return all[types.AttestationRecord](k, ctx, types.AttestationPrefix(taskID))
}

// --- PoMV ---

func (k Keeper) setPomv(ctx sdk.Context, p *types.PomvRecord) error {
	return put(k, ctx, types.PomvKey(p.TaskId, p.VerifierPubkey), p)
}

// GetPomv returns PoMV records for a task.
func (k Keeper) GetPomv(ctx sdk.Context, taskID string) ([]*types.PomvRecord, error) {
	return all[types.PomvRecord](k, ctx, types.PomvPrefix(taskID))
}

// --- disputes ---

func (k Keeper) GetDispute(ctx sdk.Context, disputeID string) (*types.DisputeRecord, bool, error) {
	return get[types.DisputeRecord](k, ctx, types.DisputeKey(disputeID))
}

func (k Keeper) setDispute(ctx sdk.Context, d *types.DisputeRecord) error {
	return put(k, ctx, types.DisputeKey(d.DisputeId), d)
}

func (k Keeper) GetAllDisputes(ctx sdk.Context) ([]*types.DisputeRecord, error) {
	return all[types.DisputeRecord](k, ctx, types.DisputeKeyPrefix)
}

// --- genesis ---

// InitGenesis writes the verification state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.setParams(ctx, gs.Params); err != nil {
		return err
	}
	st := k.storeService.OpenKVStore(ctx)
	stx := k.cdc
	for _, v := range gs.Verifiers {
		bz, err := stx.Marshal(v)
		if err != nil {
			return err
		}
		if err := st.Set(types.VerifierKey(v.Did), bz); err != nil {
			return err
		}
		if err := st.Set(types.VerifierPubkeyKey(v.Ed25519Pubkey), []byte(v.Did)); err != nil {
			return err
		}
	}
	for _, task := range gs.Tasks {
		if err := k.setTask(ctx, task); err != nil {
			return err
		}
	}
	for _, a := range gs.Attestations {
		if err := k.setAttestation(ctx, a); err != nil {
			return err
		}
	}
	for _, p := range gs.Pomv {
		if err := k.setPomv(ctx, p); err != nil {
			return err
		}
	}
	for _, d := range gs.Disputes {
		if err := k.setDispute(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis reads the verification state.
func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	verifiers, err := k.GetAllVerifiers(ctx)
	if err != nil {
		return nil, err
	}
	tasks, err := k.GetAllTasks(ctx)
	if err != nil {
		return nil, err
	}
	attestations, err := all[types.AttestationRecord](k, ctx, types.AttestationKeyPrefix)
	if err != nil {
		return nil, err
	}
	pomv, err := all[types.PomvRecord](k, ctx, types.PomvKeyPrefix)
	if err != nil {
		return nil, err
	}
	disputes, err := k.GetAllDisputes(ctx)
	if err != nil {
		return nil, err
	}
	return &types.GenesisState{
		Params:       params,
		Verifiers:    verifiers,
		Tasks:        tasks,
		Attestations: attestations,
		Pomv:         pomv,
		Disputes:     disputes,
	}, nil
}

// --- generic helpers ---

type protoMsg interface {
	Reset()
	String() string
	ProtoMessage()
}

func put[V any, PV interface {
	*V
	protoMsg
}](k Keeper, ctx sdk.Context, key []byte, value PV) error {
	bz, err := k.cdc.Marshal(value)
	if err != nil {
		return err
	}
	return k.storeService.OpenKVStore(ctx).Set(key, bz)
}

func get[V any, PV interface {
	*V
	protoMsg
}](k Keeper, ctx sdk.Context, key []byte) (PV, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(key)
	if err != nil || bz == nil {
		return nil, false, err
	}
	v := PV(new(V))
	if err := k.cdc.Unmarshal(bz, v); err != nil {
		return nil, false, err
	}
	return v, true, nil
}

func all[V any, PV interface {
	*V
	protoMsg
}](k Keeper, ctx sdk.Context, prefix []byte) ([]PV, error) {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(prefix, types.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	out := make([]PV, 0)
	for ; it.Valid(); it.Next() {
		v := PV(new(V))
		if err := k.cdc.Unmarshal(it.Value(), v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
