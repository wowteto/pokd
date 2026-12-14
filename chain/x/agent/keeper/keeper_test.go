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

	"github.com/pokd/pokd/chain/x/agent/keeper"
	"github.com/pokd/pokd/chain/x/agent/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	principalAddr = sdk.AccAddress(bytes.Repeat([]byte{1}, 20)).String()
	agentAddr     = sdk.AccAddress(bytes.Repeat([]byte{2}, 20)).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
)

type mockIdentity struct {
	controllers map[string]map[string]bool
}

func (m *mockIdentity) IsController(_ sdk.Context, did, addr string) (bool, error) {
	return m.controllers[did][addr], nil
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now(), Height: 10})
	ctx = ctx.WithBlockTime(blockTime)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	id := &mockIdentity{controllers: map[string]map[string]bool{
		"did:pokd:principal1": {principalAddr: true},
		"did:pokd:subagent1":  {principalAddr: true},
		"did:pokd:agent1":     {agentAddr: true},
	}}
	k := keeper.NewKeeper(ss, encCfg.Codec, id)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: authorityAddr, EpochLength: 100},
	}))
	return k, ctx
}

func wrap(ctx sdk.Context) context.Context { return sdk.WrapSDKContext(ctx) }

func registerAgent(t *testing.T, srv types.MsgServer, ctx sdk.Context) {
	t.Helper()
	_, err := srv.RegisterAgent(wrap(ctx), &types.MsgRegisterAgent{
		Signer: agentAddr, AgentDid: "did:pokd:agent1", PrincipalDid: "did:pokd:principal1",
	})
	require.NoError(t, err)
}

func createDelegation(t *testing.T, srv types.MsgServer, ctx sdk.Context) {
	t.Helper()
	_, err := srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del1", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
		AllowedOps: []string{"pay", "view"}, AllowedCounterparties: []string{"did:pokd:merchant1"},
		MaxAmountPerTx: 100, MaxAmountPerEpoch: 1000, MaxOpsPerEpoch: 10,
		ExpiresAtHeight: 10000, ApprovalThreshold: 50,
	})
	require.NoError(t, err)
}

func TestDelegationAndExecution(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	createDelegation(t, srv, ctx)

	// Within scope and below approval threshold.
	_, err := srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "act1", DelegationId: "del1",
		Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 40,
	})
	require.NoError(t, err)

	audit, err := k.GetAuditByAgent(ctx, "did:pokd:agent1")
	require.NoError(t, err)
	require.Len(t, audit, 1)
	require.Equal(t, int64(40), audit[0].Amount)
}

func TestScopeAndLimits(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	createDelegation(t, srv, ctx)

	// Op outside scope.
	_, err := srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "a1", DelegationId: "del1", Op: "delete", Counterparty: "did:pokd:merchant1", Amount: 1,
	})
	require.Error(t, err)

	// Counterparty outside scope.
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "a2", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:stranger", Amount: 1,
	})
	require.Error(t, err)

	// Per-tx limit (100) exceeded.
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "a3", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 500,
	})
	require.Error(t, err)

	// Stranger cannot act as the agent.
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: principalAddr, ActionId: "a4", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 1,
	})
	require.Error(t, err)
}

func TestApprovalThreshold(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	createDelegation(t, srv, ctx)

	// Amount 80 > threshold 50 requires approval.
	_, err := srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "big1", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 80,
	})
	require.Error(t, err)

	_, err = srv.RequestApproval(wrap(ctx), &types.MsgRequestApproval{
		Signer: agentAddr, ApprovalId: "appr1", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 80,
	})
	require.NoError(t, err)

	// Agent cannot decide its own approval.
	_, err = srv.DecideApproval(wrap(ctx), &types.MsgDecideApproval{Signer: agentAddr, ApprovalId: "appr1", Approved: true})
	require.Error(t, err)

	_, err = srv.DecideApproval(wrap(ctx), &types.MsgDecideApproval{Signer: principalAddr, ApprovalId: "appr1", Approved: true})
	require.NoError(t, err)

	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "big1", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 80,
	})
	require.NoError(t, err)

	approval, _, err := k.GetApproval(ctx, "appr1")
	require.NoError(t, err)
	require.Equal(t, types.ApprovalUsed, approval.Status)

	// Approval is single-use.
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "big2", DelegationId: "del1", Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 80,
	})
	require.Error(t, err)
}

func TestRevocation(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	createDelegation(t, srv, ctx)

	_, err := srv.RevokeDelegation(wrap(ctx), &types.MsgRevokeDelegation{Signer: principalAddr, DelegationId: "del1"})
	require.NoError(t, err)

	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "after-revoke", DelegationId: "del1", Op: "view", Counterparty: "did:pokd:merchant1", Amount: 0,
	})
	require.Error(t, err)

	d, found, err := k.GetDelegation(ctx, "del1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.DelegationRevoked, d.Status)
}

func TestRedelegationRules(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)

	// Parent without re-delegation permission by default in this test setup:
	// createDelegation does not set AllowRedelegate.
	createDelegation(t, srv, ctx)
	_, err := srv.RegisterAgent(wrap(ctx), &types.MsgRegisterAgent{
		Signer: principalAddr, AgentDid: "did:pokd:subagent1", PrincipalDid: "did:pokd:principal1",
	})
	require.NoError(t, err)

	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del-child", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:subagent1",
		AllowedOps: []string{"pay"}, AllowedCounterparties: []string{"did:pokd:merchant1"},
		MaxAmountPerTx: 10, ExpiresAtHeight: 5000, ParentDelegationId: "del1",
	})
	require.Error(t, err, "parent forbids re-delegation")

	// With permission, widening scope still fails.
	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del-parent2", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
		AllowedOps: []string{"pay"}, AllowedCounterparties: []string{"did:pokd:merchant1"},
		MaxAmountPerTx: 100, ExpiresAtHeight: 9000, AllowRedelegate: true, ParentDelegationId: "",
	})
	require.NoError(t, err)

	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del-child2", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:subagent1",
		AllowedOps: []string{"pay", "delete"}, AllowedCounterparties: []string{"did:pokd:merchant1"},
		MaxAmountPerTx: 10, ExpiresAtHeight: 5000, ParentDelegationId: "del-parent2",
	})
	require.Error(t, err, "child scope wider than parent")

	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del-child-ok", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:subagent1",
		AllowedOps: []string{"pay"}, AllowedCounterparties: []string{"did:pokd:merchant1"},
		MaxAmountPerTx: 10, ExpiresAtHeight: 5000, ParentDelegationId: "del-parent2",
	})
	require.NoError(t, err)
}

func TestEpochLimitsReset(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	// Small epoch budget: 150 per epoch, per-tx 100 (approval threshold high).
	_, err := srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "del-small", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
		AllowedOps: []string{"pay"}, MaxAmountPerTx: 100, MaxAmountPerEpoch: 150,
		ExpiresAtHeight: 10000, ApprovalThreshold: 10000,
	})
	require.NoError(t, err)

	act := func(id string, amount int64, c sdk.Context) error {
		_, err := srv.ExecuteAction(wrap(c), &types.MsgExecuteAction{
			Signer: agentAddr, ActionId: id, DelegationId: "del-small", Op: "pay", Counterparty: "anyone", Amount: amount,
		})
		return err
	}
	require.NoError(t, act("e1", 100, ctx))
	require.Error(t, act("e2", 100, ctx), "epoch budget exceeded")

	nextEpoch := ctx.WithBlockHeight(250)
	require.NoError(t, act("e3", 100, nextEpoch))

	d, _, err := k.GetDelegation(nextEpoch, "del-small")
	require.NoError(t, err)
	require.Equal(t, uint64(2), d.Epoch)
	require.Equal(t, int64(100), d.SpentInEpoch)
}
