package keeper_test

import (
	"testing"

	"cosmossdk.io/log/v2"
	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/authority/keeper"
	"github.com/pokd/pokd/chain/x/authority/types"
)

func TestAuthorityQueryAndParamsRotation(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("t")).Ctx.WithLogger(log.NewNopLogger())
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	k := keeper.NewKeeper(ss, cdc)

	auth1 := sdk.AccAddress([]byte("authority-old-addr__")).String()
	auth2 := sdk.AccAddress([]byte("authority-new-addr__")).String()
	var vals []*types.ValidatorRecord
	for i := 0; i < 4; i++ {
		vals = append(vals, &types.ValidatorRecord{
			OperatorId:      string(rune('a'+i)) + ".op",
			ConsensusPubkey: cmted25519.GenPrivKey().PubKey().Bytes(),
			Power:           10,
			Moniker:         "m",
		})
	}
	_, err := k.InitGenesis(ctx, &types.GenesisState{
		Validators: vals,
		Params:     &types.Params{MaxPowerBps: 3000, Authority: auth1},
	})
	require.NoError(t, err)

	srv := keeper.NewMsgServerImpl(k)
	q := keeper.NewQueryServer(k)

	// Cannot tighten MaxPowerBps below live share (2500 bps) or sneakily rotate authority.
	_, err = srv.UpdateParams(ctx, &types.MsgUpdateParams{
		Authority: auth1,
		Params:    &types.Params{MaxPowerBps: 2000, Authority: auth1},
	})
	require.Error(t, err)
	_, err = srv.UpdateParams(ctx, &types.MsgUpdateParams{
		Authority: auth1,
		Params:    &types.Params{MaxPowerBps: 2500, Authority: auth2},
	})
	require.Error(t, err)

	// Explicitly rotate authority via RotateAuthority with matching confirmation.
	_, err = srv.RotateAuthority(ctx, &types.MsgRotateAuthority{
		Authority: auth1, NewAuthority: auth2, ConfirmNewAuthority: auth1,
	})
	require.Error(t, err)
	_, err = srv.RotateAuthority(ctx, &types.MsgRotateAuthority{
		Authority: auth1, NewAuthority: auth2, ConfirmNewAuthority: auth2,
	})
	require.NoError(t, err)
	_, err = srv.UpdateParams(ctx, &types.MsgUpdateParams{
		Authority: auth2,
		Params:    &types.Params{MaxPowerBps: 2500, Authority: auth2},
	})
	require.NoError(t, err)

	pResp, err := q.Params(ctx, &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, auth2, pResp.Params.Authority)
	require.Equal(t, uint32(2500), pResp.Params.MaxPowerBps)

	listResp, err := q.Validators(ctx, &types.QueryValidatorsRequest{Limit: 2, StartAfter: "a.op"})
	require.NoError(t, err)
	require.Len(t, listResp.Validators, 2)
	require.Equal(t, "b.op", listResp.Validators[0].OperatorId)
}
