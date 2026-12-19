package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/nodecapital/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the nodecapital message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterNode(ctx context.Context, msg *types.MsgRegisterNode) (*types.MsgRegisterNodeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.OperatorDid, msg.Signer); err != nil {
		return nil, err
	}
	if msg.NodeId == "" || !types.ValidNodeType(msg.NodeType) {
		return nil, errorsmod.Wrap(types.ErrInvalid, "node_id and a valid node_type are required")
	}
	if _, found, err := m.GetNode(ctxSDK, msg.NodeId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.NodeId)
	}
	record := &types.NodeRecord{
		NodeId:            msg.NodeId,
		OperatorDid:       msg.OperatorDid,
		NodeType:          msg.NodeType,
		Status:            types.NodeActive,
		Services:          msg.Services,
		Region:            msg.Region,
		ControllerAddress: msg.Signer,
		RegisteredHeight:  ctxSDK.BlockHeight(),
	}
	if err := m.setNode(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "node_registered",
		sdk.NewAttribute("node_id", record.NodeId),
		sdk.NewAttribute("node_type", record.NodeType),
		sdk.NewAttribute("operator_did", record.OperatorDid),
	)
	return &types.MsgRegisterNodeResponse{}, nil
}

func (m msgServer) UpdateNodeStatus(ctx context.Context, msg *types.MsgUpdateNodeStatus) (*types.MsgUpdateNodeStatusResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	switch msg.Status {
	case types.NodeActive, types.NodeSuspended, types.NodeExited:
	default:
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid node status")
	}
	node, found, err := m.GetNode(ctxSDK, msg.NodeId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.NodeId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, node.OperatorDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	node.Status = msg.Status
	return &types.MsgUpdateNodeStatusResponse{}, m.setNode(ctxSDK, node)
}

func (m msgServer) PublishProject(ctx context.Context, msg *types.MsgPublishProject) (*types.MsgPublishProjectResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.OperatorDid, msg.Signer); err != nil {
		return nil, err
	}
	// Audit F-13c: a named node must exist and belong to the operator, so a
	// fake project cannot borrow a victim node's identity for the
	// legal-review backer-share gate.
	if msg.NodeId != "" {
		node, found, err := m.GetNode(ctxSDK, msg.NodeId)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errorsmod.Wrapf(types.ErrNotFound, "node %s", msg.NodeId)
		}
		if node.OperatorDid != msg.OperatorDid {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "node does not belong to operator")
		}
	}
	record := &types.ProjectRecord{
		ProjectId:           msg.ProjectId,
		OperatorDid:         msg.OperatorDid,
		NodeId:              msg.NodeId,
		NodeType:            msg.NodeType,
		TitleHash:           msg.TitleHash,
		EquipmentHash:       msg.EquipmentHash,
		BudgetAmount:        msg.BudgetAmount,
		Currency:            msg.Currency,
		UseOfFundsHash:      msg.UseOfFundsHash,
		OperationsPlanHash:  msg.OperationsPlanHash,
		ServiceCapacityHash: msg.ServiceCapacityHash,
		CustomerProofHash:   msg.CustomerProofHash,
		OperatingCostHash:   msg.OperatingCostHash,
		RiskDisclosureHash:  msg.RiskDisclosureHash,
		ExitTermsHash:       msg.ExitTermsHash,
		SupportTypes:        msg.SupportTypes,
		LegalReviewHash:     msg.LegalReviewHash,
		Status:              types.ProjectPublished,
		CreatedAt:           ctxSDK.BlockTime().Unix(),
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if _, found, err := m.GetProject(ctxSDK, record.ProjectId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", record.ProjectId)
	}
	if err := m.setProject(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "project_published",
		sdk.NewAttribute("project_id", record.ProjectId),
		sdk.NewAttribute("operator_did", record.OperatorDid),
	)
	return &types.MsgPublishProjectResponse{}, nil
}

func (m msgServer) CloseProject(ctx context.Context, msg *types.MsgCloseProject) (*types.MsgCloseProjectResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	project, found, err := m.GetProject(ctxSDK, msg.ProjectId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ProjectId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, project.OperatorDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	project.Status = types.ProjectClosed
	return &types.MsgCloseProjectResponse{}, m.setProject(ctxSDK, project)
}

func (m msgServer) RecordSupportIntent(ctx context.Context, msg *types.MsgRecordSupportIntent) (*types.MsgRecordSupportIntentResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.SupporterDid, msg.Signer); err != nil {
		return nil, err
	}
	project, found, err := m.GetProject(ctxSDK, msg.ProjectId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "project %s", msg.ProjectId)
	}
	if project.Status != types.ProjectPublished {
		return nil, errorsmod.Wrap(types.ErrState, "project is not published")
	}
	if !types.ValidSupportType(msg.SupportType) {
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid support type")
	}
	if !contains(project.SupportTypes, msg.SupportType) {
		return nil, errorsmod.Wrap(types.ErrInvalid, "project does not offer this support type")
	}
	if msg.IntentId == "" || msg.Amount < 0 || msg.Currency == "" || len(msg.TermsHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "intent_id, amount, currency and terms_hash are required")
	}
	if _, found, err := m.GetIntent(ctxSDK, msg.IntentId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.IntentId)
	}
	record := &types.SupportIntentRecord{
		IntentId:     msg.IntentId,
		ProjectId:    msg.ProjectId,
		SupporterDid: msg.SupporterDid,
		SupportType:  msg.SupportType,
		Amount:       msg.Amount,
		Currency:     msg.Currency,
		Status:       "recorded",
		TermsHash:    msg.TermsHash,
		CreatedAt:    ctxSDK.BlockTime().Unix(),
	}
	return &types.MsgRecordSupportIntentResponse{}, m.setIntent(ctxSDK, record)
}

func (m msgServer) CreateOrder(ctx context.Context, msg *types.MsgCreateOrder) (*types.MsgCreateOrderResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.requireController(ctxSDK, msg.CustomerDid, msg.Signer); err != nil {
		return nil, err
	}
	node, found, err := m.GetNode(ctxSDK, msg.NodeId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "node %s", msg.NodeId)
	}
	if node.Status != types.NodeActive {
		return nil, errorsmod.Wrap(types.ErrState, "node is not active")
	}
	budget, found, err := m.economics.GetBudget(ctxSDK, msg.BudgetId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrBudget, "budget %s not found", msg.BudgetId)
	}
	if budget.Status != "active" {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget is not active")
	}
	if budget.ExpiresAtUnix > 0 && ctxSDK.BlockTime().Unix() > budget.ExpiresAtUnix {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget expired")
	}
	// Audit F-13b: only the budget's holder (the customer) may order against
	// it, and the order currency must match the budget currency.
	if budget.HolderDid != msg.CustomerDid {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget does not belong to customer")
	}
	if msg.Currency != budget.Currency {
		return nil, errorsmod.Wrap(types.ErrInvalid, "order currency must match budget currency")
	}
	if msg.Amount <= 0 || msg.Amount > budget.TotalAmount-budget.SpentAmount {
		return nil, errorsmod.Wrap(types.ErrBudget, "order amount exceeds remaining budget")
	}
	if msg.OrderId == "" || msg.ServiceType == "" {
		return nil, errorsmod.Wrap(types.ErrInvalid, "order_id and service_type are required")
	}
	if _, found, err := m.GetOrder(ctxSDK, msg.OrderId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.OrderId)
	}
	record := &types.OrderRecord{
		OrderId:     msg.OrderId,
		CustomerDid: msg.CustomerDid,
		NodeId:      msg.NodeId,
		ServiceType: msg.ServiceType,
		BudgetId:    msg.BudgetId,
		Amount:      msg.Amount,
		Currency:    msg.Currency,
		State:       types.OrderOpen,
		CreatedAt:   ctxSDK.BlockTime().Unix(),
		UpdatedAt:   ctxSDK.BlockTime().Unix(),
	}
	if err := m.setOrder(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "order_created",
		sdk.NewAttribute("order_id", record.OrderId),
		sdk.NewAttribute("node_id", record.NodeId),
		sdk.NewAttribute("customer_did", record.CustomerDid),
	)
	return &types.MsgCreateOrderResponse{}, nil
}

func (m msgServer) AcceptOrder(ctx context.Context, msg *types.MsgAcceptOrder) (*types.MsgAcceptOrderResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	order, node, err := m.loadOrderNode(ctxSDK, msg.OrderId)
	if err != nil {
		return nil, err
	}
	if err := m.requireController(ctxSDK, node.OperatorDid, msg.Signer); err != nil {
		return nil, err
	}
	if node.Status != types.NodeActive {
		return nil, errorsmod.Wrap(types.ErrState, "node is not active")
	}
	if order.State != types.OrderOpen {
		return nil, errorsmod.Wrapf(types.ErrState, "accept from %s", order.State)
	}
	order.State = types.OrderAccepted
	order.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgAcceptOrderResponse{}, m.setOrder(ctxSDK, order)
}

func (m msgServer) CompleteOrder(ctx context.Context, msg *types.MsgCompleteOrder) (*types.MsgCompleteOrderResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	order, node, err := m.loadOrderNode(ctxSDK, msg.OrderId)
	if err != nil {
		return nil, err
	}
	if err := m.requireController(ctxSDK, node.OperatorDid, msg.Signer); err != nil {
		return nil, err
	}
	if order.State != types.OrderAccepted {
		return nil, errorsmod.Wrapf(types.ErrState, "complete from %s", order.State)
	}
	proof, found, err := m.economics.GetProof(ctxSDK, msg.ProofId)
	if err != nil {
		return nil, err
	}
	if !found || proof.Did != node.OperatorDid {
		return nil, errorsmod.Wrap(types.ErrProof, "contribution proof not found for operator")
	}
	// Audit F-07: proofs are single-use across service tasks and orders.
	if consumedBy, used, err := m.economics.IsProofConsumed(ctxSDK, msg.ProofId); err != nil {
		return nil, err
	} else if used {
		return nil, errorsmod.Wrapf(types.ErrProof, "proof already consumed by %s", consumedBy)
	}
	if err := m.economics.ConsumeProof(ctxSDK, msg.ProofId, msg.OrderId); err != nil {
		return nil, err
	}
	order.ProofId = msg.ProofId
	order.State = types.OrderCompleted
	order.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgCompleteOrderResponse{}, m.setOrder(ctxSDK, order)
}

func (m msgServer) AcceptDelivery(ctx context.Context, msg *types.MsgAcceptDelivery) (*types.MsgAcceptDeliveryResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	order, _, err := m.loadOrderNode(ctxSDK, msg.OrderId)
	if err != nil {
		return nil, err
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, order.CustomerDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	if order.State != types.OrderCompleted {
		return nil, errorsmod.Wrapf(types.ErrState, "accept delivery from %s", order.State)
	}
	order.State = types.OrderCustomerAccepted
	order.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgAcceptDeliveryResponse{}, m.setOrder(ctxSDK, order)
}

func (m msgServer) RecordRevenue(ctx context.Context, msg *types.MsgRecordRevenue) (*types.MsgRecordRevenueResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	order, found, err := m.GetOrder(ctxSDK, msg.OrderId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "order %s", msg.OrderId)
	}
	if order.State != types.OrderCustomerAccepted {
		return nil, errorsmod.Wrapf(types.ErrState, "record revenue from %s", order.State)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		if err := m.requireController(ctxSDK, order.CustomerDid, msg.Signer); err != nil {
			return nil, err
		}
	}
	if msg.GrossAmount <= 0 || msg.OperatingCost < 0 || msg.Reserve < 0 || msg.TaxAmount < 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid revenue amounts")
	}
	// Audit R3-06: gross must equal the order amount committed from the
	// budget at creation — the recorder cannot invent revenue beyond the
	// order. (Cost components remain recorder-reported; shares derive from
	// bps in the same message, co-signed by customer/authority.)
	if msg.GrossAmount != order.Amount {
		return nil, errorsmod.Wrap(types.ErrInvalid, "gross_amount must equal order amount")
	}
	if uint64(msg.OperatorBps)+uint64(msg.BackerBps) > 10000 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "share bps exceed 10000")
	}
	if msg.BackerBps > 0 {
		// Backer shares require a published project linked to the node.
		published, err := m.nodeHasPublishedProject(ctxSDK, order.NodeId)
		if err != nil {
			return nil, err
		}
		if !published {
			return nil, errorsmod.Wrap(types.ErrState, "backer shares require a published project for this node")
		}
	}
	if _, found, err := m.GetRevenue(ctxSDK, msg.RevenueId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.RevenueId)
	}

	// Overflow-safe stepwise deduction (audit F-14): every component was
	// validated non-negative above; clamp at zero after each step so no
	// intermediate can underflow/wrap.
	distributable := msg.GrossAmount
	for _, cost := range []int64{msg.OperatingCost, msg.TaxAmount, msg.Reserve} {
		distributable -= cost
		if distributable < 0 {
			distributable = 0
		}
	}
	// Overflow-safe BPS shares: (d/10000)*bps + (d%10000)*bps/10000.
	shareOf := func(bps uint32) int64 {
		b := int64(bps)
		return (distributable/10000)*b + (distributable%10000)*b/10000
	}
	record := &types.RevenueRecord{
		RevenueId:           msg.RevenueId,
		OrderId:             order.OrderId,
		NodeId:              order.NodeId,
		GrossAmount:         msg.GrossAmount,
		OperatingCost:       msg.OperatingCost,
		Reserve:             msg.Reserve,
		TaxAmount:           msg.TaxAmount,
		DistributableProfit: distributable,
		OperatorShare:       shareOf(msg.OperatorBps),
		OperatorBps:         msg.OperatorBps,
		BackerShare:         shareOf(msg.BackerBps),
		BackerBps:           msg.BackerBps,
		Currency:            order.Currency,
		State:               types.RevenueRecorded,
		CreatedAt:           ctxSDK.BlockTime().Unix(),
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	// Audit R3-06: actually debit the order's budget (previously orders
	// checked remaining budget at creation but nothing ever spent it, so the
	// same budget funded unlimited orders).
	if _, err := m.economics.SpendBudget(ctxSDK, order.BudgetId, msg.GrossAmount); err != nil {
		return nil, err
	}
	if err := m.setRevenue(ctxSDK, record); err != nil {
		return nil, err
	}
	order.State = types.OrderRevenueRecorded
	order.RevenueId = record.RevenueId
	order.UpdatedAt = ctxSDK.BlockTime().Unix()
	if err := m.setOrder(ctxSDK, order); err != nil {
		return nil, err
	}
	emit(ctxSDK, "revenue_recorded",
		sdk.NewAttribute("revenue_id", record.RevenueId),
		sdk.NewAttribute("order_id", record.OrderId),
		sdk.NewAttribute("distributable", sdk.NewInt64Coin(record.Currency, record.DistributableProfit).String()),
	)
	return &types.MsgRecordRevenueResponse{}, nil
}

func (m msgServer) LinkRevenueSettlement(ctx context.Context, msg *types.MsgLinkRevenueSettlement) (*types.MsgLinkRevenueSettlementResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if paused, err := m.settlement.IsPaused(ctxSDK); err != nil {
		return nil, err
	} else if paused {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement module is paused by authority")
	}
	revenue, found, err := m.GetRevenue(ctxSDK, msg.RevenueId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.RevenueId)
	}
	settlement, found, err := m.settlement.GetSettlement(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "settlement %s", msg.SettlementId)
	}
	if settlement.Amount != revenue.GrossAmount || settlement.Currency != revenue.Currency {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement amount/currency mismatch")
	}
	// Audit R3-04/R3-05: only a recorded (not yet settled) revenue may link,
	// re-linking to a different settlement is forbidden, the payer must be
	// the order's customer, and consumption is global across modules.
	if revenue.State != types.RevenueRecorded {
		return nil, errorsmod.Wrapf(types.ErrState, "revenue is %s, not recorded", revenue.State)
	}
	if revenue.SettlementId != "" && revenue.SettlementId != msg.SettlementId {
		return nil, errorsmod.Wrap(types.ErrState, "revenue already linked to a different settlement")
	}
	order, node, err := m.loadOrderNode(ctxSDK, revenue.OrderId)
	if err != nil {
		return nil, err
	}
	if ok, err := m.identity.MatchesPartyRef(ctxSDK, order.CustomerDid, settlement.PayerRef); err != nil {
		return nil, err
	} else if !ok {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement payer_ref does not match order customer")
	}
	if ok, err := m.identity.MatchesPartyRef(ctxSDK, node.OperatorDid, settlement.PayeeRef); err != nil {
		return nil, err
	} else if !ok {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement payee_ref does not match node operator")
	}
	if err := m.settlement.ConsumeSettlement(ctxSDK, msg.SettlementId, "nodecapital:revenue:"+msg.RevenueId); err != nil {
		return nil, err
	}
	// Audit F-13d: a settlement may be linked to at most one revenue.
	if usedBy, used, err := m.settlementUsedBy(ctxSDK, msg.SettlementId); err != nil {
		return nil, err
	} else if used && usedBy != msg.RevenueId {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "settlement already linked to revenue %s", usedBy)
	}
	if err := m.markSettlementUsed(ctxSDK, msg.SettlementId, msg.RevenueId); err != nil {
		return nil, err
	}
	revenue.SettlementId = msg.SettlementId
	return &types.MsgLinkRevenueSettlementResponse{}, m.setRevenue(ctxSDK, revenue)
}

func (m msgServer) MarkRevenueSettled(ctx context.Context, msg *types.MsgMarkRevenueSettled) (*types.MsgMarkRevenueSettledResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if paused, err := m.settlement.IsPaused(ctxSDK); err != nil {
		return nil, err
	} else if paused {
		return nil, errorsmod.Wrap(types.ErrInvalid, "settlement module is paused by authority")
	}
	revenue, found, err := m.GetRevenue(ctxSDK, msg.RevenueId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.RevenueId)
	}
	if revenue.SettlementId == "" {
		return nil, errorsmod.Wrap(types.ErrUnsettled, "no linked settlement")
	}
	settlement, found, err := m.settlement.GetSettlement(ctxSDK, revenue.SettlementId)
	if err != nil {
		return nil, err
	}
	if !found || settlement.Status != settlementtypes.SettlementSettled {
		return nil, errorsmod.Wrap(types.ErrUnsettled, "provider has not confirmed settlement")
	}
	revenue.State = types.RevenueSettled
	revenue.SettledAt = ctxSDK.BlockTime().Unix()
	return &types.MsgMarkRevenueSettledResponse{}, m.setRevenue(ctxSDK, revenue)
}

func (m msgServer) UpdatePerformance(ctx context.Context, msg *types.MsgUpdatePerformance) (*types.MsgUpdatePerformanceResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if _, found, err := m.GetNode(ctxSDK, msg.NodeId); err != nil {
		return nil, err
	} else if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "node %s", msg.NodeId)
	}
	record := &types.PerformanceRecord{
		NodeId:            msg.NodeId,
		UptimeBps:         msg.UptimeBps,
		LatencyMs:         msg.LatencyMs,
		AccuracyBps:       msg.AccuracyBps,
		TaskCompletionBps: msg.TaskCompletionBps,
		SecurityBps:       msg.SecurityBps,
		ReliabilityBps:    msg.ReliabilityBps,
		CostEfficiencyBps: msg.CostEfficiencyBps,
		DisputesCount:     msg.DisputesCount,
		UpdatedAt:         ctxSDK.BlockTime().Unix(),
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	return &types.MsgUpdatePerformanceResponse{}, m.setPerformance(ctxSDK, record)
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	current, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Params == nil || msg.Params.Authority != current.Authority {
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
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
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
	emit(ctxSDK, "nodecapital_authority_rotated",
		sdk.NewAttribute("old_authority", msg.Signer),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	)
	return &types.MsgRotateAuthorityResponse{}, nil
}

// --- helpers ---

func (m msgServer) loadOrderNode(ctx sdk.Context, orderID string) (*types.OrderRecord, *types.NodeRecord, error) {
	order, found, err := m.GetOrder(ctx, orderID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "order %s", orderID)
	}
	node, found, err := m.GetNode(ctx, order.NodeId)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "node %s", order.NodeId)
	}
	return order, node, nil
}

func (m msgServer) nodeHasPublishedProject(ctx sdk.Context, nodeID string) (bool, error) {
	found := false
	err := m.iterate(ctx, types.ProjectKeyPref, func(bz []byte) error {
		p := &types.ProjectRecord{}
		if err := m.cdc.Unmarshal(bz, p); err != nil {
			return err
		}
		if p.NodeId == nodeID && p.Status == types.ProjectPublished {
			found = true
		}
		return nil
	})
	return found, err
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

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
