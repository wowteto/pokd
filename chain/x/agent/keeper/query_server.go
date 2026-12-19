package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/agent/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the agent query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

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

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	p, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: p}, nil
}

func (q queryServer) Agent(ctx context.Context, req *types.QueryAgentRequest) (*types.QueryAgentResponse, error) {
	if req == nil || req.AgentDid == "" {
		return nil, status.Error(codes.InvalidArgument, "agent_did is required")
	}
	a, found, err := q.GetAgent(sdk.UnwrapSDKContext(ctx), req.AgentDid)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "agent %s", req.AgentDid)
	}
	return &types.QueryAgentResponse{Agent: a}, nil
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

func (q queryServer) AuditByAgent(ctx context.Context, req *types.QueryAuditByAgentRequest) (*types.QueryAuditByAgentResponse, error) {
	if req == nil || req.AgentDid == "" {
		return nil, status.Error(codes.InvalidArgument, "agent_did is required")
	}
	audit, err := q.GetAuditByAgent(sdk.UnwrapSDKContext(ctx), req.AgentDid)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := normalizePageLimit(req.Limit)
	if req.StartAfter != "" {
		idx := -1
		for i, a := range audit {
			if a.ActionId == req.StartAfter {
				idx = i + 1
				break
			}
		}
		if idx < 0 {
			audit = nil
		} else {
			audit = audit[idx:]
		}
	}
	if len(audit) > limit {
		audit = audit[:limit]
	}
	return &types.QueryAuditByAgentResponse{Audit: audit}, nil
}

func (q queryServer) ApprovalsByDelegation(ctx context.Context, req *types.QueryApprovalsByDelegationRequest) (*types.QueryApprovalsByDelegationResponse, error) {
	if req == nil || req.DelegationId == "" {
		return nil, status.Error(codes.InvalidArgument, "delegation_id is required")
	}
	approvals, err := q.GetApprovalsByDelegation(sdk.UnwrapSDKContext(ctx), req.DelegationId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := normalizePageLimit(req.Limit)
	if req.StartAfter != "" {
		idx := -1
		for i, a := range approvals {
			if a.ApprovalId == req.StartAfter {
				idx = i + 1
				break
			}
		}
		if idx < 0 {
			approvals = nil
		} else {
			approvals = approvals[idx:]
		}
	}
	if len(approvals) > limit {
		approvals = approvals[:limit]
	}
	return &types.QueryApprovalsByDelegationResponse{Approvals: approvals}, nil
}
