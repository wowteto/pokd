package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/authority/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the authority message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) AddValidator(ctx context.Context, msg *types.MsgAddValidator) (*types.MsgAddValidatorResponse, error) {
	if err := m.Keeper.AddValidator(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgAddValidatorResponse{}, nil
}

func (m msgServer) RemoveValidator(ctx context.Context, msg *types.MsgRemoveValidator) (*types.MsgRemoveValidatorResponse, error) {
	if err := m.Keeper.RemoveValidator(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgRemoveValidatorResponse{}, nil
}

func (m msgServer) UpdateValidatorPower(ctx context.Context, msg *types.MsgUpdateValidatorPower) (*types.MsgUpdateValidatorPowerResponse, error) {
	if err := m.Keeper.UpdateValidatorPower(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgUpdateValidatorPowerResponse{}, nil
}

func (m msgServer) RotateConsensusKey(ctx context.Context, msg *types.MsgRotateConsensusKey) (*types.MsgRotateConsensusKeyResponse, error) {
	if err := m.Keeper.RotateConsensusKey(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgRotateConsensusKeyResponse{}, nil
}

func (m msgServer) RecordEquivocationEvidence(ctx context.Context, msg *types.MsgRecordEquivocationEvidence) (*types.MsgRecordEquivocationEvidenceResponse, error) {
	evidenceID, err := m.Keeper.RecordEquivocationEvidence(sdk.UnwrapSDKContext(ctx), msg)
	if err != nil {
		return nil, err
	}
	return &types.MsgRecordEquivocationEvidenceResponse{EvidenceId: evidenceID}, nil
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	if err := m.Keeper.UpdateParams(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	if err := m.Keeper.RotateAuthority(sdk.UnwrapSDKContext(ctx), msg); err != nil {
		return nil, err
	}
	return &types.MsgRotateAuthorityResponse{}, nil
}
