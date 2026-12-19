package governance

import (
	"context"
	"encoding/json"

	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"
	"cosmossdk.io/core/appmodule"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"

	"github.com/pokd/pokd/chain/x/governance/keeper"
	"github.com/pokd/pokd/chain/x/governance/types"
)

var (
	_ module.AppModuleBasic      = AppModuleBasic{}
	_ module.HasGenesisBasics    = AppModuleBasic{}
	_ appmodule.AppModule        = AppModule{}
	_ module.HasGenesis          = AppModule{}
	_ module.HasServices         = AppModule{}
	_ module.HasConsensusVersion = AppModule{}
	_ appmodule.HasEndBlocker    = AppModule{}
)

// AppModuleBasic implements stateless governance methods.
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

// RegisterGRPCGatewayRoutes is a no-op in this milestone.
func (AppModuleBasic) RegisterGRPCGatewayRoutes(_ client.Context, _ *runtime.ServeMux) {}

// DefaultGenesis returns the default governance genesis.
func (AppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(&types.GenesisState{Params: &types.Params{}})
}

// ValidateGenesis validates governance genesis.
func (AppModuleBasic) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs types.GenesisState
	if err := cdc.UnmarshalJSON(bz, &gs); err != nil {
		return err
	}
	return gs.Validate()
}

// AppModule implements stateful governance methods.
type AppModule struct {
	AppModuleBasic
	keeper keeper.Keeper
}

// NewAppModule creates the governance app module.
func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{AppModuleBasic: AppModuleBasic{cdc: cdc}, keeper: k}
}

// InitGenesis writes governance state.
func (am AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, data json.RawMessage) {
	var gs types.GenesisState
	cdc.MustUnmarshalJSON(data, &gs)
	if err := am.keeper.InitGenesis(ctx, &gs); err != nil {
		panic(err)
	}
}

// ExportGenesis reads governance state.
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

// EndBlock tallies finished votes and expires emergencies.
func (am AppModule) EndBlock(ctx context.Context) error {
	return keeper.NewMsgServerImpl(am.keeper).(interface {
		EndBlock(context.Context) error
	}).EndBlock(ctx)
}

// ConsensusVersion returns the module consensus version.
func (AppModule) ConsensusVersion() uint64 { return 1 }

// IsOnePerModuleType marks the module as one-per-module.
func (AppModule) IsOnePerModuleType() {}

// IsAppModule marks the type as an app module.
func (AppModule) IsAppModule() {}

// AutoCLIOptions exposes governance commands.
func (AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.governance.v1.Msg",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "CreateBody", Use: "create-body"},
				{RpcMethod: "AddMember", Use: "add-member"},
				{RpcMethod: "UpdateMemberStatus", Use: "update-member-status"},
				{RpcMethod: "SubmitProposal", Use: "submit-proposal"},
				{RpcMethod: "Vote", Use: "vote"},
				{RpcMethod: "ExecuteProposal", Use: "execute-proposal"},
				{RpcMethod: "EmergencySuspend", Use: "emergency-suspend"},
				{RpcMethod: "RatifyEmergency", Use: "ratify-emergency"},
				{RpcMethod: "UpdateParams", Use: "update-params"},
				{RpcMethod: "RotateAuthority", Use: "rotate-authority"},
			},
		},
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.governance.v1.Query",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params"},
				{RpcMethod: "Body", Use: "body [body-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "body_id"}}},
				{RpcMethod: "Member", Use: "member [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
				{RpcMethod: "Proposal", Use: "proposal [proposal-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "proposal_id"}}},
				{RpcMethod: "Votes", Use: "votes [proposal-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "proposal_id"}}},
			},
		},
	}
}
