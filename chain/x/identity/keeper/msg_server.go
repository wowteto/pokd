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
