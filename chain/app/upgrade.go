package app

import (
	"context"
	"fmt"

	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/spf13/cast"
)

// UpgradeName is the default coordinated upgrade handler name registered for
// mainnet binary/Cosmovisor transitions.
const UpgradeName = "v1.0.0"

// GovernanceAuthorityAddress returns the deterministic module account address
// for x/governance, used for governance-coordinated upgrades and module
// parameter ownership.
func GovernanceAuthorityAddress() string {
	return authtypes.NewModuleAddress("governance").String()
}

func parseSkipUpgradeHeights(appOpts servertypes.AppOptions) map[int64]bool {
	skipHeights := make(map[int64]bool)
	if appOpts == nil {
		return skipHeights
	}
	for _, h := range cast.ToIntSlice(appOpts.Get(server.FlagUnsafeSkipUpgrades)) {
		skipHeights[int64(h)] = true
	}
	return skipHeights
}

func resolveHomeDir(appOpts servertypes.AppOptions) string {
	if appOpts != nil {
		if home := cast.ToString(appOpts.Get(flags.FlagHome)); home != "" {
			return home
		}
	}
	return DefaultNodeHome
}

func (app *POKDApp) setupUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeName,
		func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			return app.ModuleManager.RunMigrations(ctx, app.configurator, fromVM)
		},
	)
}

func (app *POKDApp) setupUpgradeStoreLoaders() {
	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(fmt.Errorf("failed to read upgrade info from disk: %w", err))
	}
	if app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		return
	}
	if upgradeInfo.Name == UpgradeName {
		storeUpgrades := storetypes.StoreUpgrades{}
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &storeUpgrades))
	}
}
