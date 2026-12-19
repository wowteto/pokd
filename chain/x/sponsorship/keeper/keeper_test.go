package keeper_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"

	"github.com/pokd/pokd/chain/x/sponsorship/keeper"
	"github.com/pokd/pokd/chain/x/sponsorship/types"
)

var (
	authorityAddr = sdk.AccAddress([]byte{9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9}).String()
	sponsorAddr   = sdk.AccAddress([]byte{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}).String()
	granteeAddr   = sdk.AccAddress([]byte{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2}).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
)

type mockFeeGrant struct {
	grants  map[string]feegranttypes.FeeAllowanceI
	revoked []string
}

func (m *mockFeeGrant) GrantAllowance(_ context.Context, granter, grantee sdk.AccAddress, allowance feegranttypes.FeeAllowanceI) error {
	if m.grants == nil {
		m.grants = map[string]feegranttypes.FeeAllowanceI{}
	}
	m.grants[granter.String()+"->"+grantee.String()] = allowance
	return nil
}

func (m *mockFeeGrant) RevokeAllowance(_ context.Context, granter, grantee sdk.AccAddress) error {
	m.revoked = append(m.revoked, granter.String()+"->"+grantee.String())
	delete(m.grants, granter.String()+"->"+grantee.String())
	return nil
}

func (m *mockFeeGrant) ListAllowances(_ context.Context, granter sdk.AccAddress, _ []sdk.AccAddress) ([]keeper.GrantInfo, error) {
	out := []keeper.GrantInfo{}
	for key, allowance := range m.grants {
		parts := strings.Split(key, "->")
		if len(parts) != 2 || parts[0] != granter.String() {
			continue
		}
		info := keeper.GrantInfo{GranteeAddress: parts[1]}
		if ba, ok := allowance.(*feegranttypes.BasicAllowance); ok && ba.SpendLimit != nil {
			if found, coin := ba.SpendLimit.Find("upokd"); found && !coin.Amount.IsNil() && coin.Amount.IsInt64() {
				info.SpendLimitUpokd = coin.Amount.Int64()
			}
			if ba.Expiration != nil {
				info.ExpiresAtUnix = ba.Expiration.Unix()
			}
		}
		out = append(out, info)
	}
	return out, nil
}

type mockBank struct {
	balances map[string]int64
}

func (m *mockBank) GetBalance(_ context.Context, addr sdk.AccAddress, denom string) sdk.Coin {
	return sdk.NewInt64Coin(denom, m.balances[addr.String()])
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context, *mockFeeGrant) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: blockTime, Height: 10})
	encCfg := moduletestutil.MakeTestEncodingConfig()
	mock := &mockFeeGrant{grants: map[string]feegranttypes.FeeAllowanceI{}}
	bank := &mockBank{balances: map[string]int64{sponsorAddr: 1_000_000}}
	k := keeper.NewKeeper(ss, encCfg.Codec, mock, bank)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{Params: &types.Params{Authority: authorityAddr, EpochLength: 100}}))
	return k, ctx, mock
}

func registerSponsor(t *testing.T, srv types.MsgServer, ctx sdk.Context) {
	t.Helper()
	_, err := srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer:         sponsorAddr,
		SponsorId:      "did:pokd:sponsor1",
		AccountAddress: sponsorAddr,
		AppId:          "app1",
		BudgetUpokd:    1000,
		QuotaPerEpoch:  100,
		ExpiresHeight:  10000,
	})
	require.NoError(t, err)
}

func TestRegisterSponsor(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	_, err := srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer: granteeAddr, SponsorId: "did:pokd:sponsor1", AccountAddress: sponsorAddr,
		AppId: "app1", BudgetUpokd: 1000, QuotaPerEpoch: 100, ExpiresHeight: 10000,
	})
	require.Error(t, err, "signer must be sponsor account")

	registerSponsor(t, srv, ctx)
	s, found, err := k.GetSponsor(ctx, "did:pokd:sponsor1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.StatusActive, s.Status)

	_, err = srv.RegisterSponsor(sdk.WrapSDKContext(ctx), &types.MsgRegisterSponsor{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", AccountAddress: sponsorAddr,
		AppId: "app1", BudgetUpokd: 1000, QuotaPerEpoch: 100, ExpiresHeight: 10000,
	})
	require.Error(t, err, "duplicate")
}

func TestGrantAndUsage(t *testing.T) {
	k, ctx, mock := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerSponsor(t, srv, ctx)

	_, err := srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr,
		AppId: "app1", SpendLimitUpokd: 500, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.NoError(t, err)
	require.Len(t, mock.grants, 1)

	// Over-budget grant rejected.
	_, err = srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr,
		AppId: "app1", SpendLimitUpokd: 2000, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.Error(t, err)

	// Usage within quota.
	_, err = srv.RecordUsage(sdk.WrapSDKContext(ctx), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr, AmountUpokd: 80,
		TxHash: strings.Repeat("a", 64),
	})
	require.NoError(t, err)

	// Same tx hash cannot be recorded twice (idempotency, audit F-11).
	_, err = srv.RecordUsage(sdk.WrapSDKContext(ctx), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr, AmountUpokd: 80,
		TxHash: strings.Repeat("a", 64),
	})
	require.Error(t, err)

	// Quota exceeded (100 per epoch).
	_, err = srv.RecordUsage(sdk.WrapSDKContext(ctx), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr, AmountUpokd: 50,
		TxHash: strings.Repeat("b", 64),
	})
	require.Error(t, err)

	// New epoch resets quota.
	later := ctx.WithBlockHeight(250)
	_, err = srv.RecordUsage(sdk.WrapSDKContext(later), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr, AmountUpokd: 50,
		TxHash: strings.Repeat("c", 64),
	})
	require.NoError(t, err)

	usage, _, err := k.GetUsage(ctx, "did:pokd:sponsor1", 2)
	require.NoError(t, err)
	require.Equal(t, int64(50), usage.SpentUpokd)
	require.Equal(t, uint64(1), usage.TxCount)
}

func TestRevokeSponsor(t *testing.T) {
	k, ctx, mock := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerSponsor(t, srv, ctx)
	_, err := srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr,
		AppId: "app1", SpendLimitUpokd: 100, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.NoError(t, err)

	_, err = srv.RevokeSponsor(sdk.WrapSDKContext(ctx), &types.MsgRevokeSponsor{Signer: granteeAddr, SponsorId: "did:pokd:sponsor1"})
	require.Error(t, err, "stranger cannot revoke")

	_, err = srv.RevokeSponsor(sdk.WrapSDKContext(ctx), &types.MsgRevokeSponsor{Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1"})
	require.NoError(t, err)
	require.Len(t, mock.revoked, 1)
	require.Empty(t, mock.grants)

	s, _, _ := k.GetSponsor(ctx, "did:pokd:sponsor1")
	require.Equal(t, types.StatusRevoked, s.Status)

	// Revoked sponsor cannot grant or record usage.
	_, err = srv.GrantSponsorship(sdk.WrapSDKContext(ctx), &types.MsgGrantSponsorship{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr,
		AppId: "app1", SpendLimitUpokd: 10, ExpiresAtUnix: blockTime.Add(time.Hour).Unix(),
	})
	require.Error(t, err)
}

func TestGenesisRoundTrip(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerSponsor(t, srv, ctx)
	_, err := srv.RecordUsage(sdk.WrapSDKContext(ctx), &types.MsgRecordUsage{
		Signer: sponsorAddr, SponsorId: "did:pokd:sponsor1", GranteeAddress: granteeAddr, AmountUpokd: 10,
		TxHash: strings.Repeat("d", 64),
	})
	require.NoError(t, err)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.Sponsors, 1)
	require.Len(t, exported.Usages, 1)

	k2, ctx2, _ := setup(t)
	require.NoError(t, k2.InitGenesis(ctx2, exported))
	exported2, err := k2.ExportGenesis(ctx2)
	require.NoError(t, err)
	require.Equal(t, exported.Sponsors[0].SpentTotalUpokd, exported2.Sponsors[0].SpentTotalUpokd)
	fmt.Println("ok")
}
