package rights

import (
	"encoding/json"

	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"
	"cosmossdk.io/core/appmodule"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"

	"github.com/pokd/pokd/chain/x/rights/keeper"
	"github.com/pokd/pokd/chain/x/rights/types"
)

var (
	_ module.AppModuleBasic      = AppModuleBasic{}
	_ module.HasGenesisBasics    = AppModuleBasic{}
	_ appmodule.AppModule        = AppModule{}
	_ module.HasGenesis          = AppModule{}
	_ module.HasServices         = AppModule{}
	_ module.HasConsensusVersion = AppModule{}
)

// AppModuleBasic implements stateless rights methods.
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

// RegisterGRPCGatewayRoutes is a no-op in Milestone 2.
func (AppModuleBasic) RegisterGRPCGatewayRoutes(_ client.Context, _ *runtime.ServeMux) {}

// DefaultGenesis returns the default rights genesis.
func (AppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(&types.GenesisState{Params: &types.Params{}})
}

// ValidateGenesis validates rights genesis.
func (AppModuleBasic) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs types.GenesisState
	if err := cdc.UnmarshalJSON(bz, &gs); err != nil {
		return err
	}
	return gs.Validate()
}

// AppModule implements stateful rights methods.
type AppModule struct {
	AppModuleBasic
	keeper keeper.Keeper
}

// NewAppModule creates the rights app module.
func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{AppModuleBasic: AppModuleBasic{cdc: cdc}, keeper: k}
}

// InitGenesis writes the rights registry.
func (am AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, data json.RawMessage) {
	var gs types.GenesisState
	cdc.MustUnmarshalJSON(data, &gs)
	if err := am.keeper.InitGenesis(ctx, &gs); err != nil {
		panic(err)
	}
}

// ExportGenesis reads the rights registry.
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

// ConsensusVersion returns the module consensus version.
func (AppModule) ConsensusVersion() uint64 { return 1 }

// IsOnePerModuleType marks the module as one-per-module.
func (AppModule) IsOnePerModuleType() {}

// IsAppModule marks the type as an app module.
func (AppModule) IsAppModule() {}

// AutoCLIOptions exposes rights tx and query commands.
func (AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.rights.v1.Msg",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "IssueRight", Use: "issue-right"},
				{RpcMethod: "ActivateRight", Use: "activate-right"},
				{RpcMethod: "ExerciseRight", Use: "exercise-right"},
				{RpcMethod: "ApproveRight", Use: "approve-right"},
				{RpcMethod: "RevokeRight", Use: "revoke-right"},
				{RpcMethod: "ComposeRights", Use: "compose-rights"},
				{RpcMethod: "TransferRight", Use: "transfer-right"},
				{RpcMethod: "ApproveTransfer", Use: "approve-transfer"},
				{RpcMethod: "DelegateRight", Use: "delegate-right"},
				{RpcMethod: "RevokeDelegation", Use: "revoke-delegation"},
				{RpcMethod: "SuspendRight", Use: "suspend-right"},
				{RpcMethod: "ResumeRight", Use: "resume-right"},
				{RpcMethod: "SettleRight", Use: "settle-right"},
				{RpcMethod: "UpdateParams", Use: "update-params"},
				{RpcMethod: "RotateAuthority", Use: "rotate-authority"},
			},
		},
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.rights.v1.Query",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params"},
				{RpcMethod: "Right", Use: "right [rights-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "rights_id"}}},
				{RpcMethod: "Composition", Use: "composition [aggregate-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "aggregate_id"}}},
				{RpcMethod: "Delegation", Use: "delegation [delegation-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "delegation_id"}}},
				{RpcMethod: "RightsByHolder", Use: "rights-by-holder [holder-ref]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "holder_ref"}}},
				{RpcMethod: "DelegationsByRight", Use: "delegations-by-right [rights-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "rights_id"}}},
			},
		},
	}
}
