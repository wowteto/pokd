package keeper_test

import (
	"bytes"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/agent/keeper"
	"github.com/pokd/pokd/chain/x/agent/types"
)

func TestDynamicControllerRotationAndAncestorExpiry(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: blockTime, Height: 10}).WithBlockTime(blockTime)
	encCfg := moduletestutil.MakeTestEncodingConfig()

	rotatedAgentAddr := sdk.AccAddress(bytes.Repeat([]byte{5}, 20)).String()
	idMock := &mockIdentity{controllers: map[string]map[string]bool{
		"did:pokd:principal1": {principalAddr: true},
		"did:pokd:agent1":     {agentAddr: true},
	}}
	k := keeper.NewKeeper(ss, encCfg.Codec, idMock)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: authorityAddr, EpochLength: 100},
	}))

	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)
	createDelegation(t, srv, ctx)

	// Rotate agent1 controller dynamically in identity: old agentAddr must immediately fail!
	idMock.controllers["did:pokd:agent1"] = map[string]bool{rotatedAgentAddr: true}
	_, err := srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: agentAddr, ActionId: "stale-ctrl", DelegationId: "del1",
		Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 10,
	})
	require.Error(t, err)

	// New controller succeeds.
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: rotatedAgentAddr, ActionId: "rotated-ctrl", DelegationId: "del1",
		Op: "pay", Counterparty: "did:pokd:merchant1", Amount: 10,
	})
	require.NoError(t, err)

	// Import genesis where child delegation has later expiry than expired parent: ancestor check blocks execution!
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: authorityAddr, EpochLength: 100},
		Agents: []*types.AgentRecord{{
			AgentDid: "did:pokd:agent1", PrincipalDid: "did:pokd:principal1",
			ControllerAddress: agentAddr, Status: types.AgentActive, CreatedHeight: 1,
		}},
		Delegations: []*types.DelegationRecord{
			{
				DelegationId: "exp-parent", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
				AllowedOps: []string{"pay"}, ExpiresAtHeight: 5, AllowRedelegate: true, Status: types.DelegationActive,
			},
			{
				DelegationId: "child-over", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
				AllowedOps: []string{"pay"}, ExpiresAtHeight: 500, ParentDelegationId: "exp-parent", Status: types.DelegationActive,
			},
		},
	}))
	_, err = srv.ExecuteAction(wrap(ctx), &types.MsgExecuteAction{
		Signer: rotatedAgentAddr, ActionId: "expired-ancestor", DelegationId: "child-over",
		Op: "pay", Counterparty: "any", Amount: 1,
	})
	require.Error(t, err)
}

func TestAgentIndexedCascadeAndParamsGovernance(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerAgent(t, srv, ctx)

	_, err := srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "parent-root", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
		AllowedOps: []string{"pay"}, MaxAmountPerTx: 100, MaxAmountPerEpoch: 1000, MaxOpsPerEpoch: 10,
		ExpiresAtHeight: 100, AllowRedelegate: true, ApprovalThreshold: 1000,
	})
	require.NoError(t, err)

	_, err = srv.RegisterAgent(wrap(ctx), &types.MsgRegisterAgent{
		Signer: principalAddr, AgentDid: "did:pokd:subagent1", PrincipalDid: "did:pokd:principal1",
	})
	require.NoError(t, err)

	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "child-1", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:subagent1",
		AllowedOps: []string{"pay"}, MaxAmountPerTx: 50, MaxAmountPerEpoch: 500, MaxOpsPerEpoch: 5,
		ExpiresAtHeight: 100, AllowRedelegate: true, ParentDelegationId: "parent-root", ApprovalThreshold: 1000,
	})
	require.NoError(t, err)

	_, err = srv.CreateDelegation(wrap(ctx), &types.MsgCreateDelegation{
		Signer: principalAddr, DelegationId: "grandchild-1", PrincipalDid: "did:pokd:principal1", AgentDid: "did:pokd:agent1",
		AllowedOps: []string{"pay"}, MaxAmountPerTx: 25, MaxAmountPerEpoch: 250, MaxOpsPerEpoch: 3,
		ExpiresAtHeight: 100, ParentDelegationId: "child-1", ApprovalThreshold: 1000,
	})
	require.NoError(t, err)

	// Indexed cascade revocation revokes parent-root -> child-1 -> grandchild-1.
	_, err = srv.RevokeDelegation(wrap(ctx), &types.MsgRevokeDelegation{
		Signer: principalAddr, DelegationId: "parent-root",
	})
	require.NoError(t, err)

	for _, id := range []string{"parent-root", "child-1", "grandchild-1"} {
		d, found, err := k.GetDelegation(ctx, id)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, types.DelegationRevoked, d.Status)
	}

	// UpdateParams forbids silent authority override; RotateAuthority succeeds.
	newAuth := sdk.AccAddress(bytes.Repeat([]byte{7}, 20)).String()
	_, err = srv.UpdateParams(wrap(ctx), &types.MsgUpdateParams{
		Signer: authorityAddr, Params: &types.Params{Authority: newAuth, EpochLength: 200},
	})
	require.Error(t, err)

	_, err = srv.RotateAuthority(wrap(ctx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)

	qResp, err := keeper.NewQueryServer(k).Params(wrap(ctx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)

	// Pagination cap check on AuditByAgent.
	page, err := keeper.NewQueryServer(k).AuditByAgent(wrap(ctx), &types.QueryAuditByAgentRequest{
		AgentDid: "did:pokd:agent1", Limit: 10,
	})
	require.NoError(t, err)
	require.Empty(t, page.Audit)
}
