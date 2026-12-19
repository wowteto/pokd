package keeper_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttime "github.com/cometbft/cometbft/types/time"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"

	"github.com/pokd/pokd/chain/x/governance/keeper"
	"github.com/pokd/pokd/chain/x/governance/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	member1Addr   = sdk.AccAddress(bytes.Repeat([]byte{1}, 20)).String()
	member2Addr   = sdk.AccAddress(bytes.Repeat([]byte{2}, 20)).String()
	member3Addr   = sdk.AccAddress(bytes.Repeat([]byte{3}, 20)).String()
	securityAddr  = sdk.AccAddress(bytes.Repeat([]byte{4}, 20)).String()
	oversightAddr = sdk.AccAddress(bytes.Repeat([]byte{5}, 20)).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
	hash32        = bytes.Repeat([]byte{0xAB}, 32)
)

type authorityCall struct {
	kind     string
	operator string
	power    int64
}

type mockAuthority struct {
	authority string
	calls     []authorityCall
}

func (m *mockAuthority) GetParams(_ sdk.Context) (*authoritytypes.Params, error) {
	return &authoritytypes.Params{MaxPowerBps: 3000, Authority: m.authority}, nil
}

// GetValidator reports a fixed power for the emergency decrease-only check.
func (m *mockAuthority) GetValidator(_ sdk.Context, operatorID string) (*authoritytypes.ValidatorRecord, bool, error) {
	if operatorID == "did:pokd:badop" {
		return &authoritytypes.ValidatorRecord{OperatorId: operatorID, Power: 100}, true, nil
	}
	return nil, false, nil
}

func (m *mockAuthority) AddValidator(_ sdk.Context, msg *authoritytypes.MsgAddValidator) error {
	if msg.Authority != m.authority {
		return authoritytypes.ErrUnauthorized
	}
	m.calls = append(m.calls, authorityCall{kind: "add", operator: msg.OperatorId, power: msg.Power})
	return nil
}

func (m *mockAuthority) RemoveValidator(_ sdk.Context, msg *authoritytypes.MsgRemoveValidator) error {
	if msg.Authority != m.authority {
		return authoritytypes.ErrUnauthorized
	}
	m.calls = append(m.calls, authorityCall{kind: "remove", operator: msg.OperatorId})
	return nil
}

func (m *mockAuthority) UpdateValidatorPower(_ sdk.Context, msg *authoritytypes.MsgUpdateValidatorPower) error {
	if msg.Authority != m.authority {
		return authoritytypes.ErrUnauthorized
	}
	m.calls = append(m.calls, authorityCall{kind: "power", operator: msg.OperatorId, power: msg.Power})
	return nil
}

func (m *mockAuthority) RotateConsensusKey(_ sdk.Context, msg *authoritytypes.MsgRotateConsensusKey) error {
	if msg.Authority != m.authority {
		return authoritytypes.ErrUnauthorized
	}
	m.calls = append(m.calls, authorityCall{kind: "rotate", operator: msg.OperatorId})
	return nil
}

func (m *mockAuthority) UpdateParams(_ sdk.Context, msg *authoritytypes.MsgUpdateParams) error {
	if msg.Authority != m.authority {
		return authoritytypes.ErrUnauthorized
	}
	m.authority = msg.Params.Authority
	m.calls = append(m.calls, authorityCall{kind: "update_params", operator: msg.Params.Authority})
	return nil
}

func member(did, addr, body string) *types.MemberRecord {
	return &types.MemberRecord{
		Did: did, BodyId: body, ControllerAddress: addr,
		Status: types.MemberActive, ConflictDisclosureHash: hash32,
	}
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context, *mockAuthority) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now(), Height: 10})
	ctx = ctx.WithBlockTime(blockTime)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	authority := &mockAuthority{authority: authorityAddr}
	k := keeper.NewKeeper(ss, encCfg.Codec, authority)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{
			Authority:               authorityAddr,
			VotingPeriodBlocks:      10,
			TimelockBlocks:          5,
			EmergencyDurationBlocks: 20,
		},
		Bodies: []*types.BodyRecord{
			{BodyId: "protocol", Name: "Protocol Council", Mandate: "protocol", QuorumBps: 5000, ThresholdBps: 6667, Status: types.BodyActive},
			{BodyId: types.SecurityBodyID, Name: "Security", Mandate: "security", QuorumBps: 5000, ThresholdBps: 6667, Status: types.BodyActive},
			{BodyId: types.OversightBodyID, Name: "Oversight", Mandate: "oversight", QuorumBps: 5000, ThresholdBps: 6667, Status: types.BodyActive},
		},
		Members: []*types.MemberRecord{
			member("did:pokd:m1", member1Addr, "protocol"),
			member("did:pokd:m2", member2Addr, "protocol"),
			member("did:pokd:m3", member3Addr, "protocol"),
			member("did:pokd:sec1", securityAddr, types.SecurityBodyID),
			member("did:pokd:over1", oversightAddr, types.OversightBodyID),
		},
	}))
	return k, ctx, authority
}

func wrap(ctx sdk.Context) context.Context { return sdk.WrapSDKContext(ctx) }

func submitAddValidator(t *testing.T, srv types.MsgServer, ctx sdk.Context, id string) {
	t.Helper()
	pubkey := bytes.Repeat([]byte{0x07}, 32)
	payload, err := json.Marshal(keeper.ActionPayload{
		OperatorID: "did:pokd:newop", ConsensusPubkey: hex.EncodeToString(pubkey), Power: 1,
	})
	require.NoError(t, err)
	_, err = srv.SubmitProposal(wrap(ctx), &types.MsgSubmitProposal{
		Signer: member1Addr, ProposalId: id, BodyId: "protocol", Kind: "validator_change",
		TitleHash: hash32, DescriptionHash: hash32,
		ActionType: types.ActionAuthorityAddValidator, ActionPayload: payload,
		ConflictDisclosureHash: hash32,
	})
	require.NoError(t, err)
}

func TestProposalLifecycle(t *testing.T) {
	k, ctx, authority := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	submitAddValidator(t, srv, ctx, "prop1")

	// Stranger cannot vote.
	_, err := srv.Vote(wrap(ctx), &types.MsgVote{Signer: authorityAddr, ProposalId: "prop1", Vote: types.VoteYes})
	require.Error(t, err)

	_, err = srv.Vote(wrap(ctx), &types.MsgVote{Signer: member1Addr, ProposalId: "prop1", Vote: types.VoteYes})
	require.NoError(t, err)
	_, err = srv.Vote(wrap(ctx), &types.MsgVote{Signer: member2Addr, ProposalId: "prop1", Vote: types.VoteYes})
	require.NoError(t, err)
	_, err = srv.Vote(wrap(ctx), &types.MsgVote{Signer: member2Addr, ProposalId: "prop1", Vote: types.VoteNo})
	require.Error(t, err, "duplicate vote")

	// End voting -> passed (2/2 yes, quorum met).
	later := ctx.WithBlockHeight(21)
	require.NoError(t, srv.(interface{ EndBlock(context.Context) error }).EndBlock(wrap(later)))
	proposal, _, err := k.GetProposal(ctx, "prop1")
	require.NoError(t, err)
	require.Equal(t, types.ProposalPassed, proposal.Status)

	// Timelock: execute_after = 10 + 10 + 5 = 25.
	_, err = srv.ExecuteProposal(wrap(later), &types.MsgExecuteProposal{Signer: member3Addr, ProposalId: "prop1"})
	require.Error(t, err, "timelock")

	afterTimelock := ctx.WithBlockHeight(30)
	_, err = srv.ExecuteProposal(wrap(afterTimelock), &types.MsgExecuteProposal{Signer: member3Addr, ProposalId: "prop1"})
	require.NoError(t, err)
	require.Len(t, authority.calls, 1)
	require.Equal(t, "add", authority.calls[0].kind)
	require.Equal(t, "did:pokd:newop", authority.calls[0].operator)

	proposal, _, _ = k.GetProposal(ctx, "prop1")
	require.Equal(t, types.ProposalExecuted, proposal.Status)
}

func TestProposalRejectedByQuorum(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	submitAddValidator(t, srv, ctx, "prop-quorum")

	_, err := srv.Vote(wrap(ctx), &types.MsgVote{Signer: member1Addr, ProposalId: "prop-quorum", Vote: types.VoteYes})
	require.NoError(t, err)

	later := ctx.WithBlockHeight(21)
	require.NoError(t, srv.(interface{ EndBlock(context.Context) error }).EndBlock(wrap(later)))
	proposal, _, err := k.GetProposal(ctx, "prop-quorum")
	require.NoError(t, err)
	require.Equal(t, types.ProposalRejected, proposal.Status, "1/3 participation is below 50% quorum")
}

func TestEmergencyPower(t *testing.T) {
	k, ctx, authority := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	payload, err := json.Marshal(keeper.ActionPayload{OperatorID: "did:pokd:badop"})
	require.NoError(t, err)

	// Protocol member cannot use emergency powers.
	_, err = srv.EmergencySuspend(wrap(ctx), &types.MsgEmergencySuspend{
		Signer: member1Addr, ProposalId: "emg-x", ActionType: types.ActionAuthorityRemoveValidator,
		ActionPayload: payload, ReasonHash: hash32,
	})
	require.Error(t, err)

	// Security member executes immediately.
	_, err = srv.EmergencySuspend(wrap(ctx), &types.MsgEmergencySuspend{
		Signer: securityAddr, ProposalId: "emg-1", ActionType: types.ActionAuthorityRemoveValidator,
		ActionPayload: payload, ReasonHash: hash32,
	})
	require.NoError(t, err)
	require.Len(t, authority.calls, 1)
	require.Equal(t, "remove", authority.calls[0].kind)

	proposal, _, _ := k.GetProposal(ctx, "emg-1")
	require.Equal(t, types.ProposalEmergencyActive, proposal.Status)
	require.Equal(t, int64(30), proposal.EmergencyExpiresHeight)

	// Oversight ratifies.
	_, err = srv.RatifyEmergency(wrap(ctx), &types.MsgRatifyEmergency{Signer: oversightAddr, ProposalId: "emg-1", Ratified: true})
	require.NoError(t, err)
	proposal, _, _ = k.GetProposal(ctx, "emg-1")
	require.Equal(t, types.ProposalEmergencyRatified, proposal.Status)
}

func TestEmergencyExpires(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	payload, _ := json.Marshal(keeper.ActionPayload{OperatorID: "did:pokd:badop"})
	_, err := srv.EmergencySuspend(wrap(ctx), &types.MsgEmergencySuspend{
		Signer: securityAddr, ProposalId: "emg-exp", ActionType: types.ActionAuthorityRemoveValidator,
		ActionPayload: payload, ReasonHash: hash32,
	})
	require.NoError(t, err)

	later := ctx.WithBlockHeight(31)
	require.NoError(t, srv.(interface{ EndBlock(context.Context) error }).EndBlock(wrap(later)))
	proposal, _, _ := k.GetProposal(ctx, "emg-exp")
	require.Equal(t, types.ProposalEmergencyExpired, proposal.Status)
}

func TestBodyAndMemberManagement(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	_, err := srv.CreateBody(wrap(ctx), &types.MsgCreateBody{
		Signer: member1Addr, BodyId: "community", Name: "Community", QuorumBps: 5000, ThresholdBps: 5000,
	})
	require.Error(t, err)

	_, err = srv.CreateBody(wrap(ctx), &types.MsgCreateBody{
		Signer: authorityAddr, BodyId: "community", Name: "Community", QuorumBps: 5000, ThresholdBps: 5000,
	})
	require.NoError(t, err)

	_, err = srv.AddMember(wrap(ctx), &types.MsgAddMember{
		Signer: authorityAddr, Did: "did:pokd:c1", BodyId: "community", ControllerAddress: member1Addr,
		ConflictDisclosureHash: hash32,
	})
	require.NoError(t, err)

	_, err = srv.UpdateMemberStatus(wrap(ctx), &types.MsgUpdateMemberStatus{
		Signer: authorityAddr, Did: "did:pokd:c1", BodyId: "community", Status: types.MemberSuspended,
	})
	require.NoError(t, err)
	m, found, err := k.GetMember(ctx, "community", "did:pokd:c1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.MemberSuspended, m.Status)
}
