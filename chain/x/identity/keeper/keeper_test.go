package keeper_test

import (
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttime "github.com/cometbft/cometbft/types/time"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	"github.com/pokd/pokd/chain/x/identity/keeper"
	"github.com/pokd/pokd/chain/x/identity/types"
)

func addr(b byte) string {
	return sdk.AccAddress([]byte{b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b}).String()
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now()})
	encCfg := moduletestutil.MakeTestEncodingConfig()
	return keeper.NewKeeper(ss, encCfg.Codec), ctx
}

func genesis() *types.GenesisState {
	return &types.GenesisState{
		Params: &types.Params{Authority: addr(9)},
		Issuers: []*types.IssuerRecord{
			{
				Did:                 "did:pokd:issuer1",
				Name:                "Issuer One",
				Jurisdiction:        "CH",
				Profiles:            []string{types.ProfileCore, types.ProfileContract},
				ControllerAddresses: []string{addr(1)},
				Status:              types.IssuerActive,
			},
			{
				Did:                 "did:pokd:issuer2",
				Name:                "Issuer Two",
				Jurisdiction:        "DE",
				Profiles:            []string{types.ProfileCore},
				ControllerAddresses: []string{addr(2)},
				Status:              types.IssuerSuspended,
			},
		},
		Parties: []*types.PartyRecord{
			{Did: "did:pokd:holder1", ControllerAddresses: []string{addr(3)}},
		},
	}
}

func TestInitExportRoundTrip(t *testing.T) {
	k, ctx := setup(t)
	require.NoError(t, k.InitGenesis(ctx, genesis()))

	out, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, out.Issuers, 2)
	require.Len(t, out.Parties, 1)
	require.Equal(t, addr(9), out.Params.Authority)
}

func TestIsActiveIssuer(t *testing.T) {
	k, ctx := setup(t)
	require.NoError(t, k.InitGenesis(ctx, genesis()))

	ok, err := k.IsActiveIssuer(ctx, "did:pokd:issuer1", types.ProfileCore)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = k.IsActiveIssuer(ctx, "did:pokd:issuer1", types.ProfileRegulated)
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = k.IsActiveIssuer(ctx, "did:pokd:issuer2", types.ProfileCore)
	require.NoError(t, err)
	require.False(t, ok, "suspended issuer")

	ok, err = k.IsActiveIssuer(ctx, "did:pokd:missing", types.ProfileCore)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestIsController(t *testing.T) {
	k, ctx := setup(t)
	require.NoError(t, k.InitGenesis(ctx, genesis()))

	ok, err := k.IsController(ctx, "did:pokd:issuer1", addr(1))
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = k.IsController(ctx, "did:pokd:issuer1", addr(2))
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = k.IsController(ctx, "did:pokd:holder1", addr(3))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestRuntimeRegistration(t *testing.T) {
	k, ctx := setup(t)
	require.NoError(t, k.InitGenesis(ctx, genesis()))
	srv := keeper.NewMsgServerImpl(k)

	// Non-authority cannot register.
	_, err := srv.RegisterIssuer(sdk.WrapSDKContext(ctx), &types.MsgRegisterIssuer{
		Signer: addr(1), Did: "did:pokd:newissuer", Profiles: []string{types.ProfileCore},
		ControllerAddresses: []string{addr(5)},
	})
	require.Error(t, err)

	// Authority registers a new issuer at runtime.
	_, err = srv.RegisterIssuer(sdk.WrapSDKContext(ctx), &types.MsgRegisterIssuer{
		Signer: addr(9), Did: "did:pokd:newissuer", Name: "New Issuer", Jurisdiction: "CH",
		Profiles: []string{types.ProfileCore}, ControllerAddresses: []string{addr(5)},
	})
	require.NoError(t, err)

	ok, err := k.IsActiveIssuer(ctx, "did:pokd:newissuer", types.ProfileCore)
	require.NoError(t, err)
	require.True(t, ok)

	// Duplicate registration rejected.
	_, err = srv.RegisterIssuer(sdk.WrapSDKContext(ctx), &types.MsgRegisterIssuer{
		Signer: addr(9), Did: "did:pokd:newissuer", Profiles: []string{types.ProfileCore},
		ControllerAddresses: []string{addr(5)},
	})
	require.Error(t, err)

	// Suspend then reactivate.
	_, err = srv.UpdateIssuerStatus(sdk.WrapSDKContext(ctx), &types.MsgUpdateIssuerStatus{
		Signer: addr(9), Did: "did:pokd:newissuer", Status: types.IssuerSuspended,
	})
	require.NoError(t, err)
	ok, _ = k.IsActiveIssuer(ctx, "did:pokd:newissuer", types.ProfileCore)
	require.False(t, ok)

	// Register a party (holder).
	_, err = srv.RegisterParty(sdk.WrapSDKContext(ctx), &types.MsgRegisterParty{
		Signer: addr(9), Did: "did:pokd:newholder", ControllerAddresses: []string{addr(6)},
	})
	require.NoError(t, err)
	ok, err = k.IsController(ctx, "did:pokd:newholder", addr(6))
	require.NoError(t, err)
	require.True(t, ok)

	has, err := k.HasDid(ctx, "did:pokd:newholder")
	require.NoError(t, err)
	require.True(t, has)
}

func TestGenesisRejectsInvalid(t *testing.T) {
	cases := map[string]func(*types.GenesisState){
		"bad authority": func(gs *types.GenesisState) { gs.Params.Authority = "nope" },
		"bad did":       func(gs *types.GenesisState) { gs.Issuers[0].Did = "issuer" },
		"duplicate did": func(gs *types.GenesisState) { gs.Issuers[1].Did = gs.Issuers[0].Did },
		"no controller": func(gs *types.GenesisState) { gs.Issuers[0].ControllerAddresses = nil },
		"bad controller": func(gs *types.GenesisState) {
			gs.Issuers[0].ControllerAddresses = []string{"bad"}
		},
		"bad profile": func(gs *types.GenesisState) { gs.Issuers[0].Profiles = []string{"admin"} },
		"bad status":  func(gs *types.GenesisState) { gs.Issuers[0].Status = "maybe" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			k, ctx := setup(t)
			gs := genesis()
			mutate(gs)
			require.Error(t, k.InitGenesis(ctx, gs))
		})
	}
}
