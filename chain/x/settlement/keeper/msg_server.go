package keeper

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/settlement/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the settlement message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterProvider(ctx context.Context, msg *types.MsgRegisterProvider) (*types.MsgRegisterProviderResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	record := &types.ProviderRecord{
		ProviderId:    msg.ProviderId,
		Name:          msg.Name,
		SignerAddress: msg.SignerAddress,
		Status:        types.ProviderActive,
		AdapterKind:   msg.AdapterKind,
	}
	if err := record.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if _, found, err := m.GetProvider(ctxSDK, record.ProviderId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", record.ProviderId)
	}
	if err := m.setProvider(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterProviderResponse{}, nil
}

func (m msgServer) UpdateProviderStatus(ctx context.Context, msg *types.MsgUpdateProviderStatus) (*types.MsgUpdateProviderStatusResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	switch msg.Status {
	case types.ProviderActive, types.ProviderSuspended, types.ProviderRevoked:
	default:
		return nil, errorsmod.Wrap(types.ErrInvalid, "invalid provider status")
	}
	provider, found, err := m.GetProvider(ctxSDK, msg.ProviderId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.ProviderId)
	}
	provider.Status = msg.Status
	if err := m.setProvider(ctxSDK, provider); err != nil {
		return nil, err
	}
	return &types.MsgUpdateProviderStatusResponse{}, nil
}

func (m msgServer) CreateSettlement(ctx context.Context, msg *types.MsgCreateSettlement) (*types.MsgCreateSettlementResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	provider, found, err := m.GetProvider(ctxSDK, msg.ProviderId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "provider %s", msg.ProviderId)
	}
	if provider.Status != types.ProviderActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "provider is not active")
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority && msg.Signer != provider.SignerAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only authority or the provider may create a settlement")
	}
	// Emergency pause + staged value cap (real-funds safety, architecture §4):
	// when paused, no new obligations are created; confirmations halt too.
	if params.Paused {
		return nil, errorsmod.Wrap(types.ErrState, "settlement module is paused by authority")
	}
	if msg.Amount <= 0 || msg.PayerRef == "" || msg.PayeeRef == "" {
		return nil, errorsmod.Wrap(types.ErrInvalid, "amount, currency, payer and payee are required")
	}
	normCurrency := strings.ToUpper(strings.TrimSpace(msg.Currency))
	if len(normCurrency) < 2 || len(normCurrency) > 12 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "currency must be 2-12 uppercase chars")
	}
	for _, c := range normCurrency {
		if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return nil, errorsmod.Wrap(types.ErrInvalid, "currency contains invalid characters")
		}
	}
	if params.MaxSettlementAmount > 0 && msg.Amount > params.MaxSettlementAmount {
		return nil, errorsmod.Wrap(types.ErrInvalid, "amount exceeds max_settlement_amount cap")
	}
	// Exactly one obligation per settlement (audit R3-04): a record naming
	// both a right and a reward could discharge two obligations with one
	// payment once consumed globally.
	if (msg.RightsId == "") == (msg.RewardId == "") {
		return nil, errorsmod.Wrap(types.ErrInvalid, "exactly one of rights_id or reward_id is required")
	}

	height := ctxSDK.BlockHeight()
	if height < 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "negative block height")
	}
	nonce := uint64(height) // #nosec G115 -- checked non-negative above
	id := types.SettlementID(msg.ProviderId, msg.RightsId, msg.RewardId, msg.Amount, nonce)
	for {
		if _, exists, err := m.GetSettlement(ctxSDK, id); err != nil {
			return nil, err
		} else if !exists {
			break
		}
		nonce++
		id = types.SettlementID(msg.ProviderId, msg.RightsId, msg.RewardId, msg.Amount, nonce)
	}

	record := &types.SettlementRecord{
		SettlementId: id,
		RightsId:     msg.RightsId,
		RewardId:     msg.RewardId,
		PayerRef:     msg.PayerRef,
		PayeeRef:     msg.PayeeRef,
		Amount:       msg.Amount,
		Currency:     normCurrency,
		ProviderId:   msg.ProviderId,
		Status:       types.SettlementPending,
		CreatedAt:    ctxSDK.BlockTime().Unix(),
		UpdatedAt:    ctxSDK.BlockTime().Unix(),
	}
	if err := m.setSettlement(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgCreateSettlementResponse{SettlementId: id}, nil
}

func (m msgServer) SubmitConfirmation(ctx context.Context, msg *types.MsgSubmitConfirmation) (*types.MsgSubmitConfirmationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, provider, err := m.load(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if msg.Signer != provider.SignerAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the provider signer may confirm")
	}
	// Audit R3-01: a suspended/revoked provider must not be able to confirm.
	// (Pause via Params.Paused is the broader halt; revocation alone now also
	// stops confirmations.)
	if provider.Status != types.ProviderActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "provider is not active")
	}
	// Emergency pause halts confirmations as well (failures/disputes remain
	// available so in-flight obligations can be wound down).
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if params.Paused {
		return nil, errorsmod.Wrap(types.ErrState, "settlement module is paused by authority")
	}
	if record.Status != types.SettlementPending {
		return nil, errorsmod.Wrapf(types.ErrState, "cannot confirm from %s", record.Status)
	}
	if msg.ProviderRef == "" || len(msg.ConfirmationHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "provider_ref and 32-byte confirmation_hash are required")
	}
	// Evidence uniqueness (audit R3-01/R3-02): one confirmation hash and one
	// (provider, provider_ref) pair may settle exactly one settlement,
	// enforced on-chain so restarts/races at the gateway cannot replay.
	if existingID, used, err := m.settlementByConfirmationHash(ctxSDK, msg.ConfirmationHash); err != nil {
		return nil, err
	} else if used && existingID != record.SettlementId {
		return nil, errorsmod.Wrap(types.ErrInvalid, "confirmation_hash already used by another settlement")
	}
	if existingID, used, err := m.settlementByProviderRef(ctxSDK, record.ProviderId, msg.ProviderRef); err != nil {
		return nil, err
	} else if used && existingID != record.SettlementId {
		return nil, errorsmod.Wrap(types.ErrInvalid, "provider_ref already used by another settlement")
	}
	record.ProviderRef = msg.ProviderRef
	record.ConfirmationHash = msg.ConfirmationHash
	record.Status = types.SettlementSettled
	record.ConfirmHeight = ctxSDK.BlockHeight()
	record.UpdatedAt = ctxSDK.BlockTime().Unix()
	if err := m.setSettlement(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "settlement_settled",
		sdk.NewAttribute("settlement_id", record.SettlementId),
		sdk.NewAttribute("provider_id", record.ProviderId),
	)
	return &types.MsgSubmitConfirmationResponse{}, nil
}

func (m msgServer) SubmitFailure(ctx context.Context, msg *types.MsgSubmitFailure) (*types.MsgSubmitFailureResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, provider, err := m.load(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if msg.Signer != provider.SignerAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the provider signer may report failure")
	}
	// A revoked provider may not move settlements in either direction
	// (audit R3-01); suspended providers may still report failures to wind
	// down in-flight obligations.
	if provider.Status == types.ProviderRevoked {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "provider is revoked")
	}
	if record.Status != types.SettlementPending {
		return nil, errorsmod.Wrapf(types.ErrState, "cannot fail from %s", record.Status)
	}
	if len(msg.FailureReasonHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "failure_reason_hash must be 32 bytes")
	}
	record.FailureReasonHash = msg.FailureReasonHash
	record.Status = types.SettlementFailed
	record.UpdatedAt = ctxSDK.BlockTime().Unix()
	return &types.MsgSubmitFailureResponse{}, m.setSettlement(ctxSDK, record)
}

func (m msgServer) OpenDispute(ctx context.Context, msg *types.MsgOpenDispute) (*types.MsgOpenDisputeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, provider, err := m.load(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	// Only the authority or the settlement's provider signer may dispute.
	// (Audit F-01: previously anyone could dispute any settlement, including
	// settled ones, with no resolution path — a permanent wedge.)
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority && msg.Signer != provider.SignerAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the authority or the provider signer may dispute")
	}
	if msg.Signer == provider.SignerAddress && provider.Status == types.ProviderRevoked {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "provider is revoked")
	}
	// Settled payments are final here; disputes may only open from pending,
	// so a dispute can never retroactively wedge a completed settlement.
	if record.Status != types.SettlementPending {
		return nil, errorsmod.Wrapf(types.ErrState, "cannot dispute from %s", record.Status)
	}
	if decoded, err := hex.DecodeString(msg.DisputeRefHash); err != nil || len(decoded) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "dispute_ref_hash must be 32-byte hex")
	}
	record.Status = types.SettlementDisputed
	record.DisputeRefHash = msg.DisputeRefHash
	record.UpdatedAt = ctxSDK.BlockTime().Unix()
	if err := m.setSettlement(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgOpenDisputeResponse{}, nil
}

func (m msgServer) Reconcile(ctx context.Context, msg *types.MsgReconcile) (*types.MsgReconcileResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	record, _, err := m.load(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if record.Status == types.SettlementDisputed {
		// Dispute-resolution path: the authority returns a disputed (never
		// settled) settlement to pending so the provider can confirm/fail it.
		// Audit F-01 addendum — disputes must never be an irreversible wedge.
		record.Status = types.SettlementPending
		record.DisputeRefHash = ""
		record.UpdatedAt = ctxSDK.BlockTime().Unix()
		return &types.MsgReconcileResponse{}, m.setSettlement(ctxSDK, record)
	}
	if record.Status != types.SettlementSettled {
		return nil, errorsmod.Wrapf(types.ErrState, "only settled payments can be reconciled, got %s", record.Status)
	}
	if msg.ReconciliationRef == "" {
		return nil, errorsmod.Wrap(types.ErrInvalid, "reconciliation_ref is required")
	}
	if record.Reconciled && record.ReconciliationRef != msg.ReconciliationRef {
		return nil, errorsmod.Wrap(types.ErrState, "settlement already reconciled with a different reference")
	}
	record.Reconciled = true
	record.ReconciliationRef = msg.ReconciliationRef
	record.UpdatedAt = ctxSDK.BlockTime().Unix()
	if err := m.setSettlement(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgReconcileResponse{}, nil
}

// UpdateParams replaces module params (authority-only), including controlled
// authority rotation to a valid bech32 multisig or governance module account.
// UpdateParams replaces module operational params (authority-only) without
// permitting sneaky authority overrides.
func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.Keeper.UpdateParams(ctxSDK, msg.Signer, msg.Params); err != nil {
		return nil, err
	}
	emit(ctxSDK, "settlement_params_updated",
		sdk.NewAttribute("paused", fmt.Sprintf("%v", msg.Params.Paused)),
		sdk.NewAttribute("max_settlement_amount", fmt.Sprintf("%d", msg.Params.MaxSettlementAmount)),
	)
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.Keeper.RotateAuthority(ctxSDK, msg.Signer, msg.NewAuthority, msg.ConfirmNewAuthority); err != nil {
		return nil, err
	}
	emit(ctxSDK, "settlement_authority_rotated",
		sdk.NewAttribute("old_authority", msg.Signer),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	)
	return &types.MsgRotateAuthorityResponse{}, nil
}

func (m msgServer) load(ctx sdk.Context, settlementID string) (*types.SettlementRecord, *types.ProviderRecord, error) {
	record, found, err := m.GetSettlement(ctx, settlementID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "%s", settlementID)
	}
	provider, found, err := m.GetProvider(ctx, record.ProviderId)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "provider %s", record.ProviderId)
	}
	return record, provider, nil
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

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
