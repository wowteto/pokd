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

var _ types.QueryServer = (*queryServer)(nil)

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
	return &types.QueryApprovalsByDelegationResponse{Approvals: approvals}, nil
}
