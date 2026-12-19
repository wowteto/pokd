package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/identity/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the identity query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: params}, nil
}

func (q queryServer) Issuer(ctx context.Context, req *types.QueryIssuerRequest) (*types.QueryIssuerResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	issuer, found, err := q.GetIssuer(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "issuer %s", req.Did)
	}
	return &types.QueryIssuerResponse{Issuer: issuer}, nil
}

func (q queryServer) Party(ctx context.Context, req *types.QueryPartyRequest) (*types.QueryPartyResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	party, found, err := q.GetParty(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "party %s", req.Did)
	}
	return &types.QueryPartyResponse{Party: party}, nil
}

func (q queryServer) PartyByPaymentAddress(ctx context.Context, req *types.QueryPartyByPaymentAddressRequest) (*types.QueryPartyByPaymentAddressResponse, error) {
	if req == nil || req.Rail == "" || req.Address == "" {
		return nil, status.Error(codes.InvalidArgument, "rail and address are required")
	}
	did, found, err := q.GetDidByPaymentAddress(sdk.UnwrapSDKContext(ctx), req.Rail, req.Address)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if !found {
		return nil, status.Error(codes.NotFound, "payment address binding not found")
	}
	return &types.QueryPartyByPaymentAddressResponse{Did: did}, nil
}
