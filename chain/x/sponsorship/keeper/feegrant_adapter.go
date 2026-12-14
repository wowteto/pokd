package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"
	feegrantkeeper "github.com/cosmos/cosmos-sdk/x/feegrant/keeper"
)

// FeeGrantAdapter adapts the SDK feegrant keeper to FeeGrantKeeper.
type FeeGrantAdapter struct {
	keeper feegrantkeeper.Keeper
}

var _ FeeGrantKeeper = FeeGrantAdapter{}

// NewFeeGrantAdapter wraps a feegrant keeper.
func NewFeeGrantAdapter(k feegrantkeeper.Keeper) FeeGrantAdapter {
	return FeeGrantAdapter{keeper: k}
}

// GrantAllowance creates a feegrant allowance.
func (a FeeGrantAdapter) GrantAllowance(ctx context.Context, granter, grantee sdk.AccAddress, allowance feegranttypes.FeeAllowanceI) error {
	return a.keeper.GrantAllowance(ctx, granter, grantee, allowance)
}

// RevokeAllowance revokes via the feegrant Msg server (keeper revoke is private).
func (a FeeGrantAdapter) RevokeAllowance(ctx context.Context, granter, grantee sdk.AccAddress) error {
	srv := feegrantkeeper.NewMsgServerImpl(a.keeper)
	_, err := srv.RevokeAllowance(ctx, &feegranttypes.MsgRevokeAllowance{
		Granter: granter.String(),
		Grantee: grantee.String(),
	})
	return err
}
