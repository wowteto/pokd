package authority

import (
	"context"
	"encoding/json"

	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"
	"cosmossdk.io/core/appmodule"
	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"

	"github.com/pokd/pokd/chain/x/authority/keeper"
	"github.com/pokd/pokd/chain/x/authority/types"
)

var (
	_ module.AppModuleBasic      = AppModuleBasic{}
	_ module.HasGenesisBasics    = AppModuleBasic{}
	_ appmodule.AppModule        = AppModule{}
	_ module.HasABCIGenesis      = AppModule{}
	_ module.HasABCIEndBlock     = AppModule{}
	_ module.HasConsensusVersion = AppModule{}
)

// AppModuleBasic implements the stateless module methods.
type AppModuleBasic struct {
	cdc codec.Codec
}

// Name returns the module name.
func (AppModuleBasic) Name() string { return types.ModuleName }

// RegisterLegacyAminoCodec registers legacy amino types.
func (AppModuleBasic) RegisterLegacyAminoCodec(amino *codec.LegacyAmino) {
	types.RegisterLegacyAminoCodec(amino)
}

// RegisterInterfaces registers interface implementations.
func (AppModuleBasic) RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	types.RegisterInterfaces(registry)
}

// RegisterGRPCGatewayRoutes is a no-op: no gateway routes are exposed yet.
func (AppModuleBasic) RegisterGRPCGatewayRoutes(_ client.Context, _ *runtime.ServeMux) {}

// DefaultGenesis returns the default authority genesis.
func (AppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(types.DefaultGenesis())
}

// ValidateGenesis validates authority genesis.
func (AppModuleBasic) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs types.GenesisState
	if err := cdc.UnmarshalJSON(bz, &gs); err != nil {
		return err
	}
	return gs.Validate()
}

// AppModule implements the stateful module methods.
type AppModule struct {
	AppModuleBasic
	keeper keeper.Keeper
}

// NewAppModule creates the authority app module.
func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{AppModuleBasic: AppModuleBasic{cdc: cdc}, keeper: k}
}

// InitGenesis stores the validator set and returns CometBFT validator updates.
// This is the only genesis source of consensus power in POKD: no staking exists.
func (am AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, data json.RawMessage) []abci.ValidatorUpdate {
	var gs types.GenesisState
	cdc.MustUnmarshalJSON(data, &gs)
	updates, err := am.keeper.InitGenesis(ctx, &gs)
	if err != nil {
		panic(err)
	}
	return updates
}

// ExportGenesis exports the authority state.
func (am AppModule) ExportGenesis(ctx sdk.Context, cdc codec.JSONCodec) json.RawMessage {
	gs, err := am.keeper.ExportGenesis(ctx)
	if err != nil {
		panic(err)
	}
	return cdc.MustMarshalJSON(gs)
}

// RegisterServices registers Msg and Query services.
func (am AppModule) RegisterServices(cfg module.Configurator) {
	types.RegisterMsgServer(cfg.MsgServer(), keeper.NewMsgServerImpl(am.keeper))
	types.RegisterQueryServer(cfg.QueryServer(), keeper.NewQueryServer(am.keeper))
}

// EndBlock reconciles the desired validator set with CometBFT.
func (am AppModule) EndBlock(ctx context.Context) ([]abci.ValidatorUpdate, error) {
	return am.keeper.EndBlock(ctx)
}

// ConsensusVersion returns the module consensus version.
func (AppModule) ConsensusVersion() uint64 { return 1 }

// IsOnePerModuleType marks the module as one-per-module.
func (AppModule) IsOnePerModuleType() {}

// IsAppModule marks the type as an app module.
func (AppModule) IsAppModule() {}

// AutoCLIOptions exposes the authority tx and query commands.
func (AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.authority.v1.Msg",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "AddValidator", Use: "add-validator"},
				{RpcMethod: "RemoveValidator", Use: "remove-validator"},
				{RpcMethod: "UpdateValidatorPower", Use: "update-validator-power"},
				{RpcMethod: "RotateConsensusKey", Use: "rotate-consensus-key"},
				{RpcMethod: "RecordEquivocationEvidence", Use: "record-equivocation-evidence"},
				{RpcMethod: "UpdateParams", Use: "update-params"},
				{RpcMethod: "RotateAuthority", Use: "rotate-authority"},
			},
		},
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.authority.v1.Query",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params"},
				{RpcMethod: "Validator", Use: "validator [operator-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "operator_id"}}},
				{RpcMethod: "Validators", Use: "validators"},
				{RpcMethod: "EquivocationEvidence", Use: "equivocation-evidence [evidence-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "evidence_id"}}},
			},
		},
	}
}
