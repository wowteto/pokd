package keeper_test

import (
	"bytes"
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

	"github.com/pokd/pokd/chain/x/settlement/keeper"
	"github.com/pokd/pokd/chain/x/settlement/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	providerAddr  = sdk.AccAddress(bytes.Repeat([]byte{5}, 20)).String()
	strangerAddr  = sdk.AccAddress(bytes.Repeat([]byte{6}, 20)).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
)

func setup(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now(), Height: 10})
	encCfg := moduletestutil.MakeTestEncodingConfig()
	k := keeper.NewKeeper(ss, encCfg.Codec)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: authorityAddr},
		Providers: []*types.ProviderRecord{
			{ProviderId: "mock-bank", Name: "Mock Bank", SignerAddress: providerAddr, Status: types.ProviderActive, AdapterKind: "mock"},
		},
	}))
	return k, ctx
}

func createSettlement(t *testing.T, srv types.MsgServer, ctx sdk.Context) string {
	t.Helper()
	resp, err := srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RewardId: "reward1",
		PayerRef: "payer-1", PayeeRef: "payee-1", Amount: 5000, Currency: "USD", ProviderId: "mock-bank",
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.SettlementId)
	return resp.SettlementId
}

func TestProviderRegistrationAuthorization(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	_, err := srv.RegisterProvider(sdk.WrapSDKContext(ctx), &types.MsgRegisterProvider{
		Signer: strangerAddr, ProviderId: "bank2", Name: "Bank 2", SignerAddress: providerAddr, AdapterKind: "mock",
	})
	require.Error(t, err)

	_, err = srv.RegisterProvider(sdk.WrapSDKContext(ctx), &types.MsgRegisterProvider{
		Signer: authorityAddr, ProviderId: "bank2", Name: "Bank 2", SignerAddress: providerAddr, AdapterKind: "mock",
	})
	require.NoError(t, err)

	_, err = srv.RegisterProvider(sdk.WrapSDKContext(ctx), &types.MsgRegisterProvider{
		Signer: authorityAddr, ProviderId: "bank2", Name: "Bank 2", SignerAddress: providerAddr, AdapterKind: "mock",
	})
	require.Error(t, err, "duplicate")
}

func TestCreateAndConfirm(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id := createSettlement(t, srv, ctx)

	rec, found, err := k.GetSettlement(ctx, id)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.SettlementPending, rec.Status)

	// Stranger cannot confirm.
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: strangerAddr, SettlementId: id, ProviderRef: "tx-1", ConfirmationHash: bytes.Repeat([]byte{1}, 32),
	})
	require.Error(t, err)

	// Provider confirms with evidence.
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id, ProviderRef: "tx-1", ConfirmationHash: bytes.Repeat([]byte{1}, 32),
	})
	require.NoError(t, err)
	rec, _, _ = k.GetSettlement(ctx, id)
	require.Equal(t, types.SettlementSettled, rec.Status)
	require.NotZero(t, rec.ConfirmHeight)

	// Cannot confirm twice.
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id, ProviderRef: "tx-1", ConfirmationHash: bytes.Repeat([]byte{2}, 32),
	})
	require.Error(t, err)
}

func TestFailureAndDispute(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id := createSettlement(t, srv, ctx)

	_, err := srv.SubmitFailure(sdk.WrapSDKContext(ctx), &types.MsgSubmitFailure{
		Signer: providerAddr, SettlementId: id, FailureReasonHash: bytes.Repeat([]byte{3}, 32),
	})
	require.NoError(t, err)
	rec, _, _ := k.GetSettlement(ctx, id)
	require.Equal(t, types.SettlementFailed, rec.Status)

	// Reconcile requires settled.
	_, err = srv.Reconcile(sdk.WrapSDKContext(ctx), &types.MsgReconcile{
		Signer: authorityAddr, SettlementId: id, ReconciliationRef: "rec-1",
	})
	require.Error(t, err)
}

func TestReconcileSettled(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id := createSettlement(t, srv, ctx)
	_, err := srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id, ProviderRef: "tx-9", ConfirmationHash: bytes.Repeat([]byte{9}, 32),
	})
	require.NoError(t, err)

	_, err = srv.Reconcile(sdk.WrapSDKContext(ctx), &types.MsgReconcile{
		Signer: strangerAddr, SettlementId: id, ReconciliationRef: "rec-9",
	})
	require.Error(t, err)

	_, err = srv.Reconcile(sdk.WrapSDKContext(ctx), &types.MsgReconcile{
		Signer: authorityAddr, SettlementId: id, ReconciliationRef: "rec-9",
	})
	require.NoError(t, err)
	rec, _, _ := k.GetSettlement(ctx, id)
	require.True(t, rec.Reconciled)
	require.Equal(t, "rec-9", rec.ReconciliationRef)
}

func TestSuspendedProviderCannotCreate(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	_, err := srv.UpdateProviderStatus(sdk.WrapSDKContext(ctx), &types.MsgUpdateProviderStatus{
		Signer: authorityAddr, ProviderId: "mock-bank", Status: types.ProviderSuspended,
	})
	require.NoError(t, err)

	_, err = srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RightsId: "per:right:x", PayerRef: "p", PayeeRef: "q",
		Amount: 1, Currency: "USD", ProviderId: "mock-bank",
	})
	require.Error(t, err)
}

func TestGenesisRoundTrip(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id := createSettlement(t, srv, ctx)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.Settlements, 1)
	require.Equal(t, id, exported.Settlements[0].SettlementId)

	k2, ctx2 := setup(t)
	require.NoError(t, k2.InitGenesis(ctx2, exported))
}

func TestEmergencyPauseAndCaps(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id := createSettlement(t, srv, ctx)

	// Non-authority cannot update params.
	_, err := srv.UpdateParams(sdk.WrapSDKContext(ctx), &types.MsgUpdateParams{
		Signer: strangerAddr, Params: &types.Params{Authority: authorityAddr, Paused: true},
	})
	require.Error(t, err)

	// Authority rotates cannot sneak through params update.
	_, err = srv.UpdateParams(sdk.WrapSDKContext(ctx), &types.MsgUpdateParams{
		Signer: authorityAddr, Params: &types.Params{Authority: providerAddr, Paused: true},
	})
	require.Error(t, err)

	// Pause the module.
	_, err = srv.UpdateParams(sdk.WrapSDKContext(ctx), &types.MsgUpdateParams{
		Signer: authorityAddr, Params: &types.Params{Authority: authorityAddr, Paused: true},
	})
	require.NoError(t, err)

	// Create while paused is rejected.
	_, err = srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RewardId: "reward2", PayerRef: "p", PayeeRef: "q",
		Amount: 100, Currency: "USD", ProviderId: "mock-bank",
	})
	require.Error(t, err)

	// Confirmation while paused is rejected (in-flight halts).
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id, ProviderRef: "tx1",
		ConfirmationHash: bytes.Repeat([]byte{1}, 32),
	})
	require.Error(t, err)

	// Failure reporting still works while paused (wind-down path).
	_, err = srv.SubmitFailure(sdk.WrapSDKContext(ctx), &types.MsgSubmitFailure{
		Signer: providerAddr, SettlementId: id, FailureReasonHash: bytes.Repeat([]byte{2}, 32),
	})
	require.NoError(t, err)

	// Unpause with a per-settlement cap of 1000: 5000-amount create rejected.
	_, err = srv.UpdateParams(sdk.WrapSDKContext(ctx), &types.MsgUpdateParams{
		Signer: authorityAddr, Params: &types.Params{Authority: authorityAddr, MaxSettlementAmount: 1000},
	})
	require.NoError(t, err)
	_, err = srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RewardId: "reward3", PayerRef: "p", PayeeRef: "q",
		Amount: 5000, Currency: "USD", ProviderId: "mock-bank",
	})
	require.Error(t, err)
	_, err = srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RewardId: "reward3", PayerRef: "p", PayeeRef: "q",
		Amount: 1000, Currency: "USD", ProviderId: "mock-bank",
	})
	require.NoError(t, err)
}

func TestRevokedProviderAndEvidenceUniqueness(t *testing.T) {
	k, ctx := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	id1 := createSettlement(t, srv, ctx)

	hash := bytes.Repeat([]byte{0xAB}, 32)

	// Both obligation refs at once is rejected (R3-04).
	_, err := srv.CreateSettlement(sdk.WrapSDKContext(ctx), &types.MsgCreateSettlement{
		Signer: authorityAddr, RightsId: "per:right:x", RewardId: "rewardX",
		PayerRef: "p", PayeeRef: "q", Amount: 10, Currency: "USD", ProviderId: "mock-bank",
	})
	require.Error(t, err)

	// Suspend provider: confirmations must stop (R3-01).
	_, err = srv.UpdateProviderStatus(sdk.WrapSDKContext(ctx), &types.MsgUpdateProviderStatus{
		Signer: authorityAddr, ProviderId: "mock-bank", Status: types.ProviderSuspended,
	})
	require.NoError(t, err)
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id1, ProviderRef: "tx-1", ConfirmationHash: hash,
	})
	require.Error(t, err, "suspended provider must not confirm")

	// Reactivate and confirm properly.
	_, err = srv.UpdateProviderStatus(sdk.WrapSDKContext(ctx), &types.MsgUpdateProviderStatus{
		Signer: authorityAddr, ProviderId: "mock-bank", Status: types.ProviderActive,
	})
	require.NoError(t, err)
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id1, ProviderRef: "tx-1", ConfirmationHash: hash,
	})
	require.NoError(t, err)

	// Same evidence cannot settle a second settlement (R3-01/R3-02).
	id2 := createSettlement(t, srv, ctx)
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id2, ProviderRef: "tx-2", ConfirmationHash: hash,
	})
	require.Error(t, err, "confirmation hash reuse must be rejected")
	_, err = srv.SubmitConfirmation(sdk.WrapSDKContext(ctx), &types.MsgSubmitConfirmation{
		Signer: providerAddr, SettlementId: id2, ProviderRef: "tx-1",
		ConfirmationHash: bytes.Repeat([]byte{0xCD}, 32),
	})
	require.Error(t, err, "provider_ref reuse must be rejected")

	// Global single-consumption across modules (R3-04).
	require.NoError(t, k.ConsumeSettlement(ctx, id1, "economics:reward:reward1"))
	require.NoError(t, k.ConsumeSettlement(ctx, id1, "economics:reward:reward1"), "idempotent same consumer")
	require.Error(t, k.ConsumeSettlement(ctx, id1, "nodecapital:revenue:rev1"), "second consumer must be rejected")
}
