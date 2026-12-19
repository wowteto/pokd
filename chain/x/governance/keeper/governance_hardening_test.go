package keeper_test

import (
	"context"
	"encoding/json"
	"testing"

	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttime "github.com/cometbft/cometbft/types/time"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/stretchr/testify/require"

	authoritykeeper "github.com/pokd/pokd/chain/x/authority/keeper"
	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"
	"github.com/pokd/pokd/chain/x/governance/keeper"
	"github.com/pokd/pokd/chain/x/governance/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
)

type mockUpgrade struct {
	scheduled *upgradetypes.Plan
	cleared   bool
}

func (u *mockUpgrade) ScheduleUpgrade(_ context.Context, plan upgradetypes.Plan) error {
	u.scheduled = &plan
	return nil
}

func (u *mockUpgrade) ClearUpgradePlan(_ context.Context) error {
	u.cleared = true
	return nil
}

type mockSettlement struct {
	authority string
	paused    bool
}

func (s *mockSettlement) GetParams(_ sdk.Context) (*settlementtypes.Params, error) {
	return &settlementtypes.Params{Authority: s.authority, Paused: s.paused}, nil
}

func (s *mockSettlement) SetPaused(_ sdk.Context, signer string, paused bool) error {
	if signer != s.authority {
		return settlementtypes.ErrUnauthorized
	}
	s.paused = paused
	return nil
}

func TestMandateSeparationRejectsOversightAddingValidator(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	payload, _ := json.Marshal(keeper.ActionPayload{
		OperatorID: "did:pokd:evil", ConsensusPubkey: "0102", Power: 10,
	})
	_, err := srv.SubmitProposal(wrap(ctx), &types.MsgSubmitProposal{
		Signer: oversightAddr, ProposalId: "p-mandate", BodyId: types.OversightBodyID,
		Kind: "validator_change", TitleHash: hash32, DescriptionHash: hash32,
		ActionType: types.ActionAuthorityAddValidator, ActionPayload: payload,
		ConflictDisclosureHash: hash32,
	})
	require.Error(t, err)
	require.ErrorIs(t, err, types.ErrUnauthorized)
}

func TestEmergencyRejectRollsBackRealAuthorityAndPause(t *testing.T) {
	govKey := storetypes.NewKVStoreKey(types.StoreKey)
	authKey := storetypes.NewKVStoreKey(authoritytypes.StoreKey)
	db := testutil.DefaultContextWithDB(t, govKey, storetypes.NewTransientStoreKey("t"))
	// Build real multi-store context holding both gov and authority stores.
	ms := storetypes.NewKVStoreKey("extra")
	_ = ms
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	ak := authoritykeeper.NewKeeper(runtime.NewKVStoreService(authKey), cdc)
	gk := keeper.NewKeeper(runtime.NewKVStoreService(govKey), cdc, ak)
	mockSett := &mockSettlement{authority: authorityAddr, paused: false}
	gk = gk.WithSettlementKeeper(mockSett)

	// Setup multi-key store context via testutil CommitMultiStore cleanly:
	cms := db.Ctx.MultiStore()
	_ = cms
	// Initialize separate real context via setup for gov + test authority directly via mock or shared cms:
	// Use standard multi-store test helper:
	testCtx := testutil.DefaultContextWithKeys(
		map[string]*storetypes.KVStoreKey{types.StoreKey: govKey, authoritytypes.StoreKey: authKey},
		map[string]*storetypes.TransientStoreKey{},
		map[string]*storetypes.MemoryStoreKey{},
	)
	ctx := testCtx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now(), Height: 10})

	var vals []*authoritytypes.ValidatorRecord
	for i := 0; i < 5; i++ {
		vals = append(vals, &authoritytypes.ValidatorRecord{
			OperatorId:      string(rune('a'+i)) + ".op",
			ConsensusPubkey: cmted25519.GenPrivKey().PubKey().Bytes(),
			Power:           10,
			Moniker:         "v-" + string(rune('a'+i)),
		})
	}
	_, err := ak.InitGenesis(ctx, &authoritytypes.GenesisState{
		Validators: vals,
		Params:     &authoritytypes.Params{MaxPowerBps: 3000, Authority: authorityAddr},
	})
	require.NoError(t, err)

	require.NoError(t, gk.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: authorityAddr, VotingPeriodBlocks: 10, TimelockBlocks: 5, EmergencyDurationBlocks: 20},
		Bodies: []*types.BodyRecord{
			{BodyId: types.SecurityBodyID, Name: "Security", Mandate: "security", QuorumBps: 5000, ThresholdBps: 6667, Status: types.BodyActive},
			{BodyId: types.OversightBodyID, Name: "Oversight", Mandate: "oversight", QuorumBps: 5000, ThresholdBps: 6667, Status: types.BodyActive},
		},
		Members: []*types.MemberRecord{
			member("did:pokd:sec1", securityAddr, types.SecurityBodyID),
			member("did:pokd:over1", oversightAddr, types.OversightBodyID),
		},
	}))

	srv := keeper.NewMsgServerImpl(gk)

	// 1. Emergency remove validator e.op -> verify removed, then Oversight rejects -> e.op restored cleanly!
	valPayload, _ := json.Marshal(keeper.ActionPayload{OperatorID: "e.op"})
	_, err = srv.EmergencySuspend(wrap(ctx), &types.MsgEmergencySuspend{
		Signer: securityAddr, ProposalId: "emg-rej",
		ActionType: types.ActionAuthorityRemoveValidator, ActionPayload: valPayload, ReasonHash: hash32,
	})
	require.NoError(t, err)
	_, found, err := ak.GetValidator(ctx, "e.op")
	require.NoError(t, err)
	require.False(t, found)

	_, err = srv.RatifyEmergency(wrap(ctx), &types.MsgRatifyEmergency{
		Signer: oversightAddr, ProposalId: "emg-rej", Ratified: false,
	})
	require.NoError(t, err)
	restored, found, err := ak.GetValidator(ctx, "e.op")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(10), restored.Power)
	require.Equal(t, vals[4].ConsensusPubkey, restored.ConsensusPubkey)

	// 2. Settlement pause enabled in emergency is rolled back on expiry.
	pauseTrue := true
	pausePayload, _ := json.Marshal(keeper.ActionPayload{Paused: &pauseTrue})
	_, err = srv.EmergencySuspend(wrap(ctx), &types.MsgEmergencySuspend{
		Signer: securityAddr, ProposalId: "emg-pause",
		ActionType: types.ActionSettlementPause, ActionPayload: pausePayload, ReasonHash: hash32,
	})
	require.NoError(t, err)
	require.True(t, mockSett.paused)

	later := ctx.WithBlockHeight(31)
	require.NoError(t, srv.(interface{ EndBlock(context.Context) error }).EndBlock(wrap(later)))
	require.False(t, mockSett.paused)
}

func TestEligibleVotersSurviveExportImportAndUpgradeExecutes(t *testing.T) {
	k, ctx, _ := setup(t)
	mu := &mockUpgrade{}
	k = k.WithUpgradeKeeper(mu)
	srv := keeper.NewMsgServerImpl(k)

	payload, _ := json.Marshal(keeper.ActionPayload{UpgradeName: "v1.1.0", UpgradeHeight: 200, UpgradeInfo: "hardening"})
	_, err := srv.SubmitProposal(wrap(ctx), &types.MsgSubmitProposal{
		Signer: member1Addr, ProposalId: "p-upg", BodyId: "protocol", Kind: "upgrade",
		TitleHash: hash32, DescriptionHash: hash32, ActionType: types.ActionSoftwareUpgrade,
		ActionPayload: payload, ConflictDisclosureHash: hash32,
	})
	require.NoError(t, err)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.EligibleVoters, 1)
	require.Equal(t, "p-upg", exported.EligibleVoters[0].ProposalId)
	require.Equal(t, []string{"did:pokd:m1", "did:pokd:m2", "did:pokd:m3"}, exported.EligibleVoters[0].MemberDids)

	k2, ctx2, _ := setup(t)
	k2 = k2.WithUpgradeKeeper(mu)
	require.NoError(t, k2.InitGenesis(ctx2, exported))
	srv2 := keeper.NewMsgServerImpl(k2)
	_, err = srv2.Vote(wrap(ctx2), &types.MsgVote{Signer: member1Addr, ProposalId: "p-upg", Vote: types.VoteYes})
	require.NoError(t, err)
	_, err = srv2.Vote(wrap(ctx2), &types.MsgVote{Signer: member2Addr, ProposalId: "p-upg", Vote: types.VoteYes})
	require.NoError(t, err)

	later := ctx2.WithBlockHeight(21)
	require.NoError(t, srv2.(interface{ EndBlock(context.Context) error }).EndBlock(wrap(later)))
	execCtx := ctx2.WithBlockHeight(25)
	_, err = srv2.ExecuteProposal(wrap(execCtx), &types.MsgExecuteProposal{Signer: member1Addr, ProposalId: "p-upg"})
	require.NoError(t, err)
	require.NotNil(t, mu.scheduled)
	require.Equal(t, "v1.1.0", mu.scheduled.Name)
	require.Equal(t, int64(200), mu.scheduled.Height)

	// UpdateParams forbids sneaky authority change; RotateAuthority performs explicit rotation.
	newAuth := sdk.AccAddress([]byte("new-gov-authority___")).String()
	_, err = srv2.UpdateParams(wrap(ctx2), &types.MsgUpdateParams{
		Signer: authorityAddr,
		Params: &types.Params{
			Authority: newAuth, VotingPeriodBlocks: 10, TimelockBlocks: 5, EmergencyDurationBlocks: 20,
		},
	})
	require.Error(t, err)
	_, err = srv2.RotateAuthority(wrap(ctx2), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	q := keeper.NewQueryServer(k2)
	qResp, err := q.Params(wrap(ctx2), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)
}
