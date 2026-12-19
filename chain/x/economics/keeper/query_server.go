package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/economics/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the economics query server.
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

func (q queryServer) Budget(ctx context.Context, req *types.QueryBudgetRequest) (*types.QueryBudgetResponse, error) {
	if req == nil || req.BudgetId == "" {
		return nil, status.Error(codes.InvalidArgument, "budget_id is required")
	}
	b, found, err := q.GetBudget(sdk.UnwrapSDKContext(ctx), req.BudgetId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "budget %s", req.BudgetId)
	}
	return &types.QueryBudgetResponse{Budget: b}, nil
}

func (q queryServer) Task(ctx context.Context, req *types.QueryTaskRequest) (*types.QueryTaskResponse, error) {
	if req == nil || req.TaskId == "" {
		return nil, status.Error(codes.InvalidArgument, "task_id is required")
	}
	t, found, err := q.GetTask(sdk.UnwrapSDKContext(ctx), req.TaskId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "task %s", req.TaskId)
	}
	return &types.QueryTaskResponse{Task: t}, nil
}

func (q queryServer) Reward(ctx context.Context, req *types.QueryRewardRequest) (*types.QueryRewardResponse, error) {
	if req == nil || req.RewardId == "" {
		return nil, status.Error(codes.InvalidArgument, "reward_id is required")
	}
	r, found, err := q.GetReward(sdk.UnwrapSDKContext(ctx), req.RewardId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "reward %s", req.RewardId)
	}
	return &types.QueryRewardResponse{Reward: r}, nil
}

func (q queryServer) Goodness(ctx context.Context, req *types.QueryGoodnessRequest) (*types.QueryGoodnessResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	g, _, err := q.GetGoodness(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryGoodnessResponse{Goodness: g}, nil
}

func (q queryServer) BadgesByDid(ctx context.Context, req *types.QueryBadgesByDidRequest) (*types.QueryBadgesByDidResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	badges, err := q.GetBadgesByDid(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := clampLimit(req.Limit)
	out := make([]*types.BadgeRecord, 0, len(badges))
	for _, b := range badges {
		if req.StartAfter != "" && b.BadgeId <= req.StartAfter {
			continue
		}
		out = append(out, b)
		if len(out) >= limit {
			break
		}
	}
	return &types.QueryBadgesByDidResponse{Badges: out}, nil
}

func (q queryServer) Reputation(ctx context.Context, req *types.QueryReputationRequest) (*types.QueryReputationResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	r, _, err := q.GetReputation(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryReputationResponse{Reputation: r}, nil
}

func (q queryServer) Eligibility(ctx context.Context, req *types.QueryEligibilityRequest) (*types.QueryEligibilityResponse, error) {
	if req == nil || req.Did == "" || len(req.CriteriaHash) != 32 {
		return nil, status.Error(codes.InvalidArgument, "did and 32-byte criteria_hash are required")
	}
	r, found, err := q.GetEligibility(sdk.UnwrapSDKContext(ctx), req.Did, req.CriteriaHash)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "no eligibility evaluation for %s", req.Did)
	}
	return &types.QueryEligibilityResponse{Eligibility: r}, nil
}

func (q queryServer) ProofsByDid(ctx context.Context, req *types.QueryProofsByDidRequest) (*types.QueryProofsByDidResponse, error) {
	if req == nil || req.Did == "" {
		return nil, status.Error(codes.InvalidArgument, "did is required")
	}
	proofs, err := q.GetProofsByDid(sdk.UnwrapSDKContext(ctx), req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := clampLimit(req.Limit)
	out := make([]*types.ContributionProofRecord, 0, len(proofs))
	for _, p := range proofs {
		if req.StartAfter != "" && p.ProofId <= req.StartAfter {
			continue
		}
		out = append(out, p)
		if len(out) >= limit {
			break
		}
	}
	return &types.QueryProofsByDidResponse{Proofs: out}, nil
}
