package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/verification/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the verification query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Task(ctx context.Context, req *types.QueryTaskRequest) (*types.QueryTaskResponse, error) {
	if req == nil || req.TaskId == "" {
		return nil, status.Error(codes.InvalidArgument, "task_id is required")
	}
	task, found, err := q.GetTask(sdk.UnwrapSDKContext(ctx), req.TaskId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "task %s", req.TaskId)
	}
	return &types.QueryTaskResponse{Task: task}, nil
}

func (q queryServer) Attestations(ctx context.Context, req *types.QueryAttestationsRequest) (*types.QueryAttestationsResponse, error) {
	if req == nil || req.TaskId == "" {
		return nil, status.Error(codes.InvalidArgument, "task_id is required")
	}
	atts, err := q.GetAttestations(sdk.UnwrapSDKContext(ctx), req.TaskId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryAttestationsResponse{Attestations: atts}, nil
}

func (q queryServer) Verifier(ctx context.Context, req *types.QueryVerifierRequest) (*types.QueryVerifierResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	v, found, err := q.GetVerifier(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "verifier %s", req.Did)
	}
	return &types.QueryVerifierResponse{Verifier: v}, nil
}

func (q queryServer) Pomv(ctx context.Context, req *types.QueryPomvRequest) (*types.QueryPomvResponse, error) {
	if req == nil || req.TaskId == "" {
		return nil, status.Error(codes.InvalidArgument, "task_id is required")
	}
	records, err := q.GetPomv(sdk.UnwrapSDKContext(ctx), req.TaskId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryPomvResponse{Records: records}, nil
}

func (q queryServer) Dispute(ctx context.Context, req *types.QueryDisputeRequest) (*types.QueryDisputeResponse, error) {
	if req == nil || req.DisputeId == "" {
		return nil, status.Error(codes.InvalidArgument, "dispute_id is required")
	}
	d, found, err := q.GetDispute(sdk.UnwrapSDKContext(ctx), req.DisputeId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "dispute %s", req.DisputeId)
	}
	return &types.QueryDisputeResponse{Dispute: d}, nil
}
