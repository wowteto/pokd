package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/rights/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the rights query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

const (
	defaultQueryLimit = 50
	maxQueryLimit     = 200
)

func clampLimit(l uint32) int {
	if l == 0 {
		return defaultQueryLimit
	}
	if int(l) > maxQueryLimit {
		return maxQueryLimit
	}
	return int(l)
}

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: params}, nil
}

func (q queryServer) Right(ctx context.Context, req *types.QueryRightRequest) (*types.QueryRightResponse, error) {
	if req == nil || req.RightsId == "" {
		return nil, status.Error(codes.InvalidArgument, "rights_id is required")
	}
	right, found, err := q.GetRight(sdk.UnwrapSDKContext(ctx), req.RightsId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "right %s", req.RightsId)
	}
	return &types.QueryRightResponse{Right: right}, nil
}

func (q queryServer) Delegation(ctx context.Context, req *types.QueryDelegationRequest) (*types.QueryDelegationResponse, error) {
	if req == nil || req.DelegationId == "" {
		return nil, status.Error(codes.InvalidArgument, "delegation_id is required")
	}
	d, found, err := q.GetDelegation(sdk.UnwrapSDKContext(ctx), req.DelegationId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "delegation %s", req.DelegationId)
	}
	return &types.QueryDelegationResponse{Delegation: d}, nil
}

func (q queryServer) RightsByHolder(ctx context.Context, req *types.QueryRightsByHolderRequest) (*types.QueryRightsByHolderResponse, error) {
	if req == nil || req.HolderRef == "" {
		return nil, status.Error(codes.InvalidArgument, "holder_ref is required")
	}
	rights, err := q.GetRightsByHolderPaginated(sdk.UnwrapSDKContext(ctx), req.HolderRef, req.StartAfter, clampLimit(req.Limit))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryRightsByHolderResponse{Rights: rights}, nil
}

func (q queryServer) DelegationsByRight(ctx context.Context, req *types.QueryDelegationsByRightRequest) (*types.QueryDelegationsByRightResponse, error) {
	if req == nil || req.RightsId == "" {
		return nil, status.Error(codes.InvalidArgument, "rights_id is required")
	}
	dels, err := q.GetDelegationsForRightPaginated(sdk.UnwrapSDKContext(ctx), req.RightsId, req.StartAfter, clampLimit(req.Limit))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryDelegationsByRightResponse{Delegations: dels}, nil
}

func (q queryServer) Composition(ctx context.Context, req *types.QueryCompositionRequest) (*types.QueryCompositionResponse, error) {
	if req == nil || req.AggregateId == "" {
		return nil, status.Error(codes.InvalidArgument, "aggregate_id is required")
	}
	comp, found, err := q.GetComposition(sdk.UnwrapSDKContext(ctx), req.AggregateId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "composition %s", req.AggregateId)
	}
	return &types.QueryCompositionResponse{Composition: comp}, nil
}
