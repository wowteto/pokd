package app

import (
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// BaseDenom is the internal, non-transferable accounting unit of POKD.
const BaseDenom = "upokd"

// NonTransferableSendRestriction blocks user-to-user transfers of the internal
// accounting unit. Movements involving a module account (fee collection, future
// sponsorship and settlement escrow) remain allowed.
//
// This is an accounting constraint, not a monetary policy: upokd is not a
// speculative asset and has no market.
func NonTransferableSendRestriction(moduleAddrs map[string]bool) banktypes.SendRestrictionFn {
	return func(_ context.Context, fromAddr, toAddr sdk.AccAddress, _ sdk.Coins) (sdk.AccAddress, error) {
		// Mint/burn paths may use empty addresses.
		if len(fromAddr) == 0 || len(toAddr) == 0 {
			return toAddr, nil
		}
		if moduleAddrs[fromAddr.String()] || moduleAddrs[toAddr.String()] {
			return toAddr, nil
		}
		return nil, fmt.Errorf("%s is a non-transferable accounting unit: user-to-user transfers are disabled", BaseDenom)
	}
}
