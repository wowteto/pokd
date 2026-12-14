package keeper

import (
	"context"
	"encoding/hex"
	"time"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"

	"github.com/pokd/pokd/chain/x/sponsorship/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the sponsorship message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterSponsor(ctx context.Context, msg *types.MsgRegisterSponsor) (*types.MsgRegisterSponsorResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if msg.Signer != msg.AccountAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer must be the sponsor account")
	}
	if msg.SponsorId == "" || len(msg.SponsorId) > 128 || msg.AppId == "" || len(msg.AppId) > 128 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "sponsor_id and app_id are required (≤128 chars)")
	}
	if msg.BudgetUpokd <= 0 || msg.QuotaPerEpoch <= 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "budget and quota must be positive")
	}
	if msg.ExpiresHeight <= ctxSDK.BlockHeight() {
		return nil, errorsmod.Wrap(types.ErrInvalid, "expires_height must be in the future")
	}
	if _, found, err := m.GetSponsor(ctxSDK, msg.SponsorId); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", msg.SponsorId)
	}
	record := &types.SponsorRecord{
		SponsorId:      msg.SponsorId,
		AccountAddress: msg.AccountAddress,
		AppId:          msg.AppId,
		BudgetUpokd:    msg.BudgetUpokd,
		QuotaPerEpoch:  msg.QuotaPerEpoch,
		Epoch:          m.Epoch(ctxSDK),
		ExpiresHeight:  msg.ExpiresHeight,
		Status:         types.StatusActive,
	}
	if err := m.setSponsor(ctxSDK, record); err != nil {
		return nil, err
	}
	return &types.MsgRegisterSponsorResponse{}, nil
}

func (m msgServer) GrantSponsorship(ctx context.Context, msg *types.MsgGrantSponsorship) (*types.MsgGrantSponsorshipResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	sponsor, found, err := m.GetSponsor(ctxSDK, msg.SponsorId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.SponsorId)
	}
	if msg.Signer != sponsor.AccountAddress {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the sponsor account may grant")
	}
	if sponsor.Status != types.StatusActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "sponsor is not active")
	}
	if msg.AppId != sponsor.AppId {
		return nil, errorsmod.Wrap(types.ErrInvalid, "app_id does not match sponsor")
	}
	if ctxSDK.BlockHeight() > sponsor.ExpiresHeight {
		return nil, errorsmod.Wrap(types.ErrExpired, "sponsor expired")
	}
	if msg.SpendLimitUpokd <= 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "spend limit must be positive")
	}
	// Audit F-11: outstanding (not-yet-consumed) allowances count against the
	// budget. Previously the sponsor could grant the full remaining budget
	// repeatedly to many grantees because SpentTotal only moves via
	// RecordUsage. available = budget − spent − (outstanding − this
	// grantee's existing allowance, which a re-grant replaces).
	outstanding, err := m.totalOutstanding(ctxSDK, sponsor.SponsorId)
	if err != nil {
		return nil, err
	}
	existingForGrantee, err := m.grantOutstanding(ctxSDK, sponsor.SponsorId, msg.GranteeAddress)
	if err != nil {
		return nil, err
	}
	available := sponsor.BudgetUpokd - sponsor.SpentTotalUpokd - (outstanding - existingForGrantee)
	if msg.SpendLimitUpokd > available {
		return nil, errorsmod.Wrap(types.ErrBudget, "spend limit exceeds remaining budget")
	}
	grantee, err := sdk.AccAddressFromBech32(msg.GranteeAddress)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	granter, err := sdk.AccAddressFromBech32(sponsor.AccountAddress)
	if err != nil {
		return nil, err
	}
	expiration := time.Unix(msg.ExpiresAtUnix, 0).UTC()
	if !expiration.After(ctxSDK.BlockTime()) {
		return nil, errorsmod.Wrap(types.ErrInvalid, "expires_at must be in the future")
	}
	allowance := &feegranttypes.BasicAllowance{
		SpendLimit: sdk.NewCoins(sdk.NewInt64Coin(types.BaseDenom, msg.SpendLimitUpokd)),
		Expiration: &expiration,
	}
	if err := m.feegrant.GrantAllowance(ctx, granter, grantee, allowance); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if err := m.setGrantOutstanding(ctxSDK, sponsor.SponsorId, msg.GranteeAddress, msg.SpendLimitUpokd); err != nil {
		return nil, err
	}
	sponsor.Grantees = appendUnique(sponsor.Grantees, msg.GranteeAddress)
	if err := m.setSponsor(ctxSDK, sponsor); err != nil {
		return nil, err
	}
	emit(ctxSDK, "sponsorship_granted",
		sdk.NewAttribute("sponsor_id", sponsor.SponsorId),
		sdk.NewAttribute("grantee", msg.GranteeAddress),
		sdk.NewAttribute("spend_limit", sdk.NewInt64Coin(types.BaseDenom, msg.SpendLimitUpokd).String()),
	)
	return &types.MsgGrantSponsorshipResponse{}, nil
}

func (m msgServer) RecordUsage(ctx context.Context, msg *types.MsgRecordUsage) (*types.MsgRecordUsageResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	sponsor, found, err := m.GetSponsor(ctxSDK, msg.SponsorId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.SponsorId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != sponsor.AccountAddress && msg.Signer != params.Authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only sponsor or authority may record usage")
	}
	if sponsor.Status != types.StatusActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "sponsor is not active")
	}
	if msg.AmountUpokd <= 0 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "amount must be positive")
	}
	// Audit F-11: usage recording is idempotent per tx_hash — the same usage
	// event cannot be recorded twice to inflate SpentTotal.
	if decoded, err := hex.DecodeString(msg.TxHash); err != nil || len(decoded) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalid, "tx_hash must be 32-byte hex")
	}
	if bz, err := m.storeService.OpenKVStore(ctxSDK).Get(types.UsageTxKey(sponsor.SponsorId, msg.TxHash)); err != nil {
		return nil, err
	} else if bz != nil {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "usage already recorded for tx_hash")
	}

	epoch := m.Epoch(ctxSDK)
	if sponsor.Epoch != epoch {
		sponsor.Epoch = epoch
		sponsor.SpentEpochUpokd = 0
	}
	// Overflow-safe comparisons (audit F-14): never form Spent+Amount raw.
	if sponsor.SpentEpochUpokd > sponsor.QuotaPerEpoch || msg.AmountUpokd > sponsor.QuotaPerEpoch-sponsor.SpentEpochUpokd {
		return nil, errorsmod.Wrap(types.ErrQuota, "epoch quota exceeded")
	}
	if sponsor.SpentTotalUpokd > sponsor.BudgetUpokd || msg.AmountUpokd > sponsor.BudgetUpokd-sponsor.SpentTotalUpokd {
		return nil, errorsmod.Wrap(types.ErrBudget, "budget exceeded")
	}
	sponsor.SpentTotalUpokd += msg.AmountUpokd
	sponsor.SpentEpochUpokd += msg.AmountUpokd
	if err := m.setSponsor(ctxSDK, sponsor); err != nil {
		return nil, err
	}

	usage, _, err := m.GetUsage(ctxSDK, sponsor.SponsorId, epoch)
	if err != nil {
		return nil, err
	}
	usage.SpentUpokd += msg.AmountUpokd
	usage.TxCount++
	if err := m.setUsage(ctxSDK, usage); err != nil {
		return nil, err
	}
	if err := m.storeService.OpenKVStore(ctxSDK).Set(types.UsageTxKey(sponsor.SponsorId, msg.TxHash), []byte{1}); err != nil {
		return nil, err
	}
	return &types.MsgRecordUsageResponse{}, nil
}

func (m msgServer) RevokeSponsor(ctx context.Context, msg *types.MsgRevokeSponsor) (*types.MsgRevokeSponsorResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	sponsor, found, err := m.GetSponsor(ctxSDK, msg.SponsorId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.SponsorId)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != sponsor.AccountAddress && msg.Signer != params.Authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only sponsor or authority may revoke")
	}
	if sponsor.Status == types.StatusRevoked {
		return &types.MsgRevokeSponsorResponse{}, nil
	}
	sponsor.Status = types.StatusRevoked
	if err := m.setSponsor(ctxSDK, sponsor); err != nil {
		return nil, err
	}
	granter, err := sdk.AccAddressFromBech32(sponsor.AccountAddress)
	if err != nil {
		return nil, err
	}
	for _, granteeStr := range sponsor.Grantees {
		grantee, err := sdk.AccAddressFromBech32(granteeStr)
		if err != nil {
			continue
		}
		// Best-effort: allowance may already be consumed or expired.
		_ = m.feegrant.RevokeAllowance(ctx, granter, grantee)
		// Clear the outstanding tracker so the budget accounting matches the
		// revoked allowances (audit F-11).
		_ = m.setGrantOutstanding(ctxSDK, sponsor.SponsorId, granteeStr, 0)
	}
	emit(ctxSDK, "sponsorship_revoked", sdk.NewAttribute("sponsor_id", sponsor.SponsorId))
	return &types.MsgRevokeSponsorResponse{}, nil
}

func appendUnique(list []string, item string) []string {
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
