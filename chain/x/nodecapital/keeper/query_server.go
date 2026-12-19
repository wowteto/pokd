package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/nodecapital/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the nodecapital query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

const (
	defaultQueryLimit = 50
	maxQueryLimit     = 200
)

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: params}, nil
}

func (q queryServer) Node(ctx context.Context, req *types.QueryNodeRequest) (*types.QueryNodeResponse, error) {
	if req == nil || req.NodeId == "" {
		return nil, status.Error(codes.InvalidArgument, "node_id is required")
	}
	n, found, err := q.GetNode(sdk.UnwrapSDKContext(ctx), req.NodeId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "node %s", req.NodeId)
	}
	return &types.QueryNodeResponse{Node: n}, nil
}

func (q queryServer) Project(ctx context.Context, req *types.QueryProjectRequest) (*types.QueryProjectResponse, error) {
	if req == nil || req.ProjectId == "" {
		return nil, status.Error(codes.InvalidArgument, "project_id is required")
	}
	p, found, err := q.GetProject(sdk.UnwrapSDKContext(ctx), req.ProjectId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "project %s", req.ProjectId)
	}
	return &types.QueryProjectResponse{Project: p}, nil
}

func (q queryServer) SupportIntents(ctx context.Context, req *types.QuerySupportIntentsRequest) (*types.QuerySupportIntentsResponse, error) {
	if req == nil || req.ProjectId == "" {
		return nil, status.Error(codes.InvalidArgument, "project_id is required")
	}
	intents, err := q.GetIntentsByProject(sdk.UnwrapSDKContext(ctx), req.ProjectId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := defaultQueryLimit
	if req.Limit > 0 {
		limit = int(req.Limit)
	}
	if limit > maxQueryLimit {
		limit = maxQueryLimit
	}
	out := make([]*types.SupportIntentRecord, 0, len(intents))
	for _, it := range intents {
		if req.StartAfter != "" && it.IntentId <= req.StartAfter {
			continue
		}
		out = append(out, it)
		if len(out) >= limit {
			break
		}
	}
	return &types.QuerySupportIntentsResponse{Intents: out}, nil
}

func (q queryServer) Order(ctx context.Context, req *types.QueryOrderRequest) (*types.QueryOrderResponse, error) {
	if req == nil || req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}
	o, found, err := q.GetOrder(sdk.UnwrapSDKContext(ctx), req.OrderId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "order %s", req.OrderId)
	}
	return &types.QueryOrderResponse{Order: o}, nil
}

func (q queryServer) Revenue(ctx context.Context, req *types.QueryRevenueRequest) (*types.QueryRevenueResponse, error) {
	if req == nil || req.RevenueId == "" {
		return nil, status.Error(codes.InvalidArgument, "revenue_id is required")
	}
	r, found, err := q.GetRevenue(sdk.UnwrapSDKContext(ctx), req.RevenueId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "revenue %s", req.RevenueId)
	}
	return &types.QueryRevenueResponse{Revenue: r}, nil
}

func (q queryServer) Performance(ctx context.Context, req *types.QueryPerformanceRequest) (*types.QueryPerformanceResponse, error) {
	if req == nil || req.NodeId == "" {
		return nil, status.Error(codes.InvalidArgument, "node_id is required")
	}
	p, found, err := q.GetPerformance(sdk.UnwrapSDKContext(ctx), req.NodeId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "performance for %s", req.NodeId)
	}
	return &types.QueryPerformanceResponse{Performance: p}, nil
}
