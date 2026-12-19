package keeper_test

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/verification/keeper"
	"github.com/pokd/pokd/chain/x/verification/types"
)

func TestResolveDisputeRejectsTieInsteadOfAlphabeticalPick(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 3)

	// Task requires quorum=2 so conflicting 1 valid vs 1 invalid triggers protocol dispute.
	taskID := createTask(t, srv, ctx, 2, [][]byte{keys[0].pub, keys[1].pub, keys[2].pub})
	_, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[0], taskID, types.ResultValid, bytes.Repeat([]byte{0x11}, 32), 1))
	require.NoError(t, err)
	resp, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[1], taskID, types.ResultInvalid, bytes.Repeat([]byte{0x22}, 32), 1))
	require.NoError(t, err)
	require.Equal(t, types.TaskDisputed, resp.TaskStatus)

	disputes, err := k.GetAllDisputes(ctx)
	require.NoError(t, err)
	require.Len(t, disputes, 1)

	// Resolving Valid=true on a 1-1 tie must NOT pick "invalid" lexicographically.
	_, err = srv.ResolveDispute(sdk.WrapSDKContext(ctx), &types.MsgResolveDispute{
		Signer: authorityAddr, DisputeId: disputes[0].DisputeId, Valid: true,
	})
	require.Error(t, err)

	// Resolving Valid=false succeeds cleanly and rejects task.
	_, err = srv.ResolveDispute(sdk.WrapSDKContext(ctx), &types.MsgResolveDispute{
		Signer: authorityAddr, DisputeId: disputes[0].DisputeId, Valid: false,
	})
	require.NoError(t, err)
	task, _, err := k.GetTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, types.TaskRejected, task.Status)
}

func TestVerifierMonotonicNonceBlockHashWindowAndEndBlockExpiry(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 2)

	// Feed BeginBlock for height testHeight+1 with LastBlockId.Hash at testHeight.
	canonicalHash := bytes.Repeat([]byte{0xCD}, 32)
	ctxNext := ctx.WithBlockHeader(cmtproto.Header{
		Height:      testHeight + 1,
		LastBlockId: cmtproto.BlockID{Hash: canonicalHash},
	})
	require.NoError(t, k.BeginBlock(sdk.WrapSDKContext(ctxNext)))

	// Task1 verifies at testHeight using block_header: mismatched result_hash fails, matching succeeds.
	tResp1, err := srv.CreateTask(sdk.WrapSDKContext(ctxNext), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "block_header", InputHash: taskInput,
		Epoch: 1, RequiredAttestations: 1, DeadlineHeight: testHeight + 5,
		AssignedVerifiers: [][]byte{keys[0].pub},
	})
	require.NoError(t, err)

	badHash := bytes.Repeat([]byte{0xEE}, 32)
	signedBad := types.AttestationBytes(ctxNext.ChainID(), tResp1.TaskId, taskInput, keys[0].pub, types.ResultValid, badHash, testHeight, 5)
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctxNext), &types.MsgSubmitAttestation{
		Signer: relayerAddr, TaskId: tResp1.TaskId, VerifierPubkey: keys[0].pub,
		Result: types.ResultValid, ResultHash: badHash, Height: testHeight, Nonce: 5,
		Signature: ed25519.Sign(keys[0].priv, signedBad),
	})
	require.Error(t, err)

	signedOK := types.AttestationBytes(ctxNext.ChainID(), tResp1.TaskId, taskInput, keys[0].pub, types.ResultValid, canonicalHash, testHeight, 5)
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctxNext), &types.MsgSubmitAttestation{
		Signer: relayerAddr, TaskId: tResp1.TaskId, VerifierPubkey: keys[0].pub,
		Result: types.ResultValid, ResultHash: canonicalHash, Height: testHeight, Nonce: 5,
		Signature: ed25519.Sign(keys[0].priv, signedOK),
	})
	require.NoError(t, err)

	// Reusing or lowering nonce <= 5 on another task for keys[0] must fail.
	tResp2, err := srv.CreateTask(sdk.WrapSDKContext(ctxNext), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "state", InputHash: taskInput,
		Epoch: 1, RequiredAttestations: 1, DeadlineHeight: testHeight + 5,
		AssignedVerifiers: [][]byte{keys[0].pub},
	})
	require.NoError(t, err)
	signedStale := types.AttestationBytes(ctxNext.ChainID(), tResp2.TaskId, taskInput, keys[0].pub, types.ResultValid, canonicalHash, testHeight, 5)
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctxNext), &types.MsgSubmitAttestation{
		Signer: relayerAddr, TaskId: tResp2.TaskId, VerifierPubkey: keys[0].pub,
		Result: types.ResultValid, ResultHash: canonicalHash, Height: testHeight, Nonce: 5,
		Signature: ed25519.Sign(keys[0].priv, signedStale),
	})
	require.Error(t, err)

	// EndBlock after DeadlineHeight automatically expires tResp2.
	expiredCtx := ctxNext.WithBlockHeight(testHeight + 6)
	require.NoError(t, k.EndBlock(sdk.WrapSDKContext(expiredCtx)))
	t2, found, err := k.GetTask(expiredCtx, tResp2.TaskId)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.TaskExpired, t2.Status)

	// Rolling window prunes entries older than RollingBlockHashWindow.
	farCtx := ctx.WithBlockHeader(cmtproto.Header{
		Height:      testHeight + types.RollingBlockHashWindow + 10,
		LastBlockId: cmtproto.BlockID{Hash: bytes.Repeat([]byte{0x44}, 32)},
	})
	require.NoError(t, k.BeginBlock(sdk.WrapSDKContext(farCtx)))
	_, stillPresent, err := k.GetBlockHash(farCtx, testHeight)
	require.NoError(t, err)
	require.False(t, stillPresent)

	// MaxTasksPerBlock enforcement, authority rotation & params query.
	_, err = srv.UpdateParams(sdk.WrapSDKContext(farCtx), &types.MsgUpdateParams{
		Signer: authorityAddr,
		Params: &types.Params{Authority: authorityAddr, EpochLength: 50, MinVerifiers: 1, MaxTasksPerBlock: 1},
	})
	require.NoError(t, err)
	_, err = srv.CreateTask(sdk.WrapSDKContext(farCtx), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "state", InputHash: taskInput,
		Epoch: 1, RequiredAttestations: 1, DeadlineHeight: farCtx.BlockHeight() + 10,
		AssignedVerifiers: [][]byte{keys[0].pub},
	})
	require.NoError(t, err)
	_, err = srv.CreateTask(sdk.WrapSDKContext(farCtx), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "state", InputHash: taskInput,
		Epoch: 2, RequiredAttestations: 1, DeadlineHeight: farCtx.BlockHeight() + 10,
		AssignedVerifiers: [][]byte{keys[0].pub},
	})
	require.Error(t, err)

	newAuth := sdk.AccAddress(bytes.Repeat([]byte{7}, 20)).String()
	_, err = srv.RotateAuthority(sdk.WrapSDKContext(farCtx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	qResp, err := keeper.NewQueryServer(k).Params(sdk.WrapSDKContext(farCtx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)

	// Paginated Attestations query with StartAfter + Limit.
	attPage, err := keeper.NewQueryServer(k).Attestations(sdk.WrapSDKContext(ctxNext), &types.QueryAttestationsRequest{
		TaskId: tResp1.TaskId, Limit: 10,
	})
	require.NoError(t, err)
	require.Len(t, attPage.Attestations, 1)
	_ = fmt.Sprint(hex.EncodeToString(keys[0].pub))
}
