package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/rights/keeper"
	"github.com/pokd/pokd/chain/x/rights/types"
	pertypes "github.com/pokd/pokd/per/types"
)

func TestRightsTwoStepIssuerApprovedTransferAndSecondaryIndexes(t *testing.T) {
	k, ctx, idMock := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	q := keeper.NewQueryServer(k)

	// Distinct issuer addr(1) vs holder1 addr(3) vs new holder did:pokd:a1 addr(4).
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Transferability = pertypes.IssuerApproved
	})
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	// Secondary index finds right under holder1.
	byH1, err := q.RightsByHolder(srvContext(ctx), &types.QueryRightsByHolderRequest{HolderRef: "did:pokd:holder1"})
	require.NoError(t, err)
	require.Len(t, byH1.Rights, 1)

	// Holder1 requests transfer to did:pokd:a1 -> enters PendingTransfer.
	_, err = srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:a1",
	})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "did:pokd:holder1", rec.HolderRef)
	require.Equal(t, "did:pokd:a1", rec.PendingTransferTo)

	// Non-issuer cannot approve transfer.
	_, err = srv.ApproveTransfer(srvContext(ctx), &types.MsgApproveTransfer{
		Signer: addr(3), RightsId: id, Approve: true,
	})
	require.Error(t, err)

	// Issuer approves transfer -> moves to did:pokd:a1 and updates secondary index cleanly!
	_, err = srv.ApproveTransfer(srvContext(ctx), &types.MsgApproveTransfer{
		Signer: addr(1), RightsId: id, Approve: true,
	})
	require.NoError(t, err)
	rec, _, _ = k.GetRight(ctx, id)
	require.Equal(t, "did:pokd:a1", rec.HolderRef)
	require.Empty(t, rec.PendingTransferTo)

	byH1After, err := q.RightsByHolder(srvContext(ctx), &types.QueryRightsByHolderRequest{HolderRef: "did:pokd:holder1"})
	require.NoError(t, err)
	require.Empty(t, byH1After.Rights)
	byA1After, err := q.RightsByHolder(srvContext(ctx), &types.QueryRightsByHolderRequest{HolderRef: "did:pokd:a1"})
	require.NoError(t, err)
	require.Len(t, byA1After.Rights, 1)

	// SettleRight via bound EVM address while respecting pause!
	idMock.payAddrs = map[string]string{"0xabc0000000000000000000000000000000000001": "did:pokd:a1"}
	_, err = srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(4), Definition: defBz, ActionSeq: 4})
	require.NoError(t, err)
	testSettlement.records["settle-ok"].RightsId = id
	testSettlement.records["settle-ok"].PayeeRef = "0xabc0000000000000000000000000000000000001"

	testSettlement.paused = true
	_, err = srv.SettleRight(srvContext(ctx), &types.MsgSettleRight{Signer: authorityAddr, Definition: defBz, ActionSeq: 5, SettlementId: "settle-ok"})
	require.Error(t, err)

	testSettlement.paused = false
	_, err = srv.SettleRight(srvContext(ctx), &types.MsgSettleRight{Signer: authorityAddr, Definition: defBz, ActionSeq: 5, SettlementId: "settle-ok"})
	require.NoError(t, err)

	// Rotate authority.
	newAuth := sdk.AccAddress([]byte("new-rights-auth_____")).String()
	_, err = srv.RotateAuthority(srvContext(ctx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	pResp, err := q.Params(srvContext(ctx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, pResp.Params.Authority)
}
