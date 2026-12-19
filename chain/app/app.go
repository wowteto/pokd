package app

import (
	"encoding/json"
	"fmt"

	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"
	"cosmossdk.io/client/v2/autocli"
	"cosmossdk.io/client/v2/helpers"
	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/log/v2"
	abci "github.com/cometbft/cometbft/abci/types"
	db "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/grpc/cmtservice"
	nodeservice "github.com/cosmos/cosmos-sdk/client/grpc/node"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	runtimeservices "github.com/cosmos/cosmos-sdk/runtime/services"
	"github.com/cosmos/cosmos-sdk/server"
	"github.com/cosmos/cosmos-sdk/server/api"
	"github.com/cosmos/cosmos-sdk/server/config"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	"github.com/cosmos/cosmos-sdk/std"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/version"
	"github.com/cosmos/cosmos-sdk/x/auth"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authcodec "github.com/cosmos/cosmos-sdk/x/auth/codec"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authsims "github.com/cosmos/cosmos-sdk/x/auth/simulation"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/bank"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	consensus "github.com/cosmos/cosmos-sdk/x/consensus"
	consensusparamkeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensusparamtypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"
	feegrantkeeper "github.com/cosmos/cosmos-sdk/x/feegrant/keeper"
	feegrantmodule "github.com/cosmos/cosmos-sdk/x/feegrant/module"
	"github.com/cosmos/cosmos-sdk/x/tx/signing"
	"github.com/cosmos/cosmos-sdk/x/upgrade"
	upgradekeeper "github.com/cosmos/cosmos-sdk/x/upgrade/keeper"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/pokd/pokd/chain/x/agent"
	agentkeeper "github.com/pokd/pokd/chain/x/agent/keeper"
	agenttypes "github.com/pokd/pokd/chain/x/agent/types"
	"github.com/pokd/pokd/chain/x/authority"
	authoritykeeper "github.com/pokd/pokd/chain/x/authority/keeper"
	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"
	"github.com/pokd/pokd/chain/x/economics"
	economicskeeper "github.com/pokd/pokd/chain/x/economics/keeper"
	economicstypes "github.com/pokd/pokd/chain/x/economics/types"
	"github.com/pokd/pokd/chain/x/governance"
	governancekeeper "github.com/pokd/pokd/chain/x/governance/keeper"
	governancetypes "github.com/pokd/pokd/chain/x/governance/types"
	"github.com/pokd/pokd/chain/x/identity"
	identitykeeper "github.com/pokd/pokd/chain/x/identity/keeper"
	identitytypes "github.com/pokd/pokd/chain/x/identity/types"
	"github.com/pokd/pokd/chain/x/nodecapital"
	nodecapitalkeeper "github.com/pokd/pokd/chain/x/nodecapital/keeper"
	nodecapitaltypes "github.com/pokd/pokd/chain/x/nodecapital/types"
	"github.com/pokd/pokd/chain/x/rights"
	rightskeeper "github.com/pokd/pokd/chain/x/rights/keeper"
	rightstypes "github.com/pokd/pokd/chain/x/rights/types"
	"github.com/pokd/pokd/chain/x/settlement"
	settlementkeeper "github.com/pokd/pokd/chain/x/settlement/keeper"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"
	"github.com/pokd/pokd/chain/x/sponsorship"
	sponsorshipkeeper "github.com/pokd/pokd/chain/x/sponsorship/keeper"
	sponsorshiptypes "github.com/pokd/pokd/chain/x/sponsorship/types"
	"github.com/pokd/pokd/chain/x/verification"
	verificationkeeper "github.com/pokd/pokd/chain/x/verification/keeper"
	verificationtypes "github.com/pokd/pokd/chain/x/verification/types"
)

const appName = "POKD"

var (
	DefaultNodeHome string

	_ runtime.AppI            = (*POKDApp)(nil)
	_ servertypes.Application = (*POKDApp)(nil)

	// maccPerms lists module account permissions. No staking or distribution
	// module accounts exist; fee collector and governance hold non-transferable
	// module addresses blocked by NonTransferableSendRestriction.
	maccPerms = map[string][]string{
		authtypes.FeeCollectorName: nil,
		governancetypes.ModuleName: nil,
	}
)

func init() {
	var err error
	DefaultNodeHome, err = helpers.GetNodeHomeDirectory(".pokdd")
	if err != nil {
		panic(err)
	}
}

// POKDApp is the tokenless POKD sovereign L1 application.
type POKDApp struct {
	*baseapp.BaseApp
	legacyAmino       *codec.LegacyAmino
	appCodec          codec.Codec
	txConfig          client.TxConfig
	interfaceRegistry codectypes.InterfaceRegistry

	keys map[string]*storetypes.KVStoreKey

	// Keepers
	AccountKeeper         authkeeper.AccountKeeper
	BankKeeper            bankkeeper.Keeper
	AuthorityKeeper       authoritykeeper.Keeper
	IdentityKeeper        identitykeeper.Keeper
	RightsKeeper          rightskeeper.Keeper
	VerificationKeeper    verificationkeeper.Keeper
	FeeGrantKeeper        feegrantkeeper.Keeper
	SponsorshipKeeper     sponsorshipkeeper.Keeper
	SettlementKeeper      settlementkeeper.Keeper
	EconomicsKeeper       economicskeeper.Keeper
	AgentKeeper           agentkeeper.Keeper
	GovernanceKeeper      governancekeeper.Keeper
	NodeCapitalKeeper     nodecapitalkeeper.Keeper
	UpgradeKeeper         *upgradekeeper.Keeper
	ConsensusParamsKeeper consensusparamkeeper.Keeper

	ModuleManager      *module.Manager
	BasicModuleManager module.BasicManager
	configurator       module.Configurator
}

// AuthorityAddress is the address that will own module parameters. In Milestone 1
// no live key controls it; x/authority will own it in a later change.
func AuthorityAddress() string {
	return authtypes.NewModuleAddress("authority").String()
}

// NewPOKDApp assembles the tokenless application.
func NewPOKDApp(
	logger log.Logger,
	db db.DB,
	loadLatest bool,
	appOpts servertypes.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) *POKDApp {
	interfaceRegistry, _ := codectypes.NewInterfaceRegistryWithOptions(codectypes.InterfaceRegistryOptions{
		ProtoFiles: proto.HybridResolver,
		SigningOptions: signing.Options{
			AddressCodec: address.Bech32Codec{
				Bech32Prefix: sdk.GetConfig().GetBech32AccountAddrPrefix(),
			},
			ValidatorAddressCodec: address.Bech32Codec{
				Bech32Prefix: sdk.GetConfig().GetBech32ValidatorAddrPrefix(),
			},
		},
	})
	appCodec := codec.NewProtoCodec(interfaceRegistry)
	legacyAmino := codec.NewLegacyAmino()
	txConfig := authtx.NewTxConfig(appCodec, authtx.DefaultSignModes)
	if err := interfaceRegistry.SigningContext().Validate(); err != nil {
		panic(err)
	}

	std.RegisterLegacyAminoCodec(legacyAmino)
	std.RegisterInterfaces(interfaceRegistry)
	baseAppOptions = append(baseAppOptions, baseapp.SetOptimisticExecution())

	bApp := baseapp.NewBaseApp(appName, logger, db, txConfig.TxDecoder(), baseAppOptions...)
	bApp.SetVersion(version.Version)
	bApp.SetInterfaceRegistry(interfaceRegistry)
	bApp.SetTxEncoder(txConfig.TxEncoder())

	keys := storetypes.NewKVStoreKeys(
		authtypes.StoreKey,
		banktypes.StoreKey,
		authoritytypes.StoreKey,
		identitytypes.StoreKey,
		rightstypes.StoreKey,
		verificationtypes.StoreKey,
		feegranttypes.StoreKey,
		sponsorshiptypes.StoreKey,
		settlementtypes.StoreKey,
		economicstypes.StoreKey,
		agenttypes.StoreKey,
		governancetypes.StoreKey,
		nodecapitaltypes.StoreKey,
		upgradetypes.StoreKey,
		consensusparamtypes.StoreKey,
	)

	if err := bApp.RegisterStreamingServices(appOpts, keys); err != nil {
		panic(err)
	}

	app := &POKDApp{
		BaseApp:           bApp,
		legacyAmino:       legacyAmino,
		appCodec:          appCodec,
		txConfig:          txConfig,
		interfaceRegistry: interfaceRegistry,
		keys:              keys,
	}

	authorityAddr := AuthorityAddress()

	app.ConsensusParamsKeeper = consensusparamkeeper.NewKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[consensusparamtypes.StoreKey]),
		authorityAddr,
		runtime.EventService{},
	)
	bApp.SetParamStore(app.ConsensusParamsKeeper.ParamsStore)

	app.AccountKeeper = authkeeper.NewAccountKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[authtypes.StoreKey]),
		authtypes.ProtoBaseAccount,
		maccPerms,
		authcodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix()),
		sdk.GetConfig().GetBech32AccountAddrPrefix(),
		authorityAddr,
		authkeeper.WithUnorderedTransactions(true),
	)

	app.BankKeeper = bankkeeper.NewBaseKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[banktypes.StoreKey]),
		app.AccountKeeper,
		BlockedAddresses(),
		authorityAddr,
		logger,
	)
	app.BankKeeper.AppendSendRestriction(NonTransferableSendRestriction(ModuleAccountAddrs()))

	app.AuthorityKeeper = authoritykeeper.NewKeeper(
		runtime.NewKVStoreService(keys[authoritytypes.StoreKey]),
		appCodec,
	)
	app.IdentityKeeper = identitykeeper.NewKeeper(
		runtime.NewKVStoreService(keys[identitytypes.StoreKey]),
		appCodec,
	)
	// RightsKeeper is constructed after SettlementKeeper below (it reads
	// settlement confirmations for MsgSettleRight).
	app.VerificationKeeper = verificationkeeper.NewKeeper(
		runtime.NewKVStoreService(keys[verificationtypes.StoreKey]),
		appCodec,
	)
	app.FeeGrantKeeper = feegrantkeeper.NewKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[feegranttypes.StoreKey]),
		app.AccountKeeper,
	).SetBankKeeper(app.BankKeeper)
	app.SponsorshipKeeper = sponsorshipkeeper.NewKeeper(
		runtime.NewKVStoreService(keys[sponsorshiptypes.StoreKey]),
		appCodec,
		sponsorshipkeeper.NewFeeGrantAdapter(app.FeeGrantKeeper),
		app.BankKeeper,
	)
	app.SettlementKeeper = settlementkeeper.NewKeeper(
		runtime.NewKVStoreService(keys[settlementtypes.StoreKey]),
		appCodec,
	)
	app.RightsKeeper = rightskeeper.NewKeeper(
		runtime.NewKVStoreService(keys[rightstypes.StoreKey]),
		appCodec,
		app.IdentityKeeper,
		app.SettlementKeeper,
	)
	app.EconomicsKeeper = economicskeeper.NewKeeper(
		runtime.NewKVStoreService(keys[economicstypes.StoreKey]),
		appCodec,
		app.IdentityKeeper,
		app.SettlementKeeper,
		app.VerificationKeeper,
	)
	app.AgentKeeper = agentkeeper.NewKeeper(
		runtime.NewKVStoreService(keys[agenttypes.StoreKey]),
		appCodec,
		app.IdentityKeeper,
	)
	app.GovernanceKeeper = governancekeeper.NewKeeper(
		runtime.NewKVStoreService(keys[governancetypes.StoreKey]),
		appCodec,
		app.AuthorityKeeper,
	)
	app.UpgradeKeeper = upgradekeeper.NewKeeper(
		parseSkipUpgradeHeights(appOpts),
		runtime.NewKVStoreService(keys[upgradetypes.StoreKey]),
		appCodec,
		resolveHomeDir(appOpts),
		bApp,
		GovernanceAuthorityAddress(),
	)
	app.GovernanceKeeper = app.GovernanceKeeper.
		WithUpgradeKeeper(app.UpgradeKeeper).
		WithSettlementKeeper(app.SettlementKeeper)
	app.NodeCapitalKeeper = nodecapitalkeeper.NewKeeper(
		runtime.NewKVStoreService(keys[nodecapitaltypes.StoreKey]),
		appCodec,
		app.IdentityKeeper,
		app.EconomicsKeeper,
		app.SettlementKeeper,
	)

	app.ModuleManager = module.NewManager(
		auth.NewAppModule(appCodec, app.AccountKeeper, authsims.RandomGenesisAccounts),
		bank.NewAppModule(appCodec, app.BankKeeper, app.AccountKeeper),
		authority.NewAppModule(appCodec, app.AuthorityKeeper),
		identity.NewAppModule(appCodec, app.IdentityKeeper),
		rights.NewAppModule(appCodec, app.RightsKeeper),
		verification.NewAppModule(appCodec, app.VerificationKeeper),
		feegrantmodule.NewAppModule(appCodec, app.AccountKeeper, app.BankKeeper, app.FeeGrantKeeper, interfaceRegistry),
		sponsorship.NewAppModule(appCodec, app.SponsorshipKeeper),
		settlement.NewAppModule(appCodec, app.SettlementKeeper),
		economics.NewAppModule(appCodec, app.EconomicsKeeper),
		agent.NewAppModule(appCodec, app.AgentKeeper),
		governance.NewAppModule(appCodec, app.GovernanceKeeper),
		nodecapital.NewAppModule(appCodec, app.NodeCapitalKeeper),
		upgrade.NewAppModule(app.UpgradeKeeper, app.AccountKeeper.AddressCodec()),
		consensus.NewAppModule(appCodec, app.ConsensusParamsKeeper),
	)

	app.BasicModuleManager = module.NewBasicManagerFromManager(app.ModuleManager, nil)
	app.BasicModuleManager.RegisterLegacyAminoCodec(legacyAmino)
	app.BasicModuleManager.RegisterInterfaces(interfaceRegistry)

	app.ModuleManager.SetOrderPreBlockers(
		upgradetypes.ModuleName,
		authtypes.ModuleName,
	)
	app.ModuleManager.SetOrderBeginBlockers(
		verificationtypes.ModuleName,
	)
	app.ModuleManager.SetOrderEndBlockers(
		banktypes.ModuleName,
		feegranttypes.ModuleName,
		authoritytypes.ModuleName,
		governancetypes.ModuleName,
		verificationtypes.ModuleName,
	)
	app.ModuleManager.SetOrderInitGenesis(
		authtypes.ModuleName,
		banktypes.ModuleName,
		authoritytypes.ModuleName,
		identitytypes.ModuleName,
		rightstypes.ModuleName,
		verificationtypes.ModuleName,
		feegranttypes.ModuleName,
		sponsorshiptypes.ModuleName,
		settlementtypes.ModuleName,
		economicstypes.ModuleName,
		agenttypes.ModuleName,
		governancetypes.ModuleName,
		nodecapitaltypes.ModuleName,
		upgradetypes.ModuleName,
		consensusparamtypes.ModuleName,
	)
	app.ModuleManager.SetOrderExportGenesis(
		consensusparamtypes.ModuleName,
		authtypes.ModuleName,
		banktypes.ModuleName,
		authoritytypes.ModuleName,
		identitytypes.ModuleName,
		rightstypes.ModuleName,
		verificationtypes.ModuleName,
		feegranttypes.ModuleName,
		sponsorshiptypes.ModuleName,
		settlementtypes.ModuleName,
		economicstypes.ModuleName,
		agenttypes.ModuleName,
		governancetypes.ModuleName,
		nodecapitaltypes.ModuleName,
		upgradetypes.ModuleName,
	)

	app.configurator = module.NewConfigurator(app.appCodec, app.MsgServiceRouter(), app.GRPCQueryRouter())
	if err := app.ModuleManager.RegisterServices(app.configurator); err != nil {
		panic(err)
	}
	autocliv1.RegisterQueryServer(app.GRPCQueryRouter(), runtimeservices.NewAutoCLIQueryService(app.ModuleManager.Modules))

	app.MountKVStores(keys)
	app.SetInitChainer(app.InitChainer)
	app.SetPreBlocker(app.PreBlocker)
	app.SetBeginBlocker(app.BeginBlocker)
	app.SetEndBlocker(app.EndBlocker)
	app.setAnteHandler(txConfig)
	app.setupUpgradeHandlers()
	app.setupUpgradeStoreLoaders()

	if loadLatest {
		if err := app.LoadLatestVersion(); err != nil {
			panic(fmt.Errorf("error loading last version: %w", err))
		}
	}

	return app
}

// AutoCliOpts returns the autocli options for the app.
func (app *POKDApp) AutoCliOpts() autocli.AppOptions {
	modules := make(map[string]appmodule.AppModule)
	for _, m := range app.ModuleManager.Modules {
		if moduleWithName, ok := m.(module.HasName); ok {
			moduleName := moduleWithName.Name()
			if appModule, ok := moduleWithName.(appmodule.AppModule); ok {
				modules[moduleName] = appModule
			}
		}
	}

	return autocli.AppOptions{
		Modules:               modules,
		ModuleOptions:         runtimeservices.ExtractAutoCLIOptions(app.ModuleManager.Modules),
		AddressCodec:          authcodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix()),
		ValidatorAddressCodec: authcodec.NewBech32Codec(sdk.GetConfig().GetBech32ValidatorAddrPrefix()),
		ConsensusAddressCodec: authcodec.NewBech32Codec(sdk.GetConfig().GetBech32ConsensusAddrPrefix()),
	}
}

func (app *POKDApp) setAnteHandler(txConfig client.TxConfig) {
	anteHandler, err := ante.NewAnteHandler(
		ante.HandlerOptions{
			AccountKeeper:   app.AccountKeeper,
			BankKeeper:      app.BankKeeper,
			FeegrantKeeper:  &app.FeeGrantKeeper,
			SignModeHandler: txConfig.SignModeHandler(),
			SigGasConsumer:  ante.DefaultSigVerificationGasConsumer,
			SigVerifyOptions: []ante.SigVerificationDecoratorOption{
				ante.WithUnorderedTxGasCost(ante.DefaultUnorderedTxGasCost),
				ante.WithMaxUnorderedTxTimeoutDuration(ante.DefaultMaxTimeoutDuration),
			},
		},
	)
	if err != nil {
		panic(err)
	}
	app.SetAnteHandler(anteHandler)
}

// RegisterAPIRoutes registers all application module routes with the API server.
func (app *POKDApp) RegisterAPIRoutes(apiSvr *api.Server, apiConfig config.APIConfig) {
	clientCtx := apiSvr.ClientCtx
	authtx.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	cmtservice.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	nodeservice.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	app.BasicModuleManager.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)

	if err := server.RegisterSwaggerAPI(apiSvr.ClientCtx, apiSvr.Router, apiConfig.Swagger); err != nil {
		panic(err)
	}
}

// RegisterTxService implements the Application.RegisterTxService method.
func (app *POKDApp) RegisterTxService(clientCtx client.Context) {
	authtx.RegisterTxService(app.GRPCQueryRouter(), clientCtx, app.Simulate, app.interfaceRegistry)
}

// RegisterTendermintService implements the Application.RegisterTendermintService method.
func (app *POKDApp) RegisterTendermintService(clientCtx client.Context) {
	cmtApp := server.NewCometABCIWrapper(app)
	cmtservice.RegisterTendermintService(
		clientCtx,
		app.GRPCQueryRouter(),
		app.interfaceRegistry,
		cmtApp.Query,
	)
}

func (app *POKDApp) RegisterNodeService(clientCtx client.Context, cfg config.Config) {
	nodeservice.RegisterNodeService(clientCtx, app.GRPCQueryRouter(), cfg, func() int64 {
		return app.CommitMultiStore().EarliestVersion()
	})
}

func (app *POKDApp) Name() string { return appName }

func (app *POKDApp) LegacyAmino() *codec.LegacyAmino { return app.legacyAmino }

func (app *POKDApp) PreBlocker(ctx sdk.Context, _ *abci.RequestFinalizeBlock) (*sdk.ResponsePreBlock, error) {
	return app.ModuleManager.PreBlock(ctx)
}

func (app *POKDApp) BeginBlocker(ctx sdk.Context) (sdk.BeginBlock, error) {
	return app.ModuleManager.BeginBlock(ctx)
}

func (app *POKDApp) EndBlocker(ctx sdk.Context) (sdk.EndBlock, error) {
	return app.ModuleManager.EndBlock(ctx)
}

// GenesisState is a map of raw module genesis JSON keyed by module name.
type GenesisState map[string]json.RawMessage

func (app *POKDApp) InitChainer(ctx sdk.Context, req *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
	var genesisState GenesisState
	if err := json.Unmarshal(req.AppStateBytes, &genesisState); err != nil {
		panic(err)
	}
	resp, err := app.ModuleManager.InitGenesis(ctx, app.appCodec, genesisState)
	if err != nil {
		return resp, err
	}
	if err := app.UpgradeKeeper.SetModuleVersionMap(ctx, app.ModuleManager.GetVersionMap()); err != nil {
		return nil, err
	}
	// Compatibility marker: a completely empty IAVL store (feegrant has no
	// genesis entries) writes an empty root value for every version, and
	// historical queries against it fail with "version does not exist". One
	// namespaced marker byte at genesis keeps the tree non-empty. Remove once
	// the upstream empty-store behaviour is fixed.
	if key := app.keys[feegranttypes.StoreKey]; key != nil {
		store := ctx.KVStore(key)
		markerKey := []byte{0xFF, 'p', 'o', 'k', 'd', '/', 'e', 'm', 'p', 't', 'y'}
		if !store.Has(markerKey) {
			store.Set(markerKey, []byte{1})
		}
	}
	return resp, nil
}

// SimulationManager is not used in Milestone 1.
func (app *POKDApp) SimulationManager() *module.SimulationManager { return nil }

func (app *POKDApp) InterfaceRegistry() codectypes.InterfaceRegistry {
	return app.interfaceRegistry
}

func (app *POKDApp) AppCodec() codec.Codec { return app.appCodec }

func (app *POKDApp) TxConfig() client.TxConfig { return app.txConfig }

// BlockedAddresses returns all module account addresses.
func BlockedAddresses() map[string]bool {
	return ModuleAccountAddrs()
}

// ModuleAccountAddrs returns the set of module account addresses.
func ModuleAccountAddrs() map[string]bool {
	addrs := make(map[string]bool, len(maccPerms))
	for acc := range maccPerms {
		addrs[authtypes.NewModuleAddress(acc).String()] = true
	}
	return addrs
}

// LoadHeight loads the app at the given height.
func (app *POKDApp) LoadHeight(height int64) error {
	return app.LoadVersion(height)
}

// DefaultGenesis returns default genesis from registered modules.
func (app *POKDApp) DefaultGenesis() GenesisState {
	return app.BasicModuleManager.DefaultGenesis(app.appCodec)
}
