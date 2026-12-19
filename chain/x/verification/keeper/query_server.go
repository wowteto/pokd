package keeper

import (
	"context"
	"encoding/hex"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/verification/types"
)

const (
	defaultPageLimit = 100
	maxPageLimit     = 500
)

func normalizePageLimit(limit uint32) int {
	if limit == 0 {
		return defaultPageLimit
	}
	if int(limit) > maxPageLimit {
		return maxPageLimit
	}
	return int(limit)
}

type queryServer struct {
	Keeper
}

// NewQueryServer returns the verification query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	p, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: p}, nil
}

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
	limit := normalizePageLimit(req.Limit)
	startIdx := 0
	if req.StartAfter != "" {
		for i, a := range atts {
			if hex.EncodeToString(a.VerifierPubkey) == req.StartAfter || string(a.VerifierPubkey) == req.StartAfter {
				startIdx = i + 1
				break
			}
		}
		if startIdx == 0 {
			atts = nil
		} else {
			atts = atts[startIdx:]
		}
	}
	if len(atts) > limit {
		atts = atts[:limit]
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
	limit := normalizePageLimit(req.Limit)
	startIdx := 0
	if req.StartAfter != "" {
		for i, r := range records {
			if hex.EncodeToString(r.VerifierPubkey) == req.StartAfter || string(r.VerifierPubkey) == req.StartAfter {
				startIdx = i + 1
				break
			}
		}
		if startIdx == 0 {
			records = nil
		} else {
			records = records[startIdx:]
		}
	}
	if len(records) > limit {
		records = records[:limit]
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
