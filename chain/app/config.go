package app

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// Bech32 prefixes for POKD. They must be configured before sdk.GetConfig().Seal()
// is called by the root command.
func init() {
	cfg := sdk.GetConfig()
	cfg.SetBech32PrefixForAccount("pokd", "pokdpub")
	cfg.SetBech32PrefixForValidator("pokdvaloper", "pokdvaloperpub")
	cfg.SetBech32PrefixForConsensusNode("pokdvalcons", "pokdvalconspub")
}
