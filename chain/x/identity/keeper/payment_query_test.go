package keeper_test

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/identity/keeper"
	"github.com/pokd/pokd/chain/x/identity/types"
)

func TestIdentityPaymentBindingQueriesAndRotation(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("t")).Ctx
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	k := keeper.NewKeeper(ss, cdc)

	auth1 := sdk.AccAddress([]byte("id-authority-1______")).String()
	auth2 := sdk.AccAddress([]byte("id-authority-2______")).String()
	ctrlA := sdk.AccAddress([]byte("controller-party-a__")).String()
	ctrlB := sdk.AccAddress([]byte("controller-party-b__")).String()

	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{
		Params: &types.Params{Authority: auth1},
		Parties: []*types.PartyRecord{
			{Did: "did:pokd:alice", ControllerAddresses: []string{ctrlA}},
			{Did: "did:pokd:bob", ControllerAddresses: []string{ctrlB}},
		},
	}))

	srv := keeper.NewMsgServerImpl(k)
	q := keeper.NewQueryServer(k)

	// Non-controller cannot bind EVM address for Alice.
	_, err := srv.BindPaymentAddress(ctx, &types.MsgBindPaymentAddress{
		Signer: ctrlB, Did: "did:pokd:alice", Rail: "evm", Address: "0x1111111111111111111111111111111111111111",
	})
	require.Error(t, err)

	// Controller binds checksummed EVM address for Alice.
	_, err = srv.BindPaymentAddress(ctx, &types.MsgBindPaymentAddress{
		Signer: ctrlA, Did: "did:pokd:alice", Rail: "evm", Address: "0xAbCdEf1111111111111111111111111111111111",
	})
	require.NoError(t, err)

	// Bob cannot hijack the same EVM address.
	_, err = srv.BindPaymentAddress(ctx, &types.MsgBindPaymentAddress{
		Signer: ctrlB, Did: "did:pokd:bob", Rail: "evm", Address: "0xabcdef1111111111111111111111111111111111",
	})
	require.Error(t, err)

	// MatchesPartyRef works case-insensitively for EVM address AND directly for DID.
	match, err := k.MatchesPartyRef(ctx, "did:pokd:alice", "0xABCDEF1111111111111111111111111111111111")
	require.NoError(t, err)
	require.True(t, match)
	matchWrong, err := k.MatchesPartyRef(ctx, "did:pokd:bob", "0xabcdef1111111111111111111111111111111111")
	require.NoError(t, err)
	require.False(t, matchWrong)

	// Query endpoints work cleanly.
	byPay, err := q.PartyByPaymentAddress(ctx, &types.QueryPartyByPaymentAddressRequest{
		Rail: "evm", Address: "0xabcdef1111111111111111111111111111111111",
	})
	require.NoError(t, err)
	require.Equal(t, "did:pokd:alice", byPay.Did)

	// Authority rotation requires explicit RotateAuthority; UpdateParams rejects sneaky override.
	_, err = srv.UpdateParams(ctx, &types.MsgUpdateParams{
		Signer: auth1, Params: &types.Params{Authority: auth2},
	})
	require.Error(t, err)
	_, err = srv.RotateAuthority(ctx, &types.MsgRotateAuthority{
		Signer: auth1, NewAuthority: auth2, ConfirmNewAuthority: auth2,
	})
	require.NoError(t, err)
	pResp, err := q.Params(ctx, &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, auth2, pResp.Params.Authority)

	gs, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.NoError(t, gs.Validate())
}
