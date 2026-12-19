package keeper_test

import (
	"bytes"
	"context"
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

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
	verificationtypes "github.com/pokd/pokd/chain/x/verification/types"

	"github.com/pokd/pokd/chain/x/economics/keeper"
	"github.com/pokd/pokd/chain/x/economics/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	holderAddr    = sdk.AccAddress(bytes.Repeat([]byte{1}, 20)).String()
	contribAddr   = sdk.AccAddress(bytes.Repeat([]byte{3}, 20)).String()
	evaluatorAddr = sdk.AccAddress(bytes.Repeat([]byte{4}, 20)).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
	hash32        = bytes.Repeat([]byte{0xAB}, 32)
)

type mockIdentity struct {
	controllers map[string]map[string]bool
	payAddrs    map[string]string
}

func (m *mockIdentity) IsController(_ sdk.Context, did, addr string) (bool, error) {
	return m.controllers[did][addr], nil
}

func (m *mockIdentity) MatchesPartyRef(_ sdk.Context, did, ref string) (bool, error) {
	if did != "" && ref == did {
		return true, nil
	}
	if m.payAddrs != nil && m.payAddrs[ref] == did {
		return true, nil
	}
	return false, nil
}

type mockSettlement struct {
	records map[string]*settlementtypes.SettlementRecord
	paused  bool
}

func (m *mockSettlement) IsPaused(_ sdk.Context) (bool, error) {
	return m.paused, nil
}

func (m *mockSettlement) GetSettlement(_ sdk.Context, id string) (*settlementtypes.SettlementRecord, bool, error) {
	r, ok := m.records[id]
	return r, ok, nil
}

func (m *mockSettlement) ConsumeSettlement(_ sdk.Context, id, consumerRef string) error {
	r, ok := m.records[id]
	if !ok {
		return settlementtypes.ErrNotFound
	}
	if r.ConsumedBy != "" && r.ConsumedBy != consumerRef {
		return settlementtypes.ErrState
	}
	r.ConsumedBy = consumerRef
	return nil
}

// mockVerification reports a matching PoMV for the test verifier pubkey
// (hash32) on task1, bound to did:pokd:contrib1 (audit F-07 test fixture).
type mockVerification struct{}

func (m *mockVerification) GetPomv(_ sdk.Context, taskID string) ([]*verificationtypes.PomvRecord, error) {
	if taskID == "task1" {
		return []*verificationtypes.PomvRecord{{TaskId: "task1", VerifierPubkey: hash32, Epoch: 1}}, nil
	}
	return nil, nil
}

func (m *mockVerification) GetVerifierByPubkey(_ sdk.Context, pubkey []byte) (*verificationtypes.VerifierRecord, bool, error) {
	if bytes.Equal(pubkey, hash32) {
		return &verificationtypes.VerifierRecord{Did: "did:pokd:contrib1", Ed25519Pubkey: hash32}, true, nil
	}
	return nil, false, nil
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context, *mockSettlement) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now()})
	ctx = ctx.WithBlockTime(blockTime)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	id := &mockIdentity{controllers: map[string]map[string]bool{
		"did:pokd:holder1":    {holderAddr: true},
		"did:pokd:contrib1":   {contribAddr: true},
		"did:pokd:evaluator1": {evaluatorAddr: true},
	}}
	settle := &mockSettlement{records: map[string]*settlementtypes.SettlementRecord{
		"settle-1": {
			SettlementId: "settle-1", RewardId: "reward1", Status: settlementtypes.SettlementSettled,
			Amount: 5000, Currency: "USD", PayerRef: "did:pokd:holder1", PayeeRef: "did:pokd:contrib1",
		},
		"settle-pending": {
			SettlementId: "settle-pending", RewardId: "reward1", Status: settlementtypes.SettlementPending,
			Amount: 5000, Currency: "USD", PayerRef: "did:pokd:holder1", PayeeRef: "did:pokd:contrib1",
		},
	}}
	k := keeper.NewKeeper(ss, encCfg.Codec, id, settle, &mockVerification{})
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{Params: &types.Params{Authority: authorityAddr}}))
	return k, ctx, settle
}

func ctxWrap(ctx sdk.Context) context.Context { return sdk.WrapSDKContext(ctx) }

func registerBudget(t *testing.T, srv types.MsgServer, ctx sdk.Context, total int64) {
	t.Helper()
	_, err := srv.RegisterBudget(ctxWrap(ctx), &types.MsgRegisterBudget{
		Signer: holderAddr, BudgetId: "budget1", HolderDid: "did:pokd:holder1",
		FundingSource: "foundation_grant", FundingEvidenceHash: hash32,
		Currency: "USD", TotalAmount: total,
	})
	require.NoError(t, err)
}

func defineTask(t *testing.T, srv types.MsgServer, ctx sdk.Context, amount int64) {
	t.Helper()
	_, err := srv.DefineServiceTask(ctxWrap(ctx), &types.MsgDefineServiceTask{
		Signer: holderAddr, TaskId: "task1", BudgetId: "budget1",
		TitleHash: hash32, AcceptanceHash: hash32,
		RewardAmount: amount, Currency: "USD",
		EvaluatorDid: "did:pokd:evaluator1", ContributorDid: "did:pokd:contrib1",
	})
	require.NoError(t, err)
}

func approveTask(t *testing.T, srv types.MsgServer, ctx sdk.Context) {
	t.Helper()
	_, err := srv.AcceptServiceTask(ctxWrap(ctx), &types.MsgAcceptServiceTask{Signer: contribAddr, TaskId: "task1"})
	require.NoError(t, err)

	proofResp, err := srv.SubmitContributionProof(ctxWrap(ctx), &types.MsgSubmitContributionProof{
		Signer: contribAddr, Did: "did:pokd:contrib1", Kind: "pomv",
		EvidenceHash: hash32, TaskId: "task1", Epoch: 1, VerifierPubkey: hash32,
	})
	require.NoError(t, err)

	_, err = srv.CompleteServiceTask(ctxWrap(ctx), &types.MsgCompleteServiceTask{
		Signer: contribAddr, TaskId: "task1", ProofId: proofResp.ProofId,
	})
	require.NoError(t, err)

	_, err = srv.EvaluateServiceTask(ctxWrap(ctx), &types.MsgEvaluateServiceTask{
		Signer: evaluatorAddr, TaskId: "task1", Approved: true,
	})
	require.NoError(t, err)
}

func TestFundedServiceTaskFlow(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 10000)
	defineTask(t, srv, ctx, 5000)
	approveTask(t, srv, ctx)

	_, err := srv.IssueServiceReward(ctxWrap(ctx), &types.MsgIssueServiceReward{
		Signer: holderAddr, RewardId: "reward1", TaskId: "task1", RightsId: "per:right:abc",
	})
	require.NoError(t, err)

	budget, _, err := k.GetBudget(ctx, "budget1")
	require.NoError(t, err)
	require.Equal(t, int64(5000), budget.SpentAmount)

	reward, found, err := k.GetReward(ctx, "reward1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.RewardPending, reward.State)
	require.Equal(t, int64(5000), reward.Amount)
}

func TestUnfundedTaskRejected(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 1000)

	_, err := srv.DefineServiceTask(ctxWrap(ctx), &types.MsgDefineServiceTask{
		Signer: holderAddr, TaskId: "task-big", BudgetId: "budget1",
		TitleHash: hash32, AcceptanceHash: hash32,
		RewardAmount: 5000, Currency: "USD",
		EvaluatorDid: "did:pokd:evaluator1", ContributorDid: "did:pokd:contrib1",
	})
	require.Error(t, err)
}

func TestIssueBeforeApprovalRejected(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 10000)
	defineTask(t, srv, ctx, 1000)

	_, err := srv.IssueServiceReward(ctxWrap(ctx), &types.MsgIssueServiceReward{
		Signer: holderAddr, RewardId: "reward-early", TaskId: "task1",
	})
	require.Error(t, err)
}

func TestSettlementConfirmationRequired(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 10000)
	defineTask(t, srv, ctx, 5000)
	approveTask(t, srv, ctx)
	_, err := srv.IssueServiceReward(ctxWrap(ctx), &types.MsgIssueServiceReward{
		Signer: holderAddr, RewardId: "reward1", TaskId: "task1",
	})
	require.NoError(t, err)

	// Cannot settle without a linked confirmed settlement.
	_, err = srv.MarkRewardSettled(ctxWrap(ctx), &types.MsgMarkRewardSettled{Signer: authorityAddr, RewardId: "reward1"})
	require.Error(t, err)

	// Pending settlement is not enough (fresh chain: link pending, mark fails).
	k2, ctx2, _ := setup(t)
	srv2 := keeper.NewMsgServerImpl(k2)
	registerBudget(t, srv2, ctx2, 10000)
	defineTask(t, srv2, ctx2, 5000)
	approveTask(t, srv2, ctx2)
	_, err = srv2.IssueServiceReward(ctxWrap(ctx2), &types.MsgIssueServiceReward{
		Signer: holderAddr, RewardId: "reward1", TaskId: "task1",
	})
	require.NoError(t, err)
	_, err = srv2.LinkRewardSettlement(ctxWrap(ctx2), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-pending",
	})
	require.NoError(t, err)
	_, err = srv2.MarkRewardSettled(ctxWrap(ctx2), &types.MsgMarkRewardSettled{Signer: authorityAddr, RewardId: "reward1"})
	require.Error(t, err)

	// Confirmed settlement settles the reward; re-linking to a different
	// settlement afterwards is rejected (audit R3-04).
	_, err = srv.LinkRewardSettlement(ctxWrap(ctx), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-1",
	})
	require.NoError(t, err)
	_, err = srv.LinkRewardSettlement(ctxWrap(ctx), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-pending",
	})
	require.Error(t, err, "re-linking to a different settlement must fail")
	_, err = srv.MarkRewardSettled(ctxWrap(ctx), &types.MsgMarkRewardSettled{Signer: authorityAddr, RewardId: "reward1"})
	require.NoError(t, err)

	reward, _, _ := k.GetReward(ctx, "reward1")
	require.Equal(t, types.RewardSettled, reward.State)
}

func TestGoodnessPointsAreRecognitionOnly(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	_, err := srv.AwardGoodnessPoints(ctxWrap(ctx), &types.MsgAwardGoodnessPoints{
		Signer: holderAddr, Did: "did:pokd:contrib1", Amount: 10, ReasonHash: hash32,
	})
	require.Error(t, err, "only authority awards")

	_, err = srv.AwardGoodnessPoints(ctxWrap(ctx), &types.MsgAwardGoodnessPoints{
		Signer: authorityAddr, Did: "did:pokd:contrib1", Amount: 10, ReasonHash: hash32,
	})
	require.NoError(t, err)

	g, _, err := k.GetGoodness(ctx, "did:pokd:contrib1")
	require.NoError(t, err)
	require.Equal(t, uint64(10), g.Balance)
	// There is deliberately no transfer or redemption message in the module.
}

func TestBadgesAndReputation(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	// Badge requires at least one contribution proof for the subject.
	_, err := srv.AwardBadge(ctxWrap(ctx), &types.MsgAwardBadge{
		Signer: authorityAddr, BadgeId: "badge-early", Did: "did:pokd:contrib1",
		BadgeType: "mobile_verifier", CriteriaHash: hash32,
	})
	require.Error(t, err)

	// Submit a proof for contrib1.
	_, err = srv.SubmitContributionProof(ctxWrap(ctx), &types.MsgSubmitContributionProof{
		Signer: contribAddr, Did: "did:pokd:contrib1", Kind: "pomv", EvidenceHash: hash32,
		TaskId: "task1", VerifierPubkey: hash32, Epoch: 1,
	})
	require.NoError(t, err)

	// Unknown badge type rejected.
	_, err = srv.AwardBadge(ctxWrap(ctx), &types.MsgAwardBadge{
		Signer: authorityAddr, BadgeId: "badge-x", Did: "did:pokd:contrib1",
		BadgeType: "superstar", CriteriaHash: hash32,
	})
	require.Error(t, err)

	// Non-authority cannot award.
	_, err = srv.AwardBadge(ctxWrap(ctx), &types.MsgAwardBadge{
		Signer: holderAddr, BadgeId: "badge-1", Did: "did:pokd:contrib1",
		BadgeType: "mobile_verifier", CriteriaHash: hash32,
	})
	require.Error(t, err)

	for _, badgeType := range []string{"genesis_pioneer", "mobile_verifier", "per_explorer", "agent_operator", "security_guardian", "network_builder"} {
		_, err := srv.AwardBadge(ctxWrap(ctx), &types.MsgAwardBadge{
			Signer: authorityAddr, BadgeId: "badge-" + badgeType, Did: "did:pokd:contrib1",
			BadgeType: badgeType, CriteriaHash: hash32,
		})
		require.NoError(t, err, badgeType)
	}

	badges, err := k.GetBadgesByDid(ctx, "did:pokd:contrib1")
	require.NoError(t, err)
	require.Len(t, badges, 6)

	// Revoke one badge.
	_, err = srv.RevokeBadge(ctxWrap(ctx), &types.MsgRevokeBadge{Signer: authorityAddr, BadgeId: "badge-genesis_pioneer"})
	require.NoError(t, err)
	badge, _, _ := k.GetBadge(ctx, "badge-genesis_pioneer")
	require.Equal(t, types.BadgeRevoked, badge.Status)

	// Reputation update is authority-only and proof-counted by the keeper.
	_, err = srv.UpdateReputation(ctxWrap(ctx), &types.MsgUpdateReputation{
		Signer: contribAddr, Did: "did:pokd:contrib1", EarnedPoints: 100, EvidenceHash: hash32,
	})
	require.Error(t, err)

	_, err = srv.UpdateReputation(ctxWrap(ctx), &types.MsgUpdateReputation{
		Signer: authorityAddr, Did: "did:pokd:contrib1", EarnedPoints: 100, InvalidCount: 1, EvidenceHash: hash32,
	})
	require.NoError(t, err)
	rep, found, err := k.GetReputation(ctx, "did:pokd:contrib1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(100), rep.EarnedPoints)
	require.Equal(t, uint64(1), rep.ProofsCount)
}

func TestEligibilityEvaluation(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	// Non-authority cannot evaluate.
	_, err := srv.EvaluateEligibility(ctxWrap(ctx), &types.MsgEvaluateEligibility{
		Signer: holderAddr, Did: "did:pokd:contrib1", CriteriaHash: hash32, MinProofs: 1,
	})
	require.Error(t, err)

	// No proofs yet -> not eligible.
	resp, err := srv.EvaluateEligibility(ctxWrap(ctx), &types.MsgEvaluateEligibility{
		Signer: authorityAddr, Did: "did:pokd:contrib1", CriteriaHash: hash32, MinProofs: 1,
	})
	require.NoError(t, err)
	require.False(t, resp.Eligible)
	require.Equal(t, uint64(0), resp.ProofsCount)

	// One proof -> eligible.
	_, err = srv.SubmitContributionProof(ctxWrap(ctx), &types.MsgSubmitContributionProof{
		Signer: contribAddr, Did: "did:pokd:contrib1", Kind: "pomv", EvidenceHash: hash32,
		TaskId: "task1", VerifierPubkey: hash32, Epoch: 1,
	})
	require.NoError(t, err)
	resp, err = srv.EvaluateEligibility(ctxWrap(ctx), &types.MsgEvaluateEligibility{
		Signer: authorityAddr, Did: "did:pokd:contrib1", CriteriaHash: hash32, MinProofs: 1,
	})
	require.NoError(t, err)
	require.True(t, resp.Eligible)
	require.Equal(t, uint64(1), resp.ProofsCount)

	rec, found, err := k.GetEligibility(ctx, "did:pokd:contrib1", hash32)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, rec.Eligible)
}

func TestRejectedEvaluation(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 10000)
	defineTask(t, srv, ctx, 1000)

	_, err := srv.AcceptServiceTask(ctxWrap(ctx), &types.MsgAcceptServiceTask{Signer: contribAddr, TaskId: "task1"})
	require.NoError(t, err)
	proofResp, err := srv.SubmitContributionProof(ctxWrap(ctx), &types.MsgSubmitContributionProof{
		Signer: contribAddr, Did: "did:pokd:contrib1", Kind: "pomv", EvidenceHash: hash32,
		TaskId: "task1", VerifierPubkey: hash32, Epoch: 1,
	})
	require.NoError(t, err)
	_, err = srv.CompleteServiceTask(ctxWrap(ctx), &types.MsgCompleteServiceTask{
		Signer: contribAddr, TaskId: "task1", ProofId: proofResp.ProofId,
	})
	require.NoError(t, err)
	_, err = srv.EvaluateServiceTask(ctxWrap(ctx), &types.MsgEvaluateServiceTask{
		Signer: evaluatorAddr, TaskId: "task1", Approved: false,
	})
	require.NoError(t, err)

	task, _, _ := k.GetTask(ctx, "task1")
	require.Equal(t, types.TaskRejected, task.State)

	budget, _, _ := k.GetBudget(ctx, "budget1")
	require.Equal(t, int64(0), budget.SpentAmount, "rejected work spends nothing")
}
