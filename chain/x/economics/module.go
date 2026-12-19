package economics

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

	"github.com/pokd/pokd/chain/x/economics/keeper"
	"github.com/pokd/pokd/chain/x/economics/types"
)

var (
	_ module.AppModuleBasic      = AppModuleBasic{}
	_ module.HasGenesisBasics    = AppModuleBasic{}
	_ appmodule.AppModule        = AppModule{}
	_ module.HasGenesis          = AppModule{}
	_ module.HasServices         = AppModule{}
	_ module.HasConsensusVersion = AppModule{}
)

// AppModuleBasic implements stateless economics methods.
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

// DefaultGenesis returns the default economics genesis.
func (AppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(&types.GenesisState{Params: &types.Params{}})
}

// ValidateGenesis validates economics genesis.
func (AppModuleBasic) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs types.GenesisState
	if err := cdc.UnmarshalJSON(bz, &gs); err != nil {
		return err
	}
	return gs.Validate()
}

// AppModule implements stateful economics methods.
type AppModule struct {
	AppModuleBasic
	keeper keeper.Keeper
}

// NewAppModule creates the economics app module.
func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{AppModuleBasic: AppModuleBasic{cdc: cdc}, keeper: k}
}

// InitGenesis writes economics state.
func (am AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, data json.RawMessage) {
	var gs types.GenesisState
	cdc.MustUnmarshalJSON(data, &gs)
	if err := am.keeper.InitGenesis(ctx, &gs); err != nil {
		panic(err)
	}
}

// ExportGenesis reads economics state.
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

// AutoCLIOptions exposes economics commands.
func (AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.economics.v1.Msg",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "RegisterBudget", Use: "register-budget"},
				{RpcMethod: "RevokeBudget", Use: "revoke-budget"},
				{RpcMethod: "AwardGoodnessPoints", Use: "award-goodness-points"},
				{RpcMethod: "SubmitContributionProof", Use: "submit-contribution-proof"},
				{RpcMethod: "DefineServiceTask", Use: "define-service-task"},
				{RpcMethod: "AcceptServiceTask", Use: "accept-service-task"},
				{RpcMethod: "CompleteServiceTask", Use: "complete-service-task"},
				{RpcMethod: "EvaluateServiceTask", Use: "evaluate-service-task"},
				{RpcMethod: "IssueServiceReward", Use: "issue-service-reward"},
				{RpcMethod: "LinkRewardSettlement", Use: "link-reward-settlement"},
				{RpcMethod: "MarkRewardSettled", Use: "mark-reward-settled"},
				{RpcMethod: "AwardBadge", Use: "award-badge"},
				{RpcMethod: "RevokeBadge", Use: "revoke-badge"},
				{RpcMethod: "UpdateReputation", Use: "update-reputation"},
				{RpcMethod: "EvaluateEligibility", Use: "evaluate-eligibility"},
				{RpcMethod: "UpdateParams", Use: "update-params"},
				{RpcMethod: "RotateAuthority", Use: "rotate-authority"},
			},
		},
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: "pokd.economics.v1.Query",
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params"},
				{RpcMethod: "Budget", Use: "budget [budget-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "budget_id"}}},
				{RpcMethod: "Task", Use: "task [task-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "task_id"}}},
				{RpcMethod: "Reward", Use: "reward [reward-id]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "reward_id"}}},
				{RpcMethod: "ProofsByDid", Use: "proofs-by-did [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
				{RpcMethod: "Goodness", Use: "goodness [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
				{RpcMethod: "BadgesByDid", Use: "badges-by-did [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
				{RpcMethod: "Reputation", Use: "reputation [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
				{RpcMethod: "Eligibility", Use: "eligibility [did]", PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "did"}}},
			},
		},
	}
}
