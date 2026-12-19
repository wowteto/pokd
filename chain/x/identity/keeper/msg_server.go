package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/identity/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the identity message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterIssuer(ctx context.Context, msg *types.MsgRegisterIssuer) (*types.MsgRegisterIssuerResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	record := &types.IssuerRecord{
		Did:                 msg.Did,
		Name:                msg.Name,
		Jurisdiction:        msg.Jurisdiction,
		Profiles:            msg.Profiles,
		ControllerAddresses: msg.ControllerAddresses,
		Status:              types.IssuerActive,
		LegalDocHash:        msg.LegalDocHash,
	}
	gs := &types.GenesisState{
		Params:  &types.Params{Authority: msg.Signer},
		Issuers: []*types.IssuerRecord{record},
	}
	if err := gs.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if exists, err := m.Keeper.HasDid(ctxSDK, record.Did); err != nil {
		return nil, err
	} else if exists {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "did already registered")
	}
	if err := m.SetIssuer(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterIssuerResponse{}, nil
}

func (m msgServer) UpdateIssuerStatus(ctx context.Context, msg *types.MsgUpdateIssuerStatus) (*types.MsgUpdateIssuerStatusResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	switch msg.Status {
	case types.IssuerActive, types.IssuerInactive, types.IssuerSuspended:
	default:
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "invalid issuer status")
	}
	issuer, found, err := m.GetIssuer(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrNotFound, "issuer not found")
	}
	issuer.Status = msg.Status
	if err := m.SetIssuer(ctxSDK, issuer); err != nil {
		return nil, err
	}
	return &types.MsgUpdateIssuerStatusResponse{}, nil
}

func (m msgServer) RegisterParty(ctx context.Context, msg *types.MsgRegisterParty) (*types.MsgRegisterPartyResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	record := &types.PartyRecord{
		Did:                 msg.Did,
		ControllerAddresses: msg.ControllerAddresses,
	}
	gs := &types.GenesisState{
		Params:  &types.Params{Authority: msg.Signer},
		Parties: []*types.PartyRecord{record},
	}
	if err := gs.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if exists, err := m.Keeper.HasDid(ctxSDK, record.Did); err != nil {
		return nil, err
	} else if exists {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "did already registered")
	}
	if err := m.SetParty(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterPartyResponse{}, nil
}

func (m msgServer) BindPaymentAddress(ctx context.Context, msg *types.MsgBindPaymentAddress) (*types.MsgBindPaymentAddressResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	r, a, err := types.NormalizePaymentAddress(msg.Rail, msg.Address)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	ok, err := m.IsController(ctxSDK, msg.Did, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer must control target did")
	}
	if owner, found, err := m.GetDidByPaymentAddress(ctxSDK, r, a); err != nil {
		return nil, err
	} else if found {
		if owner == msg.Did {
			return &types.MsgBindPaymentAddressResponse{}, nil
		}
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "payment address already bound to %s", owner)
	}

	binding := &types.PaymentAddressBinding{Rail: r, Address: a}
	if issuer, found, err := m.GetIssuer(ctxSDK, msg.Did); err != nil {
		return nil, err
	} else if found {
		if issuer.Status != types.IssuerActive {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "issuer is not active")
		}
		issuer.PaymentAddresses = append(issuer.PaymentAddresses, binding)
		if err := m.SetIssuer(ctxSDK, issuer); err != nil {
			return nil, err
		}
		ctxSDK.EventManager().EmitEvent(sdk.NewEvent("payment_address_bound",
			sdk.NewAttribute("did", msg.Did),
			sdk.NewAttribute("rail", r),
			sdk.NewAttribute("address", a),
		))
		return &types.MsgBindPaymentAddressResponse{}, nil
	}

	party, found, err := m.GetParty(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrNotFound, "did not found")
	}
	party.PaymentAddresses = append(party.PaymentAddresses, binding)
	if err := m.SetParty(ctxSDK, party); err != nil {
		return nil, err
	}
	ctxSDK.EventManager().EmitEvent(sdk.NewEvent("payment_address_bound",
		sdk.NewAttribute("did", msg.Did),
		sdk.NewAttribute("rail", r),
		sdk.NewAttribute("address", a),
	))
	return &types.MsgBindPaymentAddressResponse{}, nil
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	current, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Params == nil || msg.Params.Authority != current.Authority {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "params.authority must equal current authority; use RotateAuthority")
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := m.SetParams(ctxSDK, msg.Params); err != nil {
		return nil, err
	}
	ctxSDK.EventManager().EmitEvent(sdk.NewEvent("identity_params_updated",
		sdk.NewAttribute("authority", msg.Params.Authority),
	))
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority || msg.NewAuthority == msg.Signer {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "invalid new_authority confirmation")
	}
	next := &types.Params{Authority: msg.NewAuthority}
	if err := next.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := m.SetParams(ctxSDK, next); err != nil {
		return nil, err
	}
	ctxSDK.EventManager().EmitEvent(sdk.NewEvent("identity_authority_rotated",
		sdk.NewAttribute("old_authority", msg.Signer),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	))
	return &types.MsgRotateAuthorityResponse{}, nil
}

func (m msgServer) checkAuthority(ctx sdk.Context, signer string) error {
	authority, err := m.GetAuthority(ctx)
	if err != nil {
		return err
	}
	if signer != authority {
		return errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", authority)
	}
	return nil
}
