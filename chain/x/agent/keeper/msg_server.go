package keeper

import (
	"context"
	"math"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/agent/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the agent message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterAgent(ctx context.Context, msg *types.MsgRegisterAgent) (*types.MsgRegisterAgentResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if len(msg.AgentDid) < 8 || len(msg.AgentDid) > 128 || msg.AgentDid[:4] != "did:" || len(msg.PrincipalDid) < 8 || len(msg.PrincipalDid) > 128 || msg.PrincipalDid[:4] != "did:" {
		return nil, errorsmod.Wrap(types.ErrInvalid, "agent and principal must be DIDs (8-128 chars)")
	}
	// Audit F-05: only the AgentDid's controller may register it. Previously
	// anyone could claim any (agent, principal) pair — squatting a victim's
	// agent DID permanently or mis-binding it to an attacker principal.
	// (Principal consent is enforced at delegation creation, which requires
	// the principal's controller signature.)
	if err := m.requireController(ctxSDK, msg.AgentDid, msg.Signer); err != nil {
		return nil, err
	}
	if _, found, err := m.GetAgent(ctxSDK, msg.AgentDid); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.AgentDid)
	}
	record := &types.AgentRecord{
		AgentDid:          msg.AgentDid,
		PrincipalDid:      msg.PrincipalDid,
		ControllerAddress: msg.Signer,
		Status:            types.AgentActive,
		CreatedHeight:     ctxSDK.BlockHeight(),
	}
	if err := m.setAgent(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterAgentResponse{}, nil
}

func (m msgServer) CreateDelegation(ctx context.Context, msg *types.MsgCreateDelegation) (*types.MsgCreateDelegationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.PrincipalDid, msg.Signer); err != nil {
		return nil, err
	}
	agent, found, err := m.GetAgent(ctxSDK, msg.AgentDid)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "agent %s", msg.AgentDid)
	}
	if agent.PrincipalDid != msg.PrincipalDid {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "agent principal mismatch")
	}
	if agent.Status != types.AgentActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "agent is not active")
	}
	if msg.DelegationId == "" || len(msg.DelegationId) > 128 || len(msg.AllowedOps) == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "delegation_id (≤128 chars) and allowed_ops are required")
	}
	if msg.ExpiresAtHeight <= ctxSDK.BlockHeight() {
		return nil, errorsmod.Wrap(types.ErrExpired, "expiry must be in the future")
	}
	if _, found, err := m.GetDelegation(ctxSDK, msg.DelegationId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.DelegationId)
	}

	record := &types.DelegationRecord{
		DelegationId:          msg.DelegationId,
		PrincipalDid:          msg.PrincipalDid,
		AgentDid:              msg.AgentDid,
		AllowedOps:            msg.AllowedOps,
		AllowedCounterparties: msg.AllowedCounterparties,
		MaxAmountPerTx:        msg.MaxAmountPerTx,
		MaxAmountPerEpoch:     msg.MaxAmountPerEpoch,
		MaxOpsPerEpoch:        msg.MaxOpsPerEpoch,
		Epoch:                 m.Epoch(ctxSDK),
		ExpiresAtHeight:       msg.ExpiresAtHeight,
		AllowRedelegate:       msg.AllowRedelegate,
		ApprovalThreshold:     msg.ApprovalThreshold,
		ParentDelegationId:    msg.ParentDelegationId,
		Status:                types.DelegationActive,
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}

	if msg.ParentDelegationId != "" {
		parent, found, err := m.GetDelegation(ctxSDK, msg.ParentDelegationId)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errorsmod.Wrapf(types.ErrNotFound, "parent %s", msg.ParentDelegationId)
		}
		if !parent.AllowRedelegate {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "parent delegation does not allow re-delegation")
		}
		if parent.Status != types.DelegationActive {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "parent delegation is not active")
		}
		if ctxSDK.BlockHeight() >= parent.ExpiresAtHeight {
			return nil, errorsmod.Wrap(types.ErrExpired, "parent delegation expired")
		}
		if !subset(msg.AllowedOps, parent.AllowedOps) {
			return nil, errorsmod.Wrap(types.ErrScope, "child ops exceed parent scope")
		}
		if len(parent.AllowedCounterparties) > 0 && !subset(msg.AllowedCounterparties, parent.AllowedCounterparties) {
			return nil, errorsmod.Wrap(types.ErrScope, "child counterparties exceed parent scope")
		}
		if parent.MaxAmountPerTx > 0 && (msg.MaxAmountPerTx <= 0 || msg.MaxAmountPerTx > parent.MaxAmountPerTx) {
			return nil, errorsmod.Wrap(types.ErrScope, "child per-tx limit exceeds parent")
		}
		if parent.MaxAmountPerEpoch > 0 && (msg.MaxAmountPerEpoch <= 0 || msg.MaxAmountPerEpoch > parent.MaxAmountPerEpoch) {
			return nil, errorsmod.Wrap(types.ErrScope, "child per-epoch limit exceeds parent")
		}
		// Audit F-10: tighten every remaining limit monotonically and bind the
		// child to the same principal as the parent.
		if parent.PrincipalDid != msg.PrincipalDid {
			return nil, errorsmod.Wrap(types.ErrScope, "child principal must match parent principal")
		}
		if parent.MaxOpsPerEpoch > 0 && (msg.MaxOpsPerEpoch <= 0 || msg.MaxOpsPerEpoch > parent.MaxOpsPerEpoch) {
			return nil, errorsmod.Wrap(types.ErrScope, "child ops-per-epoch limit exceeds parent")
		}
		if msg.ApprovalThreshold < parent.ApprovalThreshold {
			return nil, errorsmod.Wrap(types.ErrScope, "child approval threshold loosens parent")
		}
		if msg.ExpiresAtHeight > parent.ExpiresAtHeight {
			return nil, errorsmod.Wrap(types.ErrScope, "child expiry exceeds parent")
		}
		if msg.AllowRedelegate && !parent.AllowRedelegate {
			return nil, errorsmod.Wrap(types.ErrScope, "child may not re-delegate")
		}
	}

	if err := m.setDelegation(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgCreateDelegationResponse{}, nil
}

func (m msgServer) RevokeDelegation(ctx context.Context, msg *types.MsgRevokeDelegation) (*types.MsgRevokeDelegationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	delegation, found, err := m.GetDelegation(ctxSDK, msg.DelegationId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.DelegationId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, delegation.PrincipalDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	delegation.Status = types.DelegationRevoked
	if err := m.setDelegation(ctxSDK, delegation); err != nil {
		return nil, err
	}
	// Audit F-10 + O(descendants) index traversal: cascade revocation via
	// ChildDelegationKey without scanning the entire store.
	queue := []string{msg.DelegationId}
	visited := map[string]bool{msg.DelegationId: true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		childIDs, err := m.GetChildDelegationIDs(ctxSDK, cur)
		if err != nil {
			return nil, err
		}
		for _, childID := range childIDs {
			if visited[childID] {
				continue
			}
			visited[childID] = true
			child, found, err := m.GetDelegation(ctxSDK, childID)
			if err != nil {
				return nil, err
			}
			if found && child.Status == types.DelegationActive {
				child.Status = types.DelegationRevoked
				if err := m.setDelegation(ctxSDK, child); err != nil {
					return nil, err
				}
			}
			queue = append(queue, childID)
		}
	}
	return &types.MsgRevokeDelegationResponse{}, nil
}

func (m msgServer) RequestApproval(ctx context.Context, msg *types.MsgRequestApproval) (*types.MsgRequestApprovalResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	delegation, agent, err := m.loadActiveDelegation(ctxSDK, msg.DelegationId, msg.Signer)
	if err != nil {
		return nil, err
	}
	if msg.ApprovalId == "" || msg.Amount < 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "approval_id and non-negative amount are required")
	}
	if _, found, err := m.GetApproval(ctxSDK, msg.ApprovalId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.ApprovalId)
	}
	record := &types.ApprovalRecord{
		ApprovalId:   msg.ApprovalId,
		DelegationId: msg.DelegationId,
		AgentDid:     agent.AgentDid,
		PrincipalDid: delegation.PrincipalDid,
		Op:           msg.Op,
		Counterparty: msg.Counterparty,
		Amount:       msg.Amount,
		Status:       types.ApprovalPending,
		RequestedAt:  ctxSDK.BlockTime().Unix(),
	}
	if err := m.setApproval(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRequestApprovalResponse{}, nil
}

func (m msgServer) DecideApproval(ctx context.Context, msg *types.MsgDecideApproval) (*types.MsgDecideApprovalResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	approval, found, err := m.GetApproval(ctxSDK, msg.ApprovalId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ApprovalId)
	}
	if err := m.requireController(ctxSDK, approval.PrincipalDid, msg.Signer); err != nil {
		return nil, err
	}
	if approval.Status != types.ApprovalPending {
		return nil, errorsmod.Wrapf(types.ErrState, "approval is %s", approval.Status)
	}
	if msg.Approved {
		approval.Status = types.ApprovalApproved
	} else {
		approval.Status = types.ApprovalRejected
	}
	approval.DecidedAt = ctxSDK.BlockTime().Unix()
	approval.DecidedBy = msg.Signer
	return &types.MsgDecideApprovalResponse{}, m.setApproval(ctxSDK, approval)
}

func (m msgServer) ExecuteAction(ctx context.Context, msg *types.MsgExecuteAction) (*types.MsgExecuteActionResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	delegation, agent, err := m.loadActiveDelegation(ctxSDK, msg.DelegationId, msg.Signer)
	if err != nil {
		return nil, err
	}
	if msg.ActionId == "" || msg.Op == "" || msg.Amount < 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "action_id, op and non-negative amount are required")
	}
	// Audit F-10: action ids are unique — re-executing an id must not
	// overwrite the earlier audit record (audit-trail integrity).
	if _, found, err := m.GetAudit(ctxSDK, msg.ActionId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "action %s", msg.ActionId)
	}
	if !contains(delegation.AllowedOps, msg.Op) {
		return nil, errorsmod.Wrap(types.ErrScope, "op not allowed by delegation")
	}
	if len(delegation.AllowedCounterparties) > 0 && !contains(delegation.AllowedCounterparties, msg.Counterparty) {
		return nil, errorsmod.Wrap(types.ErrScope, "counterparty not allowed")
	}

	epoch := m.Epoch(ctxSDK)
	if delegation.Epoch != epoch {
		delegation.Epoch = epoch
		delegation.SpentInEpoch = 0
		delegation.OpsInEpoch = 0
	}
	if delegation.MaxAmountPerTx > 0 && msg.Amount > delegation.MaxAmountPerTx {
		return nil, errorsmod.Wrap(types.ErrLimit, "per-tx limit exceeded")
	}
	// Overflow-safe form (audit F-14): never compute SpentInEpoch+Amount raw.
	if delegation.MaxAmountPerEpoch > 0 && (delegation.SpentInEpoch > delegation.MaxAmountPerEpoch || msg.Amount > delegation.MaxAmountPerEpoch-delegation.SpentInEpoch) {
		return nil, errorsmod.Wrap(types.ErrLimit, "per-epoch limit exceeded")
	}
	if delegation.SpentInEpoch > math.MaxInt64-msg.Amount {
		return nil, errorsmod.Wrap(types.ErrLimit, "epoch spend overflow")
	}
	if delegation.MaxOpsPerEpoch > 0 && delegation.OpsInEpoch >= delegation.MaxOpsPerEpoch {
		return nil, errorsmod.Wrap(types.ErrLimit, "operation limit exceeded")
	}
	if delegation.OpsInEpoch == math.MaxInt64 {
		return nil, errorsmod.Wrap(types.ErrLimit, "epoch op count overflow")
	}

	var approval *types.ApprovalRecord
	if delegation.ApprovalThreshold > 0 && msg.Amount > delegation.ApprovalThreshold {
		approvals, err := m.GetApprovalsByDelegation(ctxSDK, delegation.DelegationId)
		if err != nil {
			return nil, err
		}
		for _, candidate := range approvals {
			if candidate.Status == types.ApprovalApproved &&
				candidate.Op == msg.Op &&
				candidate.Counterparty == msg.Counterparty &&
				candidate.Amount >= msg.Amount {
				approval = candidate
				break
			}
		}
		if approval == nil {
			return nil, errorsmod.Wrap(types.ErrApproval, "amount exceeds approval threshold")
		}
	}

	delegation.SpentInEpoch += msg.Amount
	delegation.OpsInEpoch++
	if err := m.setDelegation(ctxSDK, delegation); err != nil {
		return nil, err
	}
	approvalID := ""
	if approval != nil {
		approval.Status = types.ApprovalUsed
		approvalID = approval.ApprovalId
		if err := m.setApproval(ctxSDK, approval); err != nil {
			return nil, err
		}
	}
	audit := &types.AuditRecord{
		ActionId:     msg.ActionId,
		DelegationId: delegation.DelegationId,
		AgentDid:     agent.AgentDid,
		PrincipalDid: delegation.PrincipalDid,
		Op:           msg.Op,
		Counterparty: msg.Counterparty,
		Amount:       msg.Amount,
		Height:       ctxSDK.BlockHeight(),
		Timestamp:    ctxSDK.BlockTime().Unix(),
		ApprovalId:   approvalID,
	}
	if err := m.setAudit(ctxSDK, audit); err != nil {
		return nil, err
	}
	emit(ctxSDK, "agent_action_executed",
		sdk.NewAttribute("action_id", audit.ActionId),
		sdk.NewAttribute("agent_did", audit.AgentDid),
		sdk.NewAttribute("op", audit.Op),
		sdk.NewAttribute("amount", sdk.NewInt64Coin("upokd", audit.Amount).String()),
	)
	return &types.MsgExecuteActionResponse{}, nil
}

func (m msgServer) loadActiveDelegation(ctx sdk.Context, delegationID, signer string) (*types.DelegationRecord, *types.AgentRecord, error) {
	delegation, found, err := m.GetDelegation(ctx, delegationID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "%s", delegationID)
	}
	agent, found, err := m.GetAgent(ctx, delegation.AgentDid)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "agent %s", delegation.AgentDid)
	}
	if err := m.requireController(ctx, delegation.AgentDid, signer); err != nil {
		return nil, nil, err
	}
	if agent.Status != types.AgentActive {
		return nil, nil, errorsmod.Wrap(types.ErrUnauthorized, "agent is not active")
	}
	if delegation.Status != types.DelegationActive {
		return nil, nil, errorsmod.Wrap(types.ErrUnauthorized, "delegation is not active")
	}
	if ctx.BlockHeight() >= delegation.ExpiresAtHeight {
		delegation.Status = types.DelegationExpired
		_ = m.setDelegation(ctx, delegation)
		return nil, nil, errorsmod.Wrap(types.ErrExpired, delegation.DelegationId)
	}
	// Audit F-10: every ancestor must still be active and unexpired — a child of
	// a revoked or expired parent chain must not execute (defense in depth).
	parentID := delegation.ParentDelegationId
	for depth := 0; parentID != "" && depth < 32; depth++ {
		parent, found, err := m.GetDelegation(ctx, parentID)
		if err != nil {
			return nil, nil, err
		}
		if !found || parent.Status != types.DelegationActive {
			return nil, nil, errorsmod.Wrap(types.ErrUnauthorized, "parent delegation is not active")
		}
		if ctx.BlockHeight() >= parent.ExpiresAtHeight {
			return nil, nil, errorsmod.Wrapf(types.ErrExpired, "parent delegation %s expired", parent.DelegationId)
		}
		if parent.PrincipalDid != delegation.PrincipalDid {
			return nil, nil, errorsmod.Wrap(types.ErrUnauthorized, "parent delegation principal mismatch")
		}
		parentID = parent.ParentDelegationId
	}
	if parentID != "" {
		return nil, nil, errorsmod.Wrap(types.ErrUnauthorized, "parent delegation chain too deep")
	}
	return delegation, agent, nil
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

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

func subset(child, parent []string) bool {
	for _, c := range child {
		if !contains(parent, c) {
			return false
		}
	}
	return true
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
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
	if msg.Params == nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, "params are required")
	}
	if msg.Params.Authority != "" && msg.Params.Authority != params.Authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "authority must be changed via MsgRotateAuthority")
	}
	updated := *msg.Params
	updated.Authority = params.Authority
	if err := updated.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if err := m.setParams(ctxSDK, &updated); err != nil {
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
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority {
		return nil, errorsmod.Wrap(types.ErrInvalid, "new_authority and confirm_new_authority must match")
	}
	if _, err := sdk.AccAddressFromBech32(msg.NewAuthority); err != nil {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "invalid new_authority: %s", err)
	}
	params.Authority = msg.NewAuthority
	if err := params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if err := m.setParams(ctxSDK, params); err != nil {
		return nil, err
	}
	return &types.MsgRotateAuthorityResponse{}, nil
}
