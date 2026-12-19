package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/governance/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the governance query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

const (
	defaultVotesLimit = 50
	maxVotesLimit     = 200
)

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.GetParams(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: params}, nil
}

func (q queryServer) Body(ctx context.Context, req *types.QueryBodyRequest) (*types.QueryBodyResponse, error) {
	if req == nil || req.BodyId == "" {
		return nil, status.Error(codes.InvalidArgument, "body_id is required")
	}
	b, found, err := q.GetBody(sdk.UnwrapSDKContext(ctx), req.BodyId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "body %s", req.BodyId)
	}
	return &types.QueryBodyResponse{Body: b}, nil
}

func (q queryServer) Member(ctx context.Context, req *types.QueryMemberRequest) (*types.QueryMemberResponse, error) {
	if req == nil || req.Did == "" || req.BodyId == "" {
		return nil, status.Error(codes.InvalidArgument, "did and body_id are required")
	}
	m, found, err := q.GetMember(sdk.UnwrapSDKContext(ctx), req.BodyId, req.Did)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Error(codes.NotFound, "member not found")
	}
	return &types.QueryMemberResponse{Member: m}, nil
}

func (q queryServer) Proposal(ctx context.Context, req *types.QueryProposalRequest) (*types.QueryProposalResponse, error) {
	if req == nil || req.ProposalId == "" {
		return nil, status.Error(codes.InvalidArgument, "proposal_id is required")
	}
	p, found, err := q.GetProposal(sdk.UnwrapSDKContext(ctx), req.ProposalId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "proposal %s", req.ProposalId)
	}
	return &types.QueryProposalResponse{Proposal: p}, nil
}

func (q queryServer) Votes(ctx context.Context, req *types.QueryVotesRequest) (*types.QueryVotesResponse, error) {
	if req == nil || req.ProposalId == "" {
		return nil, status.Error(codes.InvalidArgument, "proposal_id is required")
	}
	votes, err := q.GetVotes(sdk.UnwrapSDKContext(ctx), req.ProposalId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := defaultVotesLimit
	if req.Limit > 0 {
		limit = int(req.Limit)
	}
	if limit > maxVotesLimit {
		limit = maxVotesLimit
	}
	out := make([]*types.VoteRecord, 0, len(votes))
	for _, v := range votes {
		if req.StartAfter != "" && v.MemberDid <= req.StartAfter {
			continue
		}
		out = append(out, v)
		if len(out) >= limit {
			break
		}
	}
	return &types.QueryVotesResponse{Votes: out}, nil
}
