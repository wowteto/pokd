package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/sponsorship/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the sponsorship query server.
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

func (q queryServer) Sponsor(ctx context.Context, req *types.QuerySponsorRequest) (*types.QuerySponsorResponse, error) {
	if req == nil || req.SponsorId == "" {
		return nil, status.Error(codes.InvalidArgument, "sponsor_id is required")
	}
	s, found, err := q.GetSponsor(sdk.UnwrapSDKContext(ctx), req.SponsorId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "sponsor %s", req.SponsorId)
	}
	return &types.QuerySponsorResponse{Sponsor: s}, nil
}

func (q queryServer) Usage(ctx context.Context, req *types.QueryUsageRequest) (*types.QueryUsageResponse, error) {
	if req == nil || req.SponsorId == "" {
		return nil, status.Error(codes.InvalidArgument, "sponsor_id is required")
	}
	u, _, err := q.GetUsage(sdk.UnwrapSDKContext(ctx), req.SponsorId, req.Epoch)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryUsageResponse{Usage: u}, nil
}
