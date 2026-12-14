package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
)

func addr(b byte) sdk.AccAddress {
	return sdk.AccAddress([]byte{b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b})
}

func TestNonTransferableSendRestriction(t *testing.T) {
	moduleAddrs := ModuleAccountAddrs()
	feeCollector := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	userA, userB := addr(1), addr(2)
	coins := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 100))
	restrict := NonTransferableSendRestriction(moduleAddrs)
	ctx := t.Context()

	t.Run("user to user is blocked", func(t *testing.T) {
		_, err := restrict(ctx, userA, userB, coins)
		require.Error(t, err)
	})

	t.Run("user to module is allowed (fees, escrow)", func(t *testing.T) {
		to, err := restrict(ctx, userA, feeCollector, coins)
		require.NoError(t, err)
		require.Equal(t, feeCollector, to)
	})

	t.Run("module to user is allowed (settlement)", func(t *testing.T) {
		to, err := restrict(ctx, feeCollector, userB, coins)
		require.NoError(t, err)
		require.Equal(t, userB, to)
	})

	t.Run("module to module is allowed", func(t *testing.T) {
		other := authtypes.NewModuleAddress("authority")
		to, err := restrict(ctx, feeCollector, other, coins)
		require.NoError(t, err)
		require.Equal(t, other, to)
	})

	t.Run("mint path with empty sender is allowed", func(t *testing.T) {
		to, err := restrict(ctx, nil, feeCollector, coins)
		require.NoError(t, err)
		require.Equal(t, feeCollector, to)
	})

	t.Run("burn path with empty recipient is allowed", func(t *testing.T) {
		to, err := restrict(ctx, feeCollector, nil, coins)
		require.NoError(t, err)
		require.Empty(t, to)
	})

	t.Run("fee collector is a module account", func(t *testing.T) {
		require.True(t, moduleAddrs[feeCollector.String()])
	})
}
