package app

import (
	"fmt"
	"sort"

	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmttypes "github.com/cometbft/cometbft/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (app *POKDApp) exportValidators(ctx sdk.Context) ([]cmttypes.GenesisValidator, error) {
	records, err := app.AuthorityKeeper.GetAllValidators(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].OperatorId < records[j].OperatorId
	})
	validators := make([]cmttypes.GenesisValidator, 0, len(records))
	for _, rec := range records {
		if len(rec.ConsensusPubkey) != cmted25519.PubKeySize {
			return nil, fmt.Errorf("authority: validator %q has invalid pubkey length %d", rec.OperatorId, len(rec.ConsensusPubkey))
		}
		pkBz := make([]byte, len(rec.ConsensusPubkey))
		copy(pkBz, rec.ConsensusPubkey)
		pubKey := cmted25519.PubKey(pkBz)
		name := rec.Moniker
		if name == "" {
			name = rec.OperatorId
		}
		validators = append(validators, cmttypes.GenesisValidator{
			Address: pubKey.Address(),
			PubKey:  pubKey,
			Power:   rec.Power,
			Name:    name,
		})
	}
	return validators, nil
}
