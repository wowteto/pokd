package keeper

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/economics/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the economics message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterBudget(ctx context.Context, msg *types.MsgRegisterBudget) (*types.MsgRegisterBudgetResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.HolderDid, msg.Signer); err != nil {
		return nil, err
	}
	record := &types.BudgetRecord{
		BudgetId:            msg.BudgetId,
		HolderDid:           msg.HolderDid,
		FundingSource:       msg.FundingSource,
		FundingEvidenceHash: msg.FundingEvidenceHash,
		Currency:            msg.Currency,
		TotalAmount:         msg.TotalAmount,
		ExpiresAtUnix:       msg.ExpiresAtUnix,
		Status:              types.BudgetActive,
		AuditContactHash:    msg.AuditContactHash,
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if _, found, err := m.GetBudget(ctxSDK, record.BudgetId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", record.BudgetId)
	}
	if err := m.setBudget(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterBudgetResponse{}, nil
}

func (m msgServer) RevokeBudget(ctx context.Context, msg *types.MsgRevokeBudget) (*types.MsgRevokeBudgetResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	budget, found, err := m.GetBudget(ctxSDK, msg.BudgetId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.BudgetId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, budget.HolderDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	budget.Status = types.BudgetRevoked
	return &types.MsgRevokeBudgetResponse{}, m.setBudget(ctxSDK, budget)
}

func (m msgServer) AwardGoodnessPoints(ctx context.Context, msg *types.MsgAwardGoodnessPoints) (*types.MsgAwardGoodnessPointsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if len(msg.ReasonHash) != 32 || msg.Amount == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "reason hash is required and amount must be positive")
	}
	record, _, err := m.GetGoodness(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	record.Did = msg.Did
	if record.Balance > math.MaxInt64-msg.Amount {
		return nil, errorsmod.Wrap(types.ErrInvalid, "goodness balance overflow")
	}
	record.Balance += msg.Amount
	record.UpdatedAt = ctxSDK.BlockTime().Unix()
	record.ReasonHash = msg.ReasonHash
	if err := m.setGoodness(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "goodness_awarded",
		sdk.NewAttribute("did", msg.Did),
		sdk.NewAttribute("amount", fmt.Sprintf("%d", msg.Amount)),
		sdk.NewAttribute("balance", fmt.Sprintf("%d", record.Balance)),
	)
	return &types.MsgAwardGoodnessPointsResponse{}, nil
}

func (m msgServer) SubmitContributionProof(ctx context.Context, msg *types.MsgSubmitContributionProof) (*types.MsgSubmitContributionProofResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.Did, msg.Signer); err != nil {
		return nil, err
	}
	if len(msg.EvidenceHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "evidence hash must be 32 bytes")
	}
	switch msg.Kind {
	case "pomv", "verification", "manual":
	default:
		return nil, errorsmod.Wrap(types.ErrInvalid, "kind must be pomv, verification or manual")
	}
	if msg.Kind != "manual" {
		// Audit F-07: pomv/verification proofs must bind to a real on-chain
		// PoMV record for (task, verifier) whose verifier DID is the claimant.
		// Previously any self-attested hash minted unlimited proofs.
		if msg.TaskId == "" || len(msg.VerifierPubkey) != 32 {
			return nil, errorsmod.Wrap(types.ErrInvalid, "pomv proofs require task_id and 32-byte verifier_pubkey")
		}
		if m.verification == nil {
			return nil, errorsmod.Wrap(types.ErrInvalid, "verification keeper unavailable")
		}
		pomvs, err := m.verification.GetPomv(ctxSDK, msg.TaskId)
		if err != nil {
			return nil, err
		}
		matched := false
		var matchedEpoch uint64
		for _, p := range pomvs {
			if bytes.Equal(p.VerifierPubkey, msg.VerifierPubkey) {
				matched = true
				matchedEpoch = p.Epoch
				break
			}
		}
		if !matched {
			return nil, errorsmod.Wrap(types.ErrNotFound, "no PoMV record for task and verifier pubkey")
		}
		// Audit R3-07: bind epoch to the PoMV record, and one PoMV source
		// mints at most one proof (varying EvidenceHash cannot clone proofs).
		if msg.Epoch != matchedEpoch {
			return nil, errorsmod.Wrap(types.ErrInvalid, "epoch does not match PoMV record epoch")
		}
		if existing, used, err := m.proofSourceUsedBy(ctxSDK, msg.Did, msg.TaskId, msg.VerifierPubkey); err != nil {
			return nil, err
		} else if used {
			return nil, errorsmod.Wrapf(types.ErrDuplicate, "PoMV source already minted proof %s", existing)
		}
		verifier, found, err := m.verification.GetVerifierByPubkey(ctxSDK, msg.VerifierPubkey)
		if err != nil {
			return nil, err
		}
		if !found || verifier.Did != msg.Did {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "verifier DID does not match claimant DID")
		}
	}
	proofID := deriveID("pokd/economics/proof/v1", msg.Did, msg.Kind, msg.EvidenceHash, msg.TaskId, msg.Epoch)
	proof := &types.ContributionProofRecord{
		ProofId:        proofID,
		Did:            msg.Did,
		Kind:           msg.Kind,
		EvidenceHash:   msg.EvidenceHash,
		TaskId:         msg.TaskId,
		Epoch:          msg.Epoch,
		VerifierPubkey: msg.VerifierPubkey,
		CreatedAt:      ctxSDK.BlockTime().Unix(),
	}
	if err := m.setProof(ctxSDK, proof); err != nil {
		return nil, err
	}
	if proof.Kind != "manual" {
		if err := m.markProofSource(ctxSDK, proof); err != nil {
			return nil, err
		}
	}
	return &types.MsgSubmitContributionProofResponse{ProofId: proofID}, nil
}

func (m msgServer) DefineServiceTask(ctx context.Context, msg *types.MsgDefineServiceTask) (*types.MsgDefineServiceTaskResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	budget, found, err := m.GetBudget(ctxSDK, msg.BudgetId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "budget %s", msg.BudgetId)
	}
	if err := m.requireController(ctxSDK, budget.HolderDid, msg.Signer); err != nil {
		return nil, err
	}
	// Audit R3-07: evaluator and contributor must be distinct DIDs.
	if msg.EvaluatorDid == msg.ContributorDid {
		return nil, errorsmod.Wrap(types.ErrInvalid, "evaluator_did must differ from contributor_did")
	}
	if budget.Status != types.BudgetActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "budget is not active")
	}
	if budget.ExpiresAtUnix > 0 && ctxSDK.BlockTime().Unix() > budget.ExpiresAtUnix {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget expired")
	}
	if msg.Currency != budget.Currency {
		return nil, errorsmod.Wrap(types.ErrInvalid, "task currency must match budget currency")
	}
	if msg.RewardAmount <= 0 || msg.RewardAmount > budget.TotalAmount-budget.SpentAmount {
		return nil, errorsmod.Wrap(types.ErrBudget, "reward exceeds remaining budget")
	}
	if len(msg.TitleHash) != 32 || len(msg.AcceptanceHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "title and acceptance hashes must be 32 bytes")
	}
	if _, found, err := m.GetTask(ctxSDK, msg.TaskId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.TaskId)
	}
	task := &types.ServiceTaskRecord{
		TaskId:         msg.TaskId,
		BudgetId:       msg.BudgetId,
		TitleHash:      msg.TitleHash,
		AcceptanceHash: msg.AcceptanceHash,
		RewardAmount:   msg.RewardAmount,
		Currency:       msg.Currency,
		EvaluatorDid:   msg.EvaluatorDid,
		ContributorDid: msg.ContributorDid,
		State:          types.TaskDefined,
		CreatedAt:      ctxSDK.BlockTime().Unix(),
		UpdatedAt:      ctxSDK.BlockTime().Unix(),
	}
	if err := m.setTask(ctxSDK, task); err != nil {
		return nil, err
	}
	return &types.MsgDefineServiceTaskResponse{}, nil
}

func (m msgServer) AcceptServiceTask(ctx context.Context, msg *types.MsgAcceptServiceTask) (*types.MsgAcceptServiceTaskResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, err := m.loadTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if err := m.requireController(ctxSDK, task.ContributorDid, msg.Signer); err != nil {
		return nil, err
	}
	if task.State != types.TaskDefined {
		return nil, errorsmod.Wrapf(types.ErrState, "accept from %s", task.State)
	}
	task.State = types.TaskAccepted
	task.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgAcceptServiceTaskResponse{}, m.setTask(ctxSDK, task)
}

func (m msgServer) CompleteServiceTask(ctx context.Context, msg *types.MsgCompleteServiceTask) (*types.MsgCompleteServiceTaskResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, err := m.loadTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if err := m.requireController(ctxSDK, task.ContributorDid, msg.Signer); err != nil {
		return nil, err
	}
	if task.State != types.TaskAccepted {
		return nil, errorsmod.Wrapf(types.ErrState, "complete from %s", task.State)
	}
	proof, found, err := m.GetProof(ctxSDK, msg.ProofId)
	if err != nil {
		return nil, err
	}
	if !found || proof.Did != task.ContributorDid {
		return nil, errorsmod.Wrap(types.ErrNotFound, "contribution proof not found for contributor")
	}
	// Audit R3-07: self-attested manual proofs cannot complete value-bearing
	// tasks; completion requires a verification-bound (PoMV) proof.
	if proof.Kind == "manual" {
		return nil, errorsmod.Wrap(types.ErrInvalid, "manual proofs cannot complete service tasks")
	}
	// Audit F-07: proofs are single-use — one proof completes one task.
	if consumedBy, used, err := m.proofConsumedBy(ctxSDK, msg.ProofId); err != nil {
		return nil, err
	} else if used {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "proof already consumed by task %s", consumedBy)
	}
	if err := m.markProofConsumed(ctxSDK, msg.ProofId, msg.TaskId); err != nil {
		return nil, err
	}
	task.ProofId = msg.ProofId
	task.State = types.TaskCompleted
	task.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgCompleteServiceTaskResponse{}, m.setTask(ctxSDK, task)
}

func (m msgServer) EvaluateServiceTask(ctx context.Context, msg *types.MsgEvaluateServiceTask) (*types.MsgEvaluateServiceTaskResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, err := m.loadTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if err := m.requireController(ctxSDK, task.EvaluatorDid, msg.Signer); err != nil {
		return nil, err
	}
	// Audit R3-07: the evaluator signer must not also control the contributor
	// DID (no self-approval through a second DID under one key).
	if selfControl, err := m.identity.IsController(ctxSDK, task.ContributorDid, msg.Signer); err != nil {
		return nil, err
	} else if selfControl {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "evaluator signer also controls contributor DID")
	}
	if task.State != types.TaskCompleted {
		return nil, errorsmod.Wrapf(types.ErrState, "evaluate from %s", task.State)
	}
	if msg.Approved {
		task.State = types.TaskApproved
	} else {
		task.State = types.TaskRejected
	}
	task.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgEvaluateServiceTaskResponse{}, m.setTask(ctxSDK, task)
}

func (m msgServer) IssueServiceReward(ctx context.Context, msg *types.MsgIssueServiceReward) (*types.MsgIssueServiceRewardResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, err := m.loadTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if task.State != types.TaskApproved {
		return nil, errorsmod.Wrapf(types.ErrState, "issue reward from %s", task.State)
	}
	budget, found, err := m.GetBudget(ctxSDK, task.BudgetId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "budget %s", task.BudgetId)
	}
	if budget.Status != types.BudgetActive {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget is not active")
	}
	if budget.ExpiresAtUnix > 0 && ctxSDK.BlockTime().Unix() > budget.ExpiresAtUnix {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget expired")
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, budget.HolderDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	if task.RewardAmount > budget.TotalAmount-budget.SpentAmount {
		return nil, errorsmod.Wrap(types.ErrBudget, "reward exceeds remaining budget")
	}
	if _, found, err := m.GetReward(ctxSDK, msg.RewardId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.RewardId)
	}

	budget.SpentAmount += task.RewardAmount
	if budget.SpentAmount == budget.TotalAmount {
		// Keep status active knowledge: remaining is zero; no auto-revoke needed.
	}
	if err := m.setBudget(ctxSDK, budget); err != nil {
		return nil, err
	}

	reward := &types.RewardRecord{
		RewardId:       msg.RewardId,
		TaskId:         task.TaskId,
		BudgetId:       task.BudgetId,
		ContributorDid: task.ContributorDid,
		Amount:         task.RewardAmount,
		Currency:       task.Currency,
		State:          types.RewardPending,
		RightsId:       msg.RightsId,
		CreatedAt:      ctxSDK.BlockTime().Unix(),
	}
	if err := m.setReward(ctxSDK, reward); err != nil {
		return nil, err
	}
	task.State = types.TaskRewarded
	task.RewardId = msg.RewardId
	task.UpdatedAt = ctxSDK.BlockTime().Unix()
	if err := m.setTask(ctxSDK, task); err != nil {
		return nil, err
	}
	emit(ctxSDK, "service_reward_issued",
		sdk.NewAttribute("reward_id", reward.RewardId),
		sdk.NewAttribute("task_id", reward.TaskId),
		sdk.NewAttribute("amount", fmt.Sprintf("%d", reward.Amount)),
		sdk.NewAttribute("currency", reward.Currency),
	)
	return &types.MsgIssueServiceRewardResponse{}, nil
}

func (m msgServer) LinkRewardSettlement(ctx context.Context, msg *types.MsgLinkRewardSettlement) (*types.MsgLinkRewardSettlementResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	reward, found, err := m.GetReward(ctxSDK, msg.RewardId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "reward %s", msg.RewardId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if paused, err := m.settlement.IsPaused(ctxSDK); err != nil {
		return nil, err
	} else if paused {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement module is paused by authority")
	}
	budget, _, err := m.GetBudget(ctxSDK, reward.BudgetId)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, budget.HolderDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	settlement, found, err := m.settlement.GetSettlement(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "settlement %s", msg.SettlementId)
	}
	if settlement.RewardId != reward.RewardId {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement does not reference this reward")
	}
	// Audit F-13a: bind amount and currency — a nominal 1-unit settlement
	// referencing the reward must not be linkable to a large reward.
	if settlement.Amount != reward.Amount || settlement.Currency != reward.Currency {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement amount/currency do not match reward")
	}
	// Audit R3-04/R3-05: only a pending reward may be linked (no re-linking a
	// settled/failed reward or swapping its settlement), and the payer must
	// be the budget holder (payer_ref convention: the payer DID).
	if reward.State != types.RewardPending {
		return nil, errorsmod.Wrapf(types.ErrState, "reward is %s, not settlement_pending", reward.State)
	}
	if reward.SettlementId != "" && reward.SettlementId != msg.SettlementId {
		return nil, errorsmod.Wrap(types.ErrState, "reward already linked to a different settlement")
	}
	if ok, err := m.identity.MatchesPartyRef(ctxSDK, budget.HolderDid, settlement.PayerRef); err != nil {
		return nil, err
	} else if !ok {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement payer_ref does not match budget holder")
	}
	if ok, err := m.identity.MatchesPartyRef(ctxSDK, reward.ContributorDid, settlement.PayeeRef); err != nil {
		return nil, err
	} else if !ok {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement payee_ref does not match reward contributor")
	}
	// Global single-consumption: this settlement can discharge this reward only.
	if err := m.settlement.ConsumeSettlement(ctxSDK, msg.SettlementId, "economics:reward:"+msg.RewardId); err != nil {
		return nil, err
	}
	reward.SettlementId = msg.SettlementId
	return &types.MsgLinkRewardSettlementResponse{}, m.setReward(ctxSDK, reward)
}

func (m msgServer) MarkRewardSettled(ctx context.Context, msg *types.MsgMarkRewardSettled) (*types.MsgMarkRewardSettledResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if paused, err := m.settlement.IsPaused(ctxSDK); err != nil {
		return nil, err
	} else if paused {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement module is paused by authority")
	}
	reward, found, err := m.GetReward(ctxSDK, msg.RewardId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "reward %s", msg.RewardId)
	}
	if reward.SettlementId == "" {
		return nil, errorsmod.Wrap(types.ErrUnsettled, "no linked settlement")
	}
	settlement, found, err := m.settlement.GetSettlement(ctxSDK, reward.SettlementId)
	if err != nil {
		return nil, err
	}
	if !found || settlement.Status != settlementtypes.SettlementSettled {
		return nil, errorsmod.Wrap(types.ErrUnsettled, "provider has not confirmed settlement")
	}
	reward.State = types.RewardSettled
	return &types.MsgMarkRewardSettledResponse{}, m.setReward(ctxSDK, reward)
}

func (m msgServer) AwardBadge(ctx context.Context, msg *types.MsgAwardBadge) (*types.MsgAwardBadgeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if !types.BadgeTypes[msg.BadgeType] {
		return nil, errorsmod.Wrap(types.ErrInvalid, "unknown badge type")
	}
	if msg.BadgeId == "" || len(msg.CriteriaHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "badge_id and criteria_hash are required")
	}
	// Badges recognize verifiable work: the subject must have non-manual
	// (verification-bound) contribution proofs (audit R3-07).
	proofs, err := m.GetProofsByDid(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	if countVerifiedProofs(proofs) == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "subject has no verified contribution proofs")
	}
	if _, found, err := m.GetBadge(ctxSDK, msg.BadgeId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.BadgeId)
	}
	record := &types.BadgeRecord{
		BadgeId:      msg.BadgeId,
		Did:          msg.Did,
		BadgeType:    msg.BadgeType,
		CriteriaHash: msg.CriteriaHash,
		Status:       types.BadgeActive,
		AwardedAt:    ctxSDK.BlockTime().Unix(),
		AwardedBy:    msg.Signer,
	}
	if err := m.setBadge(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "badge_awarded",
		sdk.NewAttribute("badge_id", record.BadgeId),
		sdk.NewAttribute("did", record.Did),
		sdk.NewAttribute("badge_type", record.BadgeType),
	)
	return &types.MsgAwardBadgeResponse{}, nil
}

func (m msgServer) RevokeBadge(ctx context.Context, msg *types.MsgRevokeBadge) (*types.MsgRevokeBadgeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	badge, found, err := m.GetBadge(ctxSDK, msg.BadgeId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.BadgeId)
	}
	badge.Status = types.BadgeRevoked
	return &types.MsgRevokeBadgeResponse{}, m.setBadge(ctxSDK, badge)
}

func (m msgServer) UpdateReputation(ctx context.Context, msg *types.MsgUpdateReputation) (*types.MsgUpdateReputationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if len(msg.EvidenceHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "evidence hash must be 32 bytes")
	}
	proofs, err := m.GetProofsByDid(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	record := &types.ReputationRecord{
		Did:          msg.Did,
		EarnedPoints: msg.EarnedPoints,
		InvalidCount: msg.InvalidCount,
		ProofsCount:  countVerifiedProofs(proofs),
		EvidenceHash: msg.EvidenceHash,
		UpdatedAt:    ctxSDK.BlockTime().Unix(),
	}
	if err := m.setReputation(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgUpdateReputationResponse{}, nil
}

func (m msgServer) EvaluateEligibility(ctx context.Context, msg *types.MsgEvaluateEligibility) (*types.MsgEvaluateEligibilityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if len(msg.CriteriaHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "criteria hash must be 32 bytes")
	}
	proofs, err := m.GetProofsByDid(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	verifiedCount := countVerifiedProofs(proofs)
	record := &types.EligibilityRecord{
		Did:          msg.Did,
		CriteriaHash: msg.CriteriaHash,
		MinProofs:    msg.MinProofs,
		ProofsCount:  verifiedCount,
		Eligible:     verifiedCount >= msg.MinProofs,
		EvaluatedAt:  ctxSDK.BlockTime().Unix(),
	}
	if err := m.setEligibility(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgEvaluateEligibilityResponse{Eligible: record.Eligible, ProofsCount: record.ProofsCount}, nil
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if msg.Params == nil || msg.Params.Authority != params.Authority {
		return nil, errorsmod.Wrap(types.ErrInvalid, "params.authority must equal current authority; use RotateAuthority")
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if err := m.setParams(ctxSDK, msg.Params); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority || msg.NewAuthority == msg.Signer {
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid new_authority confirmation")
	}
	next := &types.Params{Authority: msg.NewAuthority}
	if err := next.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if err := m.setParams(ctxSDK, next); err != nil {
		return nil, err
	}
	emit(ctxSDK, "economics_authority_rotated",
		sdk.NewAttribute("old_authority", msg.Signer),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	)
	return &types.MsgRotateAuthorityResponse{}, nil
}

// --- helpers ---

func (m msgServer) loadTask(ctx sdk.Context, taskID string) (*types.ServiceTaskRecord, error) {
	task, found, err := m.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "task %s", taskID)
	}
	return task, nil
}

func (m msgServer) requireController(ctx sdk.Context, did, signer string) error {
	ok, err := m.identity.IsController(ctx, did, signer)
	if err != nil {
		return err
	}
	if !ok {
		return errorsmod.Wrapf(types.ErrUnauthorized, "%s does not control %s", signer, did)
	}
	return nil
}

// countVerifiedProofs counts verification-bound (non-manual) proofs.
// Manual proofs are self-attested records and must not unlock badges,
// eligibility, or task completion (audit R3-07).
func countVerifiedProofs(proofs []*types.ContributionProofRecord) uint64 {
	var n uint64
	for _, p := range proofs {
		if p.Kind != "manual" {
			n++
		}
	}
	return n
}

func deriveID(domain string, parts ...any) string {
	h := sha256.New()
	h.Write([]byte(domain))
	for _, p := range parts {
		switch v := p.(type) {
		case string:
			h.Write([]byte(v))
		case []byte:
			h.Write(v)
		case uint64:
			var b [8]byte
			binary.BigEndian.PutUint64(b[:], v)
			h.Write(b[:])
		}
		h.Write([]byte{0x00})
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
