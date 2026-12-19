package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers legacy amino types (none).
func RegisterLegacyAminoCodec(_ *codec.LegacyAmino) {}

// RegisterInterfaces registers nodecapital messages.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgRegisterNode{},
		&MsgUpdateNodeStatus{},
		&MsgPublishProject{},
		&MsgCloseProject{},
		&MsgRecordSupportIntent{},
		&MsgCreateOrder{},
		&MsgAcceptOrder{},
		&MsgCompleteOrder{},
		&MsgAcceptDelivery{},
		&MsgRecordRevenue{},
		&MsgLinkRevenueSettlement{},
		&MsgMarkRevenueSettled{},
		&MsgUpdatePerformance{},
		&MsgUpdateParams{},
		&MsgRotateAuthority{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
