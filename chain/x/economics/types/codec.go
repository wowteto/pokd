package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers legacy amino types (none).
func RegisterLegacyAminoCodec(_ *codec.LegacyAmino) {}

// RegisterInterfaces registers economics messages.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgRegisterBudget{},
		&MsgRevokeBudget{},
		&MsgAwardGoodnessPoints{},
		&MsgSubmitContributionProof{},
		&MsgDefineServiceTask{},
		&MsgAcceptServiceTask{},
		&MsgCompleteServiceTask{},
		&MsgEvaluateServiceTask{},
		&MsgIssueServiceReward{},
		&MsgLinkRewardSettlement{},
		&MsgMarkRewardSettled{},
		&MsgAwardBadge{},
		&MsgRevokeBadge{},
		&MsgUpdateReputation{},
		&MsgEvaluateEligibility{},
		&MsgUpdateParams{},
		&MsgRotateAuthority{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
