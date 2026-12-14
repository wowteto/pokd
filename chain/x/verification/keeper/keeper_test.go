package keeper_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	"github.com/pokd/pokd/chain/x/verification/keeper"
	"github.com/pokd/pokd/chain/x/verification/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	relayerAddr   = sdk.AccAddress(bytes.Repeat([]byte{8}, 20)).String()
	taskInput     = bytes.Repeat([]byte{0xAB}, 32)
	taskDeadline  = int64(100)
	testHeight    = int64(10)
)

func setup(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeight(testHeight)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	k := keeper.NewKeeper(ss, encCfg.Codec)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{
			Authority:        authorityAddr,
			EpochLength:      100,
			MinVerifiers:     1,
			MaxTasksPerBlock: 10,
		},
	}))
	return k, ctx
}

type verifierKey struct {
	did  string
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

func newKey(t *testing.T, did string) verifierKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	return verifierKey{did: did, pub: pub, priv: priv}
}

func register(t *testing.T, srv types.MsgServer, ctx sdk.Context, key verifierKey) {
	t.Helper()
	pop := ed25519.Sign(key.priv, types.RegistrationBytes(key.did, key.pub, relayerAddr))
	_, err := srv.RegisterVerifier(sdk.WrapSDKContext(ctx), &types.MsgRegisterVerifier{
		Signer:        relayerAddr,
		Did:           key.did,
		Ed25519Pubkey: key.pub,
		PopSignature:  pop,
	})
	require.NoError(t, err)
}

func registerKeys(t *testing.T, srv types.MsgServer, ctx sdk.Context, n int) []verifierKey {
	t.Helper()
	keys := make([]verifierKey, 0, n)
	for i := 0; i < n; i++ {
		k := newKey(t, "did:pokd:v"+string(rune('0'+i)))
		register(t, srv, ctx, k)
		keys = append(keys, k)
	}
	return keys
}

func createTask(t *testing.T, srv types.MsgServer, ctx sdk.Context, q uint32, assigned [][]byte) string {
	t.Helper()
	resp, err := srv.CreateTask(sdk.WrapSDKContext(ctx), &types.MsgCreateTask{
		Signer:               authorityAddr,
		TaskType:             "block_header",
		InputHash:            taskInput,
		Epoch:                1,
		RequiredAttestations: q,
		DeadlineHeight:       taskDeadline,
		AssignedVerifiers:    assigned,
	})
	require.NoError(t, err)
	return resp.TaskId
}

func attestation(t *testing.T, ctx sdk.Context, key verifierKey, taskID string, result string, resultHash []byte, nonce uint64) *types.MsgSubmitAttestation {
	t.Helper()
	signed := types.AttestationBytes(ctx.ChainID(), taskID, taskInput, key.pub, result, resultHash, testHeight, nonce)
	return &types.MsgSubmitAttestation{
		Signer:         relayerAddr,
		TaskId:         taskID,
		VerifierPubkey: key.pub,
		Result:         result,
		ResultHash:     resultHash,
		Height:         testHeight,
		Nonce:          nonce,
		Signature:      ed25519.Sign(key.priv, signed),
	}
}

func TestRegisterVerifier(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	key := newKey(t, "did:pokd:v1")

	badPop := ed25519.Sign(key.priv, []byte("wrong message"))
	_, err := srv.RegisterVerifier(sdk.WrapSDKContext(ctx), &types.MsgRegisterVerifier{
		Signer: relayerAddr, Did: key.did, Ed25519Pubkey: key.pub, PopSignature: badPop,
	})
	require.Error(t, err)

	register(t, srv, ctx, key)
	v, found, err := k.GetVerifier(ctx, key.did)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.StatusActive, v.Status)

	// Duplicate DID and duplicate key are rejected.
	_, err = srv.RegisterVerifier(sdk.WrapSDKContext(ctx), &types.MsgRegisterVerifier{
		Signer: relayerAddr, Did: key.did, Ed25519Pubkey: key.pub,
		PopSignature: ed25519.Sign(key.priv, types.RegistrationBytes(key.did, key.pub, relayerAddr)),
	})
	require.Error(t, err)
}

func TestCreateTaskAuthorizationAndSelection(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 4)

	// Unauthorized creator.
	_, err := srv.CreateTask(sdk.WrapSDKContext(ctx), &types.MsgCreateTask{
		Signer: relayerAddr, TaskType: "block_header", InputHash: taskInput, Epoch: 1,
		RequiredAttestations: 2, DeadlineHeight: taskDeadline,
	})
	require.Error(t, err)

	// Auto-selection returns q distinct active verifiers from the pool.
	resp1, err := srv.CreateTask(sdk.WrapSDKContext(ctx), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "block_header", InputHash: taskInput, Epoch: 1,
		RequiredAttestations: 2, DeadlineHeight: taskDeadline,
	})
	require.NoError(t, err)
	require.Len(t, resp1.AssignedVerifiers, 2)
	require.NotEqual(t, resp1.AssignedVerifiers[0], resp1.AssignedVerifiers[1])

	// Identical creation parameters collide on the deterministic task id.
	_, err = srv.CreateTask(sdk.WrapSDKContext(ctx), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "block_header", InputHash: taskInput, Epoch: 1,
		RequiredAttestations: 2, DeadlineHeight: taskDeadline,
	})
	require.Error(t, err)

	// Explicit assignment requires active verifiers.
	_, err = srv.CreateTask(sdk.WrapSDKContext(ctx), &types.MsgCreateTask{
		Signer: authorityAddr, TaskType: "state", InputHash: taskInput, Epoch: 2,
		RequiredAttestations: 1, DeadlineHeight: taskDeadline,
		AssignedVerifiers: [][]byte{keys[0].pub},
	})
	require.NoError(t, err)
}

func TestAttestationQuorumCreatesPomv(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 4)
	assigned := [][]byte{keys[0].pub, keys[1].pub, keys[2].pub}
	taskID := createTask(t, srv, ctx, 2, assigned)
	resultHash := bytes.Repeat([]byte{0x11}, 32)

	resp, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[0], taskID, types.ResultValid, resultHash, 1))
	require.NoError(t, err)
	require.False(t, resp.TaskFinalized)

	resp, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[1], taskID, types.ResultValid, resultHash, 1))
	require.NoError(t, err)
	require.True(t, resp.TaskFinalized)
	require.Equal(t, types.TaskVerified, resp.TaskStatus)

	pomv, err := k.GetPomv(ctx, taskID)
	require.NoError(t, err)
	require.Len(t, pomv, 2)

	task, _, err := k.GetTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, types.ResultValid, task.AcceptedResult)
	require.Equal(t, resultHash, task.AcceptedResultHash)
}

func TestAttestationRejections(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 4)
	taskID := createTask(t, srv, ctx, 2, [][]byte{keys[0].pub, keys[1].pub})
	resultHash := bytes.Repeat([]byte{0x11}, 32)

	// Not assigned.
	_, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[2], taskID, types.ResultValid, resultHash, 1))
	require.Error(t, err)

	// Invalid signature.
	bad := attestation(t, ctx, keys[0], taskID, types.ResultValid, resultHash, 1)
	bad.Signature[0] ^= 0xFF
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctx), bad)
	require.Error(t, err)

	// Valid then duplicate.
	good := attestation(t, ctx, keys[0], taskID, types.ResultValid, resultHash, 1)
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctx), good)
	require.NoError(t, err)
	_, err = srv.SubmitAttestation(sdk.WrapSDKContext(ctx), good)
	require.Error(t, err)
}

func TestConflictingAttestationsOpenDispute(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 4)
	taskID := createTask(t, srv, ctx, 2, [][]byte{keys[0].pub, keys[1].pub, keys[2].pub})

	_, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[0], taskID, types.ResultValid, bytes.Repeat([]byte{0x11}, 32), 1))
	require.NoError(t, err)
	resp, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[1], taskID, types.ResultInvalid, bytes.Repeat([]byte{0x22}, 32), 2))
	require.NoError(t, err)
	require.True(t, resp.TaskFinalized)
	require.Equal(t, types.TaskDisputed, resp.TaskStatus)

	disputes, err := k.GetAllDisputes(ctx)
	require.NoError(t, err)
	require.Len(t, disputes, 1)
	require.Equal(t, types.DisputeOpen, disputes[0].Status)
}

func TestDeadlineExpiresTask(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 2)
	taskID := createTask(t, srv, ctx, 1, [][]byte{keys[0].pub})

	lateCtx := ctx.WithBlockHeight(taskDeadline + 1)
	att := attestation(t, ctx, keys[0], taskID, types.ResultValid, bytes.Repeat([]byte{0x11}, 32), 1)
	att.Height = testHeight // still valid execution height
	_, err := srv.SubmitAttestation(sdk.WrapSDKContext(lateCtx), att)
	require.Error(t, err)

	task, _, err := k.GetTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, types.TaskExpired, task.Status)
}

func TestOpenAndResolveDispute(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 3)
	taskID := createTask(t, srv, ctx, 2, [][]byte{keys[0].pub, keys[1].pub})

	reasonHex := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	resp, err := srv.OpenDispute(sdk.WrapSDKContext(ctx), &types.MsgOpenDispute{
		Signer: relayerAddr, TaskId: taskID, ReasonHash: reasonHex,
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.DisputeId)

	// Only the authority may resolve.
	_, err = srv.ResolveDispute(sdk.WrapSDKContext(ctx), &types.MsgResolveDispute{Signer: relayerAddr, DisputeId: resp.DisputeId, Valid: false})
	require.Error(t, err)

	_, err = srv.ResolveDispute(sdk.WrapSDKContext(ctx), &types.MsgResolveDispute{Signer: authorityAddr, DisputeId: resp.DisputeId, Valid: false})
	require.NoError(t, err)

	dispute, found, err := k.GetDispute(ctx, resp.DisputeId)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.DisputeResolvedInvalid, dispute.Status)
	task, _, err := k.GetTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, types.TaskRejected, task.Status)
}

func TestGenesisRoundTrip(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	keys := registerKeys(t, srv, ctx, 3)
	taskID := createTask(t, srv, ctx, 2, [][]byte{keys[0].pub, keys[1].pub})
	_, err := srv.SubmitAttestation(sdk.WrapSDKContext(ctx), attestation(t, ctx, keys[0], taskID, types.ResultValid, bytes.Repeat([]byte{0x11}, 32), 1))
	require.NoError(t, err)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.Verifiers, 3)
	require.Len(t, exported.Tasks, 1)
	require.Len(t, exported.Attestations, 1)

	k2, ctx2 := setup(t)
	require.NoError(t, k2.InitGenesis(ctx2, exported))
	exported2, err := k2.ExportGenesis(ctx2)
	require.NoError(t, err)
	require.Len(t, exported2.Verifiers, 3)
	require.Len(t, exported2.Tasks, 1)
	require.Len(t, exported2.Attestations, 1)
}
