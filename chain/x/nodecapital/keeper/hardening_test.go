package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/nodecapital/keeper"
	"github.com/pokd/pokd/chain/x/nodecapital/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
)

func TestRevenuePayeePauseAndRotation(t *testing.T) {
	k, ctx, _, settle := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	publishProject(t, srv, ctx, []string{types.SupportDonation}, nil)

	_, err := srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "ord1", CustomerDid: "did:pokd:customer1",
		NodeId: "node1", ServiceType: "rpc", BudgetId: "budget1", Amount: 10000, Currency: "USD",
	})
	require.NoError(t, err)
	_, err = srv.AcceptOrder(wrap(ctx), &types.MsgAcceptOrder{Signer: operatorAddr, OrderId: "ord1"})
	require.NoError(t, err)
	_, err = srv.CompleteOrder(wrap(ctx), &types.MsgCompleteOrder{Signer: operatorAddr, OrderId: "ord1", ProofId: "proof1"})
	require.NoError(t, err)
	_, err = srv.AcceptDelivery(wrap(ctx), &types.MsgAcceptDelivery{Signer: customerAddr, OrderId: "ord1"})
	require.NoError(t, err)
	_, err = srv.RecordRevenue(wrap(ctx), &types.MsgRecordRevenue{
		Signer: authorityAddr, RevenueId: "rev1", OrderId: "ord1",
		GrossAmount: 10000, OperatingCost: 2000, Reserve: 1000,
		OperatorBps: 10000, BackerBps: 0,
	})
	require.NoError(t, err)

	// Wrong payee rejected.
	settle.records["settle-bad-payee"] = &settlementtypes.SettlementRecord{
		SettlementId: "settle-bad-payee", Amount: 10000, Currency: "USD",
		Status: settlementtypes.SettlementSettled, PayerRef: "did:pokd:customer1", PayeeRef: "did:pokd:hacker",
	}
	_, err = srv.LinkRevenueSettlement(wrap(ctx), &types.MsgLinkRevenueSettlement{
		Signer: authorityAddr, RevenueId: "rev1", SettlementId: "settle-bad-payee",
	})
	require.Error(t, err)

	// Paused blocks link/mark.
	settle.paused = true
	_, err = srv.LinkRevenueSettlement(wrap(ctx), &types.MsgLinkRevenueSettlement{
		Signer: authorityAddr, RevenueId: "rev1", SettlementId: "settle-1",
	})
	require.Error(t, err)

	settle.paused = false
	_, err = srv.LinkRevenueSettlement(wrap(ctx), &types.MsgLinkRevenueSettlement{
		Signer: authorityAddr, RevenueId: "rev1", SettlementId: "settle-1",
	})
	require.NoError(t, err)

	settle.paused = true
	_, err = srv.MarkRevenueSettled(wrap(ctx), &types.MsgMarkRevenueSettled{
		Signer: authorityAddr, RevenueId: "rev1",
	})
	require.Error(t, err)

	settle.paused = false
	_, err = srv.MarkRevenueSettled(wrap(ctx), &types.MsgMarkRevenueSettled{
		Signer: authorityAddr, RevenueId: "rev1",
	})
	require.NoError(t, err)

	newAuth := sdk.AccAddress([]byte("new-nc-authority____")).String()
	_, err = srv.RotateAuthority(wrap(ctx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	qResp, err := keeper.NewQueryServer(k).Params(wrap(ctx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)
}
