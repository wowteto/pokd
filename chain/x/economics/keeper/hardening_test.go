package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/economics/keeper"
	"github.com/pokd/pokd/chain/x/economics/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
)

func TestSettlementPayeePauseAndRotation(t *testing.T) {
	k, ctx, settle := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerBudget(t, srv, ctx, 10000)
	defineTask(t, srv, ctx, 5000)
	approveTask(t, srv, ctx)
	_, err := srv.IssueServiceReward(ctxWrap(ctx), &types.MsgIssueServiceReward{
		Signer: holderAddr, RewardId: "reward1", TaskId: "task1", RightsId: "right1",
	})
	require.NoError(t, err)

	// Wrong payee must be rejected even if payer matches.
	settle.records["settle-wrong-payee"] = &settlementtypes.SettlementRecord{
		SettlementId: "settle-wrong-payee", RewardId: "reward1", Status: settlementtypes.SettlementSettled,
		Amount: 5000, Currency: "USD", PayerRef: "did:pokd:holder1", PayeeRef: "did:pokd:stranger",
	}
	_, err = srv.LinkRewardSettlement(ctxWrap(ctx), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-wrong-payee",
	})
	require.Error(t, err)

	// Global pause blocks linking and settling.
	settle.paused = true
	_, err = srv.LinkRewardSettlement(ctxWrap(ctx), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-1",
	})
	require.Error(t, err)

	settle.paused = false
	_, err = srv.LinkRewardSettlement(ctxWrap(ctx), &types.MsgLinkRewardSettlement{
		Signer: holderAddr, RewardId: "reward1", SettlementId: "settle-1",
	})
	require.NoError(t, err)

	settle.paused = true
	_, err = srv.MarkRewardSettled(ctxWrap(ctx), &types.MsgMarkRewardSettled{
		Signer: authorityAddr, RewardId: "reward1",
	})
	require.Error(t, err)

	settle.paused = false
	_, err = srv.MarkRewardSettled(ctxWrap(ctx), &types.MsgMarkRewardSettled{
		Signer: authorityAddr, RewardId: "reward1",
	})
	require.NoError(t, err)

	// Authority rotation & query params.
	newAuth := sdk.AccAddress([]byte("new-econ-authority__")).String()
	_, err = srv.RotateAuthority(ctxWrap(ctx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	qResp, err := keeper.NewQueryServer(k).Params(ctxWrap(ctx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)
}
