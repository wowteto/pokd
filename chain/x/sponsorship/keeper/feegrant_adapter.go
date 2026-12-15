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

// ListAllowances returns live allowances of granter for the given grantees
// (audit R3-09). The SDK keeper exposes per-grantee GetAllowance only.
func (a FeeGrantAdapter) ListAllowances(ctx context.Context, granter sdk.AccAddress, grantees []sdk.AccAddress) ([]GrantInfo, error) {
	out := make([]GrantInfo, 0, len(grantees))
	for _, grantee := range grantees {
		allowance, err := a.keeper.GetAllowance(ctx, granter, grantee)
		if err != nil || allowance == nil {
			continue // not found: no outstanding allowance for this grantee
		}
		info := GrantInfo{GranteeAddress: grantee.String()}
		if ba, ok := allowance.(*feegranttypes.BasicAllowance); ok && ba.SpendLimit != nil {
			if found, coin := ba.SpendLimit.Find("upokd"); found {
				if coin.Amount.IsInt64() {
					info.SpendLimitUpokd = coin.Amount.Int64()
				} else if coin.Amount.Sign() > 0 {
					info.SpendLimitUpokd = 1 << 62 // saturate: effectively unbounded for cap math
				}
			}
			if ba.Expiration != nil {
				info.ExpiresAtUnix = ba.Expiration.Unix()
			}
		}
		out = append(out, info)
	}
	return out, nil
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
