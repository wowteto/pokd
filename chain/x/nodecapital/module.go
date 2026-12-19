package nodecapital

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

	"github.com/pokd/pokd/chain/x/nodecapital/keeper"
	"github.com/pokd/pokd/chain/x/nodecapital/types"
)

var (
	_ module.AppModuleBasic      = AppModuleBasic{}
	_ module.HasGenesisBasics    = AppModuleBasic{}
	_ appmodule.AppModule        = AppModule{}
	_ module.HasGenesis          = AppModule{}
	_ module.HasServices         = AppModule{}
	_ module.HasConsensusVersion = AppModule{}
)

// AppModuleBasic implements stateless nodecapital methods.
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

// DefaultGenesis returns the default nodecapital genesis.
func (AppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(&types.GenesisState{Params: &types.Params{}})
}

// ValidateGenesis validates nodecapital genesis.
func (AppModuleBasic) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs types.GenesisState
	if err := cdc.UnmarshalJSON(bz, &gs); err != nil {
		return err
	}
	return gs.Validate()
}

// AppModule implements stateful nodecapital methods.
type AppModule struct {
	AppModuleBasic
	keeper keeper.Keeper
}

// NewAppModule creates the nodecapital app module.
func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{AppModuleBasic: AppModuleBasic{cdc: cdc}, keeper: k}
}

// InitGenesis writes nodecapital state.
func (am AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, data json.RawMessage) {
	var gs types.GenesisState
	cdc.MustUnmarshalJSON(data, &gs)
	if err := am.keeper.InitGenesis(ctx, &gs); err != nil {
		panic(err)
	}
}

// ExportGenesis reads nodecapital state.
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

// AutoCLIOptions exposes nodecapital commands.
func (AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.nodecapital.v1.Msg",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "RegisterNode", Use: "register-node"},
				{RpcMethod: "UpdateNodeStatus", Use: "update-node-status"},
				{RpcMethod: "PublishProject", Use: "publish-project"},
				{RpcMethod: "CloseProject", Use: "close-project"},
				{RpcMethod: "RecordSupportIntent", Use: "record-support-intent"},
				{RpcMethod: "CreateOrder", Use: "create-order"},
				{RpcMethod: "AcceptOrder", Use: "accept-order"},
				{RpcMethod: "CompleteOrder", Use: "complete-order"},
				{RpcMethod: "AcceptDelivery", Use: "accept-delivery"},
				{RpcMethod: "RecordRevenue", Use: "record-revenue"},
				{RpcMethod: "LinkRevenueSettlement", Use: "link-revenue-settlement"},
				{RpcMethod: "MarkRevenueSettled", Use: "mark-revenue-settled"},
				{RpcMethod: "UpdatePerformance", Use: "update-performance"},
				{RpcMethod: "UpdateParams", Use: "update-params"},
				{RpcMethod: "RotateAuthority", Use: "rotate-authority"},
			},
		},
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.nodecapital.v1.Query",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params"},
				{RpcMethod: "Node", Use: "node [node-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "node_id"}}},
				{RpcMethod: "Project", Use: "project [project-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "project_id"}}},
				{RpcMethod: "Order", Use: "order [order-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "order_id"}}},
				{RpcMethod: "Revenue", Use: "revenue [revenue-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "revenue_id"}}},
				{RpcMethod: "Performance", Use: "performance [node-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "node_id"}}},
			},
		},
	}
}
