package keeper_test

import (
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"
	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/chain/x/sponsorship/keeper"
	"github.com/pokd/pokd/chain/x/sponsorship/types"
)

func TestMultiSponsorReservationAndFeegrantDeltaSync(t *testing.T) {
	k, ctx, mock := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	// Sponsor account has 1_000_000 upokd balance in setup. Reserve 600_000.
	_, err := srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer: sponsorAddr, SponsorId: "sp-a", AccountAddress: sponsorAddr,
		AppId: "app1", BudgetUpokd: 600_000, QuotaPerEpoch: 600_000, ExpiresHeight: 10000,
	})
	require.NoError(t, err)

	// Attempting a second sponsor using 500_000 from the same 1_000_000 balance must fail.
	_, err = srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer: sponsorAddr, SponsorId: "sp-b", AccountAddress: sponsorAddr,
		AppId: "app2", BudgetUpokd: 500_000, QuotaPerEpoch: 500_000, ExpiresHeight: 10000,
	})
	require.Error(t, err)

	// Registering 400_000 fits exactly (600_000 + 400_000 = 1_000_000).
	_, err = srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer: sponsorAddr, SponsorId: "sp-b", AccountAddress: sponsorAddr,
		AppId: "app2", BudgetUpokd: 400_000, QuotaPerEpoch: 400_000, ExpiresHeight: 10000,
	})
	require.NoError(t, err)

	// Grant 300_000 out of sp-b (400_000 budget).
	_, err = srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "sp-b", GranteeAddress: granteeAddr,
		AppId: "app2", SpendLimitUpokd: 300_000, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.NoError(t, err)

	// Simulate R3-09: grantee consumes all 300_000 in x/feegrant (remaining becomes 0).
	grantKey := sponsorAddr + "->" + granteeAddr
	exp := blockTime.Add(time.Hour)
	mock.grants[grantKey] = &feegranttypes.BasicAllowance{
		SpendLimit: sdk.NewCoins(sdk.NewInt64Coin(types.BaseDenom, 0)),
		Expiration: &exp,
	}

	// Re-granting 200_000 would exceed remaining 100_000 (400_000 - 300_000 spent) and MUST fail!
	_, err = srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "sp-b", GranteeAddress: granteeAddr,
		AppId: "app2", SpendLimitUpokd: 200_000, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.Error(t, err)

	// Re-granting 100_000 fits remaining 100_000 cleanly!
	_, err = srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "sp-b", GranteeAddress: granteeAddr,
		AppId: "app2", SpendLimitUpokd: 100_000, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.NoError(t, err)

	// RecordUsage past ExpiresHeight must fail.
	expiredCtx := ctx.WithBlockHeight(10001)
	_, err = srv.RecordUsage(sdk.WrapSDKContext(expiredCtx), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "sp-b", GranteeAddress: granteeAddr,
		AmountUpokd: 10, TxHash: "abababababababababababababababababababababababababababababababab",
	})
	require.Error(t, err)

	// Revoking sp-a frees 600_000 reserved balance on sponsorAddr.
	_, err = srv.RevokeSponsor(sdk.WrapSDKContext(ctx), &types.MsgRevokeSponsor{Signer: sponsorAddr, SponsorId: "sp-a"})
	require.NoError(t, err)
	resv, err := k.GetAccountReserved(ctx, sponsorAddr)
	require.NoError(t, err)
	require.Equal(t, int64(400_000), resv)

	// Authority rotation & params query.
	newAuth := sdk.AccAddress([]byte("new-spons-authority_")).String()
	_, err = srv.RotateAuthority(sdk.WrapSDKContext(ctx), &types.MsgRotateAuthority{
		Signer: authorityAddr, NewAuthority: newAuth, ConfirmNewAuthority: newAuth,
	})
	require.NoError(t, err)
	qResp, err := keeper.NewQueryServer(k).Params(sdk.WrapSDKContext(ctx), &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, newAuth, qResp.Params.Authority)
}
