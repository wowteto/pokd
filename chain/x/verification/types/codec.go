package types

import (
	"crypto/sha256"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func sum256(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:]
}

// RegisterLegacyAminoCodec registers legacy amino types (none).
func RegisterLegacyAminoCodec(_ *codec.LegacyAmino) {}

// RegisterInterfaces registers message implementations and the Msg service.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgRegisterVerifier{},
		&MsgUpdateVerifierStatus{},
		&MsgCreateTask{},
		&MsgSubmitAttestation{},
		&MsgOpenDispute{},
		&MsgResolveDispute{},
		&MsgUpdateParams{},
		&MsgRotateAuthority{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
