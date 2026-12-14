package keeper

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	authoritytypes "github.com/pokd/pokd/chain/x/authority/types"

	"github.com/pokd/pokd/chain/x/governance/types"
)

// ActionPayload is the JSON payload executed after a proposal passes.
// Fields are hex where bytes are required.
type ActionPayload struct {
	OperatorID         string `json:"operator_id"`
	ConsensusPubkey    string `json:"consensus_pubkey_hex,omitempty"`
	NewConsensusPubkey string `json:"new_consensus_pubkey_hex,omitempty"`
	Power              int64  `json:"power,omitempty"`
	Moniker            string `json:"moniker,omitempty"`
	MetadataHash       string `json:"metadata_hash,omitempty"`
}

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the governance message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) CreateBody(ctx context.Context, msg *types.MsgCreateBody) (*types.MsgCreateBodyResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	record := &types.BodyRecord{
		BodyId:       msg.BodyId,
		Name:         msg.Name,
		Mandate:      msg.Mandate,
		QuorumBps:    msg.QuorumBps,
		ThresholdBps: msg.ThresholdBps,
		Status:       types.BodyActive,
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if _, found, err := m.GetBody(ctxSDK, record.BodyId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", record.BodyId)
	}
	return &types.MsgCreateBodyResponse{}, m.setBody(ctxSDK, record)
}

func (m msgServer) AddMember(ctx context.Context, msg *types.MsgAddMember) (*types.MsgAddMemberResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if _, found, err := m.GetBody(ctxSDK, msg.BodyId); err != nil {
		return nil, err
	} else if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "body %s", msg.BodyId)
	}
	if _, err := sdk.AccAddressFromBech32(msg.ControllerAddress); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if len(msg.ConflictDisclosureHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "conflict disclosure hash must be 32 bytes")
	}
	if _, found, err := m.GetMember(ctxSDK, msg.BodyId, msg.Did); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "member already exists")
	}
	record := &types.MemberRecord{
		Did:                    msg.Did,
		BodyId:                 msg.BodyId,
		ControllerAddress:      msg.ControllerAddress,
		Status:                 types.MemberActive,
		ConflictDisclosureHash: msg.ConflictDisclosureHash,
	}
	return &types.MsgAddMemberResponse{}, m.setMember(ctxSDK, record)
}

func (m msgServer) UpdateMemberStatus(ctx context.Context, msg *types.MsgUpdateMemberStatus) (*types.MsgUpdateMemberStatusResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	switch msg.Status {
	case types.MemberActive, types.MemberSuspended, types.MemberRemoved:
	default:
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid member status")
	}
	member, found, err := m.GetMember(ctxSDK, msg.BodyId, msg.Did)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrNotFound, "member")
	}
	member.Status = msg.Status
	return &types.MsgUpdateMemberStatusResponse{}, m.setMember(ctxSDK, member)
}

func (m msgServer) SubmitProposal(ctx context.Context, msg *types.MsgSubmitProposal) (*types.MsgSubmitProposalResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	body, found, err := m.GetBody(ctxSDK, msg.BodyId)
	if err != nil {
		return nil, err
	}
	if !found || body.Status != types.BodyActive {
		return nil, errorsmod.Wrap(types.ErrNotFound, "body is not active")
	}
	member, found, err := m.findMemberByController(ctxSDK, msg.BodyId, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer is not a body member")
	}
	if !types.ValidActionType(msg.ActionType) {
		return nil, errorsmod.Wrap(types.ErrInvalid, "unknown action type")
	}
	if len(msg.TitleHash) != 32 || len(msg.DescriptionHash) != 32 || len(msg.ConflictDisclosureHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "title, description and disclosure hashes are required")
	}
	if _, found, err := m.GetProposal(ctxSDK, msg.ProposalId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.ProposalId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	height := ctxSDK.BlockHeight()
	record := &types.ProposalRecord{
		ProposalId:             msg.ProposalId,
		BodyId:                 msg.BodyId,
		Kind:                   msg.Kind,
		TitleHash:              msg.TitleHash,
		DescriptionHash:        msg.DescriptionHash,
		ActionType:             msg.ActionType,
		ActionPayload:          msg.ActionPayload,
		ProposerDid:            member.Did,
		ConflictDisclosureHash: msg.ConflictDisclosureHash,
		CreatedHeight:          height,
		VotingEndHeight:        height + params.VotingPeriodBlocks,
		ExecuteAfterHeight:     height + params.VotingPeriodBlocks + params.TimelockBlocks,
		Status:                 types.ProposalVoting,
	}
	if err := m.setProposal(ctxSDK, record); err != nil {
		return nil, err
	}
	// Audit F-12: freeze the eligible voter set at creation.
	if err := m.snapshotEligible(ctxSDK, record.ProposalId, record.BodyId); err != nil {
		return nil, err
	}
	emit(ctxSDK, "proposal_submitted",
		sdk.NewAttribute("proposal_id", record.ProposalId),
		sdk.NewAttribute("body_id", record.BodyId),
		sdk.NewAttribute("proposer", member.Did),
	)
	return &types.MsgSubmitProposalResponse{}, nil
}

func (m msgServer) Vote(ctx context.Context, msg *types.MsgVote) (*types.MsgVoteResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	proposal, found, err := m.GetProposal(ctxSDK, msg.ProposalId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ProposalId)
	}
	if proposal.Status != types.ProposalVoting {
		return nil, errorsmod.Wrapf(types.ErrState, "proposal is %s", proposal.Status)
	}
	if ctxSDK.BlockHeight() > proposal.VotingEndHeight {
		return nil, errorsmod.Wrap(types.ErrState, "voting period ended")
	}
	switch msg.Vote {
	case types.VoteYes, types.VoteNo, types.VoteAbstain:
	default:
		return nil, errorsmod.Wrap(types.ErrInvalid, "vote must be yes, no or abstain")
	}
	member, found, err := m.findMemberByController(ctxSDK, proposal.BodyId, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer is not a body member")
	}
	// Audit F-12: only snapshot-eligible members may vote on this proposal.
	if eligible, ok, err := m.eligibleSet(ctxSDK, proposal.ProposalId); err != nil {
		return nil, err
	} else if ok && !eligible[member.Did] {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer is not in the proposal's eligible voter snapshot")
	}
	if _, found, err := m.getVote(ctxSDK, proposal.ProposalId, member.Did); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "member already voted")
	}
	vote := &types.VoteRecord{
		ProposalId: msg.ProposalId,
		MemberDid:  member.Did,
		Vote:       msg.Vote,
		ReasonHash: msg.ReasonHash,
		Height:     ctxSDK.BlockHeight(),
	}
	if err := m.setVote(ctxSDK, vote); err != nil {
		return nil, err
	}
	proposal, err = m.refreshTally(ctxSDK, proposal)
	if err != nil {
		return nil, err
	}
	return &types.MsgVoteResponse{}, m.setProposal(ctxSDK, proposal)
}

func (m msgServer) ExecuteProposal(ctx context.Context, msg *types.MsgExecuteProposal) (*types.MsgExecuteProposalResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	proposal, found, err := m.GetProposal(ctxSDK, msg.ProposalId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ProposalId)
	}
	if proposal.Status != types.ProposalPassed {
		return nil, errorsmod.Wrapf(types.ErrState, "proposal is %s", proposal.Status)
	}
	if ctxSDK.BlockHeight() < proposal.ExecuteAfterHeight {
		return nil, errorsmod.Wrap(types.ErrTimelock, "timelock has not elapsed")
	}
	if err := m.executeAction(ctxSDK, proposal); err != nil {
		return nil, err
	}
	proposal.Status = types.ProposalExecuted
	proposal.ExecutedHeight = ctxSDK.BlockHeight()
	if err := m.setProposal(ctxSDK, proposal); err != nil {
		return nil, err
	}
	emit(ctxSDK, "proposal_executed", sdk.NewAttribute("proposal_id", proposal.ProposalId))
	return &types.MsgExecuteProposalResponse{}, nil
}

func (m msgServer) EmergencySuspend(ctx context.Context, msg *types.MsgEmergencySuspend) (*types.MsgEmergencySuspendResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	member, found, err := m.findMemberByController(ctxSDK, types.SecurityBodyID, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only security committee members may use emergency powers")
	}
	if !types.ValidActionType(msg.ActionType) || msg.ActionType == types.ActionNone {
		return nil, errorsmod.Wrap(types.ErrInvalid, "emergency requires an executable action")
	}
	// Audit F-06: emergency powers are break-glass *suspension* only. A single
	// security member (1-of-n trust, handled by oversight ratification) may
	// remove a validator or reduce its power, but may never add a validator
	// or rotate a consensus key — those require full governance. This bounds
	// the blast radius of one compromised security-member key: it can halt a
	// validator (liveness), but cannot seize consensus with its own key.
	switch msg.ActionType {
	case types.ActionAuthorityAddValidator, types.ActionAuthorityRotateKey:
		return nil, errorsmod.Wrap(types.ErrInvalid, "emergency powers cannot add validators or rotate consensus keys; use full governance")
	case types.ActionAuthorityUpdatePower:
		var payload ActionPayload
		if err := json.Unmarshal(msg.ActionPayload, &payload); err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalid, "invalid action payload: "+err.Error())
		}
		current, found, err := m.authority.GetValidator(ctxSDK, payload.OperatorID)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errorsmod.Wrapf(types.ErrNotFound, "operator %s", payload.OperatorID)
		}
		if payload.Power <= 0 || payload.Power >= current.Power {
			return nil, errorsmod.Wrap(types.ErrInvalid, "emergency power update must strictly decrease validator power")
		}
	}
	if len(msg.ReasonHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "reason hash must be 32 bytes")
	}
	if _, found, err := m.GetProposal(ctxSDK, msg.ProposalId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.ProposalId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	proposal := &types.ProposalRecord{
		ProposalId:             msg.ProposalId,
		BodyId:                 types.SecurityBodyID,
		Kind:                   "emergency",
		ActionType:             msg.ActionType,
		ActionPayload:          msg.ActionPayload,
		ProposerDid:            member.Did,
		ConflictDisclosureHash: msg.ReasonHash,
		CreatedHeight:          ctxSDK.BlockHeight(),
		Status:                 types.ProposalEmergencyActive,
		EmergencyExpiresHeight: ctxSDK.BlockHeight() + params.EmergencyDurationBlocks,
	}
	if err := m.executeAction(ctxSDK, proposal); err != nil {
		return nil, err
	}
	if err := m.setProposal(ctxSDK, proposal); err != nil {
		return nil, err
	}
	emit(ctxSDK, "emergency_action_executed",
		sdk.NewAttribute("proposal_id", proposal.ProposalId),
		sdk.NewAttribute("proposer", member.Did),
		sdk.NewAttribute("expires_at_height", fmt.Sprintf("%d", proposal.EmergencyExpiresHeight)),
	)
	return &types.MsgEmergencySuspendResponse{}, nil
}

func (m msgServer) RatifyEmergency(ctx context.Context, msg *types.MsgRatifyEmergency) (*types.MsgRatifyEmergencyResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	proposal, found, err := m.GetProposal(ctxSDK, msg.ProposalId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ProposalId)
	}
	member, found, err := m.findMemberByController(ctxSDK, types.OversightBodyID, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only oversight members may ratify emergencies")
	}
	_ = member
	if proposal.Status != types.ProposalEmergencyActive {
		return nil, errorsmod.Wrapf(types.ErrState, "proposal is %s", proposal.Status)
	}
	if msg.Ratified {
		proposal.Status = types.ProposalEmergencyRatified
	} else {
		proposal.Status = types.ProposalEmergencyExpired
	}
	return &types.MsgRatifyEmergencyResponse{}, m.setProposal(ctxSDK, proposal)
}

// EndBlock tallies finished votes and expires stale emergencies.
func (m msgServer) EndBlock(ctx context.Context) error {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	// Audit F-12: only open proposals are indexed; finalized history is
	// never rescanned.
	proposals, err := m.GetActiveProposals(ctxSDK)
	if err != nil {
		return err
	}
	for _, proposal := range proposals {
		switch proposal.Status {
		case types.ProposalVoting:
			if ctxSDK.BlockHeight() > proposal.VotingEndHeight {
				updated, err := m.refreshTally(ctxSDK, proposal)
				if err != nil {
					return err
				}
				passed, err := m.passed(ctxSDK, updated)
				if err != nil {
					return err
				}
				if passed {
					updated.Status = types.ProposalPassed
				} else {
					updated.Status = types.ProposalRejected
				}
				if err := m.setProposal(ctxSDK, updated); err != nil {
					return err
				}
			}
		case types.ProposalEmergencyActive:
			if ctxSDK.BlockHeight() > proposal.EmergencyExpiresHeight {
				proposal.Status = types.ProposalEmergencyExpired
				if err := m.setProposal(ctxSDK, proposal); err != nil {
					return err
				}
				emit(ctxSDK, "emergency_expired", sdk.NewAttribute("proposal_id", proposal.ProposalId))
			}
		}
	}
	return nil
}

// --- helpers ---

func (m msgServer) checkAuthority(ctx sdk.Context, signer string) error {
	params, err := m.GetParams(ctx)
	if err != nil {
		return err
	}
	if signer != params.Authority {
		return errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	return nil
}

func (m msgServer) findMemberByController(ctx sdk.Context, bodyID, signer string) (*types.MemberRecord, bool, error) {
	members, err := m.GetActiveMembers(ctx, bodyID)
	if err != nil {
		return nil, false, err
	}
	for _, member := range members {
		if member.ControllerAddress == signer {
			return member, true, nil
		}
	}
	return nil, false, nil
}

func (m msgServer) getVote(ctx sdk.Context, proposalID, did string) (*types.VoteRecord, bool, error) {
	v := &types.VoteRecord{}
	found, err := m.get(ctx, types.VoteKey(proposalID, did), v)
	return v, found, err
}

func (m msgServer) refreshTally(ctx sdk.Context, proposal *types.ProposalRecord) (*types.ProposalRecord, error) {
	votes, err := m.GetVotes(ctx, proposal.ProposalId)
	if err != nil {
		return nil, err
	}
	// Audit F-12: count only snapshot-eligible voters (when a snapshot
	// exists); votes by since-removed members still count if they were
	// eligible at creation — the roster is frozen per proposal.
	eligible, hasSnapshot, err := m.eligibleSet(ctx, proposal.ProposalId)
	if err != nil {
		return nil, err
	}
	proposal.YesCount, proposal.NoCount, proposal.AbstainCount = 0, 0, 0
	for _, v := range votes {
		if hasSnapshot && !eligible[v.MemberDid] {
			continue
		}
		switch v.Vote {
		case types.VoteYes:
			proposal.YesCount++
		case types.VoteNo:
			proposal.NoCount++
		case types.VoteAbstain:
			proposal.AbstainCount++
		}
	}
	return proposal, nil
}

func (m msgServer) passed(ctx sdk.Context, proposal *types.ProposalRecord) (bool, error) {
	body, found, err := m.GetBody(ctx, proposal.BodyId)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}
	// Audit F-12: quorum denominator is the snapshot roster size when a
	// snapshot exists, not today's roster.
	var total uint64
	if eligible, ok, err := m.eligibleSet(ctx, proposal.ProposalId); err != nil {
		return false, err
	} else if ok {
		total = uint64(len(eligible))
	} else {
		members, err := m.GetActiveMembers(ctx, proposal.BodyId)
		if err != nil {
			return false, err
		}
		total = uint64(len(members))
	}
	if total == 0 {
		return false, nil
	}
	participated := proposal.YesCount + proposal.NoCount + proposal.AbstainCount
	if participated*10000 < total*uint64(body.QuorumBps) {
		return false, nil
	}
	decided := proposal.YesCount + proposal.NoCount
	if decided == 0 {
		return false, nil
	}
	return proposal.YesCount*10000 >= decided*uint64(body.ThresholdBps), nil
}

func (m msgServer) executeAction(ctx sdk.Context, proposal *types.ProposalRecord) error {
	if proposal.ActionType == types.ActionNone {
		return nil
	}
	var payload ActionPayload
	if len(proposal.ActionPayload) > 0 {
		if err := json.Unmarshal(proposal.ActionPayload, &payload); err != nil {
			return errorsmod.Wrap(types.ErrInvalid, "invalid action payload: "+err.Error())
		}
	}
	authorityParams, err := m.authority.GetParams(ctx)
	if err != nil {
		return err
	}
	authorityAddr := authorityParams.Authority

	switch proposal.ActionType {
	case types.ActionAuthorityAddValidator:
		pubkey, err := hex.DecodeString(payload.ConsensusPubkey)
		if err != nil {
			return errorsmod.Wrap(types.ErrInvalid, err.Error())
		}
		return m.authority.AddValidator(ctx, &authoritytypes.MsgAddValidator{
			Authority:       authorityAddr,
			OperatorId:      payload.OperatorID,
			ConsensusPubkey: pubkey,
			Power:           payload.Power,
			Moniker:         payload.Moniker,
			MetadataHash:    payload.MetadataHash,
		})
	case types.ActionAuthorityRemoveValidator:
		return m.authority.RemoveValidator(ctx, &authoritytypes.MsgRemoveValidator{
			Authority:  authorityAddr,
			OperatorId: payload.OperatorID,
		})
	case types.ActionAuthorityUpdatePower:
		return m.authority.UpdateValidatorPower(ctx, &authoritytypes.MsgUpdateValidatorPower{
			Authority:  authorityAddr,
			OperatorId: payload.OperatorID,
			Power:      payload.Power,
		})
	case types.ActionAuthorityRotateKey:
		pubkey, err := hex.DecodeString(payload.NewConsensusPubkey)
		if err != nil {
			return errorsmod.Wrap(types.ErrInvalid, err.Error())
		}
		return m.authority.RotateConsensusKey(ctx, &authoritytypes.MsgRotateConsensusKey{
			Authority:          authorityAddr,
			OperatorId:         payload.OperatorID,
			NewConsensusPubkey: pubkey,
		})
	default:
		return errorsmod.Wrap(types.ErrInvalid, "unknown action type")
	}
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
