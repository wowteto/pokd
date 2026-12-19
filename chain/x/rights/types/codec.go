package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers legacy amino types (none).
func RegisterLegacyAminoCodec(_ *codec.LegacyAmino) {}

// RegisterInterfaces registers message implementations and the Msg service.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgIssueRight{},
		&MsgActivateRight{},
		&MsgExerciseRight{},
		&MsgApproveRight{},
		&MsgRevokeRight{},
		&MsgComposeRights{},
		&MsgTransferRight{},
		&MsgApproveTransfer{},
		&MsgDelegateRight{},
		&MsgRevokeDelegation{},
		&MsgSuspendRight{},
		&MsgResumeRight{},
		&MsgSettleRight{},
		&MsgUpdateParams{},
		&MsgRotateAuthority{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
