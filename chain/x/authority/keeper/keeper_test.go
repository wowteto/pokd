package keeper_test

import (
	"bytes"
	"fmt"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttime "github.com/cometbft/cometbft/types/time"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	"github.com/pokd/pokd/chain/x/authority/keeper"
	"github.com/pokd/pokd/chain/x/authority/types"
)

func pubkey(b byte) []byte {
	pk := make([]byte, 32)
	for i := range pk {
		pk[i] = b
	}
	return pk
}

func authorityAddr() string {
	return sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
}

func defaultParams() *types.Params {
	return &types.Params{MaxPowerBps: 3000, Authority: authorityAddr()}
}

func validGenesis() *types.GenesisState {
	return &types.GenesisState{
		Params: defaultParams(),
		Validators: []*types.ValidatorRecord{
			{OperatorId: "did:pokd:op0", ConsensusPubkey: pubkey(1), Power: 1, Moniker: "node0"},
			{OperatorId: "did:pokd:op1", ConsensusPubkey: pubkey(2), Power: 1, Moniker: "node1"},
			{OperatorId: "did:pokd:op2", ConsensusPubkey: pubkey(3), Power: 1, Moniker: "node2"},
			{OperatorId: "did:pokd:op3", ConsensusPubkey: pubkey(4), Power: 1, Moniker: "node3"},
		},
	}
}

func genesisN(n int) *types.GenesisState {
	gs := &types.GenesisState{Params: defaultParams()}
	for i := 0; i < n; i++ {
		gs.Validators = append(gs.Validators, &types.ValidatorRecord{
			OperatorId:      fmt.Sprintf("did:pokd:op%d", i),
			ConsensusPubkey: pubkey(byte(i + 1)),
			Power:           1,
		})
	}
	return gs
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	storeService := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now()})
	encCfg := moduletestutil.MakeTestEncodingConfig()
	return keeper.NewKeeper(storeService, encCfg.Codec), ctx
}

func setupInitialized(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	k, ctx := setup(t)
	_, err := k.InitGenesis(ctx, validGenesis())
	require.NoError(t, err)
	return k, ctx
}

func TestInitGenesisReturnsValidatorUpdates(t *testing.T) {
	k, ctx := setup(t)

	updates, err := k.InitGenesis(ctx, validGenesis())
	require.NoError(t, err)
	require.Len(t, updates, 4)
	for _, u := range updates {
		require.Equal(t, int64(1), u.Power)
		require.Len(t, u.PubKey.GetEd25519(), 32)
	}

	for i := 1; i < len(updates); i++ {
		require.LessOrEqual(t, bytes.Compare(updates[i-1].PubKey.GetEd25519(), updates[i].PubKey.GetEd25519()), 0)
	}
}

func TestInitGenesisRejectsInvalid(t *testing.T) {
	cases := map[string]func(*types.GenesisState){
		"empty validators": func(gs *types.GenesisState) { gs.Validators = nil },
		"duplicate operator": func(gs *types.GenesisState) {
			gs.Validators[1].OperatorId = gs.Validators[0].OperatorId
		},
		"duplicate pubkey": func(gs *types.GenesisState) {
			gs.Validators[1].ConsensusPubkey = gs.Validators[0].ConsensusPubkey
		},
		"zero power":        func(gs *types.GenesisState) { gs.Validators[0].Power = 0 },
		"bad pubkey length": func(gs *types.GenesisState) { gs.Validators[0].ConsensusPubkey = []byte{1, 2, 3} },
		"cap exceeded":      func(gs *types.GenesisState) { gs.Validators[0].Power = 100 },
		"cap invalid":       func(gs *types.GenesisState) { gs.Params.MaxPowerBps = 5000 },
		"cap zero":          func(gs *types.GenesisState) { gs.Params.MaxPowerBps = 0 },
		"authority invalid": func(gs *types.GenesisState) { gs.Params.Authority = "not-an-address" },
		"authority empty":   func(gs *types.GenesisState) { gs.Params.Authority = "" },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			k, ctx := setup(t)
			gs := validGenesis()
			mutate(gs)
			_, err := k.InitGenesis(ctx, gs)
			require.Error(t, err)
		})
	}
}

func TestExportGenesisRoundTrip(t *testing.T) {
	k, ctx := setupInitialized(t)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.Validators, 4)
	require.Equal(t, uint32(3000), exported.Params.MaxPowerBps)
	require.Equal(t, authorityAddr(), exported.Params.Authority)
}

func TestEndBlockNoChangesAfterInit(t *testing.T) {
	k, ctx := setupInitialized(t)
	updates, err := k.EndBlock(ctx)
	require.NoError(t, err)
	require.Empty(t, updates)
}

func TestAddValidatorEmitsUpdate(t *testing.T) {
	k, ctx := setupInitialized(t)

	err := k.AddValidator(ctx, &types.MsgAddValidator{
		Authority:       authorityAddr(),
		OperatorId:      "did:pokd:op4",
		ConsensusPubkey: pubkey(5),
		Power:           1,
		Moniker:         "node4",
	})
	require.NoError(t, err)

	updates, err := k.EndBlock(ctx)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.Equal(t, int64(1), updates[0].Power)
	require.Equal(t, pubkey(5), updates[0].PubKey.GetEd25519())

	// Second EndBlock has nothing new to apply.
	updates, err = k.EndBlock(ctx)
	require.NoError(t, err)
	require.Empty(t, updates)
}

func TestAddValidatorRejects(t *testing.T) {
	k, ctx := setupInitialized(t)
	base := types.MsgAddValidator{
		Authority:       authorityAddr(),
		OperatorId:      "did:pokd:op4",
		ConsensusPubkey: pubkey(5),
		Power:           1,
	}

	t.Run("unauthorized", func(t *testing.T) {
		msg := base
		msg.Authority = sdk.AccAddress(bytes.Repeat([]byte{7}, 20)).String()
		require.Error(t, k.AddValidator(ctx, &msg))
	})
	t.Run("duplicate operator", func(t *testing.T) {
		msg := base
		msg.OperatorId = "did:pokd:op0"
		require.Error(t, k.AddValidator(ctx, &msg))
	})
	t.Run("duplicate pubkey", func(t *testing.T) {
		msg := base
		msg.ConsensusPubkey = pubkey(1)
		require.Error(t, k.AddValidator(ctx, &msg))
	})
	t.Run("zero power", func(t *testing.T) {
		msg := base
		msg.Power = 0
		require.Error(t, k.AddValidator(ctx, &msg))
	})
	t.Run("bad pubkey", func(t *testing.T) {
		msg := base
		msg.ConsensusPubkey = []byte{1}
		require.Error(t, k.AddValidator(ctx, &msg))
	})
}

func TestRemoveValidatorEmitsZeroPower(t *testing.T) {
	k, ctx := setup(t)
	_, err := k.InitGenesis(ctx, genesisN(5))
	require.NoError(t, err)

	err = k.RemoveValidator(ctx, &types.MsgRemoveValidator{Authority: authorityAddr(), OperatorId: "did:pokd:op3"})
	require.NoError(t, err)

	updates, err := k.EndBlock(ctx)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.Equal(t, int64(0), updates[0].Power)
	require.Equal(t, pubkey(4), updates[0].PubKey.GetEd25519())

	_, found, err := k.GetValidator(ctx, "did:pokd:op3")
	require.NoError(t, err)
	require.False(t, found)
	_, found, err = k.GetOperatorByPubkey(ctx, pubkey(4))
	require.NoError(t, err)
	require.False(t, found)
}

func TestRemoveValidatorRejectedWhenCapViolated(t *testing.T) {
	k, ctx := setupInitialized(t)

	// 4 equal validators: removing one leaves 3 x 3333 bps > 3000 bps cap.
	err := k.RemoveValidator(ctx, &types.MsgRemoveValidator{Authority: authorityAddr(), OperatorId: "did:pokd:op3"})
	require.Error(t, err)
}

func TestUpdatePower(t *testing.T) {
	k, ctx := setup(t)
	_, err := k.InitGenesis(ctx, genesisN(6))
	require.NoError(t, err)

	err = k.UpdateValidatorPower(ctx, &types.MsgUpdateValidatorPower{
		Authority: authorityAddr(), OperatorId: "did:pokd:op3", Power: 2,
	})
	require.NoError(t, err)

	updates, err := k.EndBlock(ctx)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.Equal(t, int64(2), updates[0].Power)
	require.Equal(t, pubkey(4), updates[0].PubKey.GetEd25519())
}

func TestUpdatePowerCapRejected(t *testing.T) {
	k, ctx := setupInitialized(t)
	err := k.UpdateValidatorPower(ctx, &types.MsgUpdateValidatorPower{
		Authority: authorityAddr(), OperatorId: "did:pokd:op3", Power: 100,
	})
	require.Error(t, err)
}

func TestRotateConsensusKey(t *testing.T) {
	k, ctx := setupInitialized(t)

	err := k.RotateConsensusKey(ctx, &types.MsgRotateConsensusKey{
		Authority: authorityAddr(), OperatorId: "did:pokd:op3", NewConsensusPubkey: pubkey(9),
	})
	require.NoError(t, err)

	updates, err := k.EndBlock(ctx)
	require.NoError(t, err)
	require.Len(t, updates, 2)

	byKey := map[string]int64{}
	for _, u := range updates {
		byKey[string(u.PubKey.GetEd25519())] = u.Power
	}
	require.Equal(t, int64(0), byKey[string(pubkey(4))])
	require.Equal(t, int64(1), byKey[string(pubkey(9))])

	_, found, err := k.GetOperatorByPubkey(ctx, pubkey(4))
	require.NoError(t, err)
	require.False(t, found)
	op, found, err := k.GetOperatorByPubkey(ctx, pubkey(9))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "did:pokd:op3", op)
}

func TestRecordEquivocationEvidence(t *testing.T) {
	k, ctx := setupInitialized(t)
	srv := keeper.NewMsgServerImpl(k)
	hashA := bytes.Repeat([]byte{0xAA}, 32)
	hashB := bytes.Repeat([]byte{0xBB}, 32)

	resp, err := srv.RecordEquivocationEvidence(sdk.WrapSDKContext(ctx), &types.MsgRecordEquivocationEvidence{
		Authority: authorityAddr(), OperatorId: "did:pokd:op1",
		Height: 42, Round: 1, VoteAHash: hashA, VoteBHash: hashB,
	})
	require.NoError(t, err)
	require.Equal(t, types.EquivocationEvidenceID("did:pokd:op1", 42, 1, hashA, hashB), resp.EvidenceId)

	stored, found, err := k.GetEvidence(ctx, resp.EvidenceId)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "did:pokd:op1", stored.OperatorId)
	require.Equal(t, int64(42), stored.Height)

	// Duplicate evidence rejected.
	_, err = srv.RecordEquivocationEvidence(sdk.WrapSDKContext(ctx), &types.MsgRecordEquivocationEvidence{
		Authority: authorityAddr(), OperatorId: "did:pokd:op1",
		Height: 42, Round: 1, VoteAHash: hashA, VoteBHash: hashB,
	})
	require.Error(t, err)

	// Identical vote hashes are not equivocation.
	_, err = srv.RecordEquivocationEvidence(sdk.WrapSDKContext(ctx), &types.MsgRecordEquivocationEvidence{
		Authority: authorityAddr(), OperatorId: "did:pokd:op1",
		Height: 43, Round: 0, VoteAHash: hashA, VoteBHash: hashA,
	})
	require.Error(t, err)

	// Unknown operator rejected.
	_, err = srv.RecordEquivocationEvidence(sdk.WrapSDKContext(ctx), &types.MsgRecordEquivocationEvidence{
		Authority: authorityAddr(), OperatorId: "did:pokd:ghost",
		Height: 42, Round: 1, VoteAHash: hashA, VoteBHash: hashB,
	})
	require.Error(t, err)

	// Non-authority signer rejected.
	_, err = srv.RecordEquivocationEvidence(sdk.WrapSDKContext(ctx), &types.MsgRecordEquivocationEvidence{
		Authority: sdk.AccAddress(bytes.Repeat([]byte{7}, 20)).String(), OperatorId: "did:pokd:op1",
		Height: 44, Round: 0, VoteAHash: hashA, VoteBHash: hashB,
	})
	require.Error(t, err)

	// Genesis round-trip preserves evidence.
	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.EquivocationEvidence, 1)
	require.NoError(t, exported.Validate())

	k2, ctx2 := setup(t)
	_, err = k2.InitGenesis(ctx2, exported)
	require.NoError(t, err)
	again, found, err := k2.GetEvidence(ctx2, resp.EvidenceId)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, stored.EvidenceId, again.EvidenceId)
}
