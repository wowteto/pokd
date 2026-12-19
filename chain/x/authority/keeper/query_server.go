package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/authority/types"
)

const (
	defaultQueryLimit = 50
	maxQueryLimit     = 200
)

type queryServer struct {
	Keeper
}

// NewQueryServer returns the authority query server.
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

func (q queryServer) Validator(ctx context.Context, req *types.QueryValidatorRequest) (*types.QueryValidatorResponse, error) {
	if req == nil || req.OperatorId == "" {
		return nil, status.Error(codes.InvalidArgument, "operator_id is required")
	}
	v, found, err := q.GetValidator(sdk.UnwrapSDKContext(ctx), req.OperatorId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "validator %s", req.OperatorId)
	}
	return &types.QueryValidatorResponse{Validator: v}, nil
}

func (q queryServer) Validators(ctx context.Context, req *types.QueryValidatorsRequest) (*types.QueryValidatorsResponse, error) {
	all, err := q.GetAllValidators(sdk.UnwrapSDKContext(ctx))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	limit := defaultQueryLimit
	startAfter := ""
	if req != nil {
		if req.Limit > 0 {
			limit = int(req.Limit)
		}
		if limit > maxQueryLimit {
			limit = maxQueryLimit
		}
		startAfter = req.StartAfter
	}
	out := make([]*types.ValidatorRecord, 0, len(all))
	for _, v := range all {
		if startAfter != "" && v.OperatorId <= startAfter {
			continue
		}
		out = append(out, v)
		if len(out) >= limit {
			break
		}
	}
	return &types.QueryValidatorsResponse{Validators: out}, nil
}

func (q queryServer) EquivocationEvidence(ctx context.Context, req *types.QueryEquivocationEvidenceRequest) (*types.QueryEquivocationEvidenceResponse, error) {
	if req == nil || req.EvidenceId == "" {
		return nil, status.Error(codes.InvalidArgument, "evidence_id is required")
	}
	ev, found, err := q.GetEvidence(sdk.UnwrapSDKContext(ctx), req.EvidenceId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !found {
		return nil, status.Errorf(codes.NotFound, "evidence %s", req.EvidenceId)
	}
	return &types.QueryEquivocationEvidenceResponse{Evidence: ev}, nil
}
