package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/settlement/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the settlement query server.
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

func (q queryServer) Settlement(ctx context.Context, req *types.QuerySettlementRequest) (*types.QuerySettlementResponse, error) {
	if req == nil || req.SettlementId == "" {
		return nil, status.Error(codes.InvalidArgument, "settlement_id is required")
	}
	s, found, err := q.GetSettlement(sdk.UnwrapSDKContext(ctx), req.SettlementId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "settlement %s", req.SettlementId)
	}
	return &types.QuerySettlementResponse{Settlement: s}, nil
}

func (q queryServer) Provider(ctx context.Context, req *types.QueryProviderRequest) (*types.QueryProviderResponse, error) {
	if req == nil || req.ProviderId == "" {
		return nil, status.Error(codes.InvalidArgument, "provider_id is required")
	}
	p, found, err := q.GetProvider(sdk.UnwrapSDKContext(ctx), req.ProviderId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "provider %s", req.ProviderId)
	}
	return &types.QueryProviderResponse{Provider: p}, nil
}
