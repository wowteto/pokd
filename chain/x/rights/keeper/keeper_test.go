package keeper_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	percanonical "github.com/pokd/pokd/per/canonical"
	pertypes "github.com/pokd/pokd/per/types"

	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/rights/keeper"
	"github.com/pokd/pokd/chain/x/rights/types"
)

var (
	authorityAddr  = addr(9)
	blockTime      = time.Unix(1_700_000_000, 0).UTC()
	testSettlement *mockSettlement
)

func addr(b byte) string {
	return sdk.AccAddress(bytes.Repeat([]byte{b}, 20)).String()
}

type mockIdentity struct {
	issuers     map[string]map[string]bool
	controllers map[string]map[string]bool
	payAddrs    map[string]string
	authority   string
}

func (m *mockIdentity) IsActiveIssuer(_ sdk.Context, did, profile string) (bool, error) {
	return m.issuers[did][profile], nil
}

func (m *mockIdentity) IsController(_ sdk.Context, did, address string) (bool, error) {
	return m.controllers[did][address], nil
}

func (m *mockIdentity) GetAuthority(_ sdk.Context) (string, error) {
	return m.authority, nil
}

func (m *mockIdentity) HasDid(_ sdk.Context, did string) (bool, error) {
	_, inIssuers := m.issuers[did]
	_, inControllers := m.controllers[did]
	return inIssuers || inControllers, nil
}

func (m *mockIdentity) MatchesPartyRef(_ sdk.Context, did, ref string) (bool, error) {
	if did != "" && ref == did {
		return true, nil
	}
	if m.payAddrs != nil && m.payAddrs[ref] == did {
		return true, nil
	}
	return false, nil
}

type mockSettlement struct {
	records map[string]*settlementtypes.SettlementRecord
	paused  bool
}

func (m *mockSettlement) IsPaused(_ sdk.Context) (bool, error) {
	return m.paused, nil
}

func (m *mockSettlement) GetSettlement(_ sdk.Context, id string) (*settlementtypes.SettlementRecord, bool, error) {
	r, ok := m.records[id]
	return r, ok, nil
}

func (m *mockSettlement) GetProvider(_ sdk.Context, id string) (*settlementtypes.ProviderRecord, bool, error) {
	if id == "mock-bank" {
		return &settlementtypes.ProviderRecord{ProviderId: "mock-bank", SignerAddress: authorityAddr, Status: "active", AdapterKind: "mock"}, true, nil
	}
	return nil, false, nil
}

func (m *mockSettlement) ConsumeSettlement(_ sdk.Context, id, consumerRef string) error {
	r, ok := m.records[id]
	if !ok {
		return settlementtypes.ErrNotFound
	}
	if r.ConsumedBy != "" && r.ConsumedBy != consumerRef {
		return settlementtypes.ErrState
	}
	r.ConsumedBy = consumerRef
	return nil
}

func newMockIdentity() *mockIdentity {
	return &mockIdentity{
		issuers: map[string]map[string]bool{
			"did:pokd:issuer1": {"core": true, "contract": true, "regulated": true},
		},
		controllers: map[string]map[string]bool{
			"did:pokd:issuer1": {addr(1): true},
			"did:pokd:holder1": {addr(3): true},
			"did:pokd:holder2": {addr(3): true},
			"did:pokd:holder3": {addr(3): true},
			"did:pokd:a1":      {addr(4): true},
			"did:pokd:a2":      {addr(5): true},
		},
		authority: authorityAddr,
	}
}

func setup(t *testing.T) (keeper.Keeper, sdk.Context, *mockIdentity) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: blockTime})
	encCfg := moduletestutil.MakeTestEncodingConfig()
	id := newMockIdentity()
	settle := &mockSettlement{records: map[string]*settlementtypes.SettlementRecord{
		"settle-ok":   {SettlementId: "settle-ok", RightsId: "", Status: "settled"},
		"settle-pend": {SettlementId: "settle-pend", RightsId: "", Status: "pending"},
	}}
	testSettlement = settle
	k := keeper.NewKeeper(ss, encCfg.Codec, id, settle)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{Params: &types.Params{Authority: authorityAddr}}))
	return k, ctx, id
}

func definition(t *testing.T, opts ...func(*pertypes.RightsDefinition)) ([]byte, *pertypes.RightsDefinition) {
	t.Helper()
	def := &pertypes.RightsDefinition{
		Protocol:        pertypes.ProtocolVersion,
		Issuer:          "did:pokd:issuer1",
		Holder:          pertypes.HolderRef{Kind: pertypes.HolderDID, Value: "did:pokd:holder1"},
		Category:        pertypes.CategoryContribution,
		Profile:         pertypes.ProfileCore,
		Permissions:     []pertypes.Permission{pertypes.PermissionView, pertypes.PermissionExercise, pertypes.PermissionTransfer, pertypes.PermissionDelegate},
		EffectiveFrom:   1_600_000_000,
		Transferability: pertypes.NonTransferable,
		Delegation:      pertypes.DelegationNone,
		Revocation:      pertypes.RevocationPolicy{Revokers: []string{"issuer", "holder"}},
		Jurisdiction:    pertypes.Jurisdiction{Country: "CH"},
		LegalDocument:   pertypes.LegalDocumentRef{Hash: bytes.Repeat([]byte{1}, 32), MediaType: "application/pdf"},
	}
	for _, opt := range opts {
		opt(def)
	}
	require.NoError(t, def.Validate())
	bz, err := percanonical.Encode(def)
	require.NoError(t, err)
	return bz, def
}

func issue(t *testing.T, srv types.MsgServer, ctx sdk.Context, signer string, defBz []byte) string {
	t.Helper()
	resp, err := srv.IssueRight(sdk.WrapSDKContext(ctx), &types.MsgIssueRight{Signer: signer, Definition: defBz})
	require.NoError(t, err)
	return resp.RightsId
}

func activate(t *testing.T, srv types.MsgServer, ctx sdk.Context, defBz []byte, seq uint64) {
	t.Helper()
	_, err := srv.ActivateRight(sdk.WrapSDKContext(ctx), &types.MsgActivateRight{Signer: addr(1), Definition: defBz, ActionSeq: seq})
	require.NoError(t, err)
}

func TestIssueRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, def := definition(t)

	resp, err := srv.IssueRight(sdk.WrapSDKContext(ctx), &types.MsgIssueRight{Signer: addr(1), Definition: defBz})
	require.NoError(t, err)
	require.Contains(t, resp.RightsId, "per:right:")

	rec, found, err := k.GetRight(ctx, resp.RightsId)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, def.Issuer, rec.Issuer)
	require.Equal(t, "issued", rec.State)
	require.Equal(t, uint64(0), rec.ActionSeq)
	require.Equal(t, def.Jurisdiction.Country, rec.JurisdictionCountry)

	_, err = srv.IssueRight(sdk.WrapSDKContext(ctx), &types.MsgIssueRight{Signer: addr(1), Definition: defBz})
	require.Error(t, err, "duplicate issuance")
}

func TestIssueRightAuthorization(t *testing.T) {
	k, ctx, id := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)

	_, err := srv.IssueRight(sdk.WrapSDKContext(ctx), &types.MsgIssueRight{Signer: addr(2), Definition: defBz})
	require.Error(t, err, "signer is not an issuer controller")

	id.issuers["did:pokd:issuer1"]["core"] = false
	_, err = srv.IssueRight(sdk.WrapSDKContext(ctx), &types.MsgIssueRight{Signer: addr(1), Definition: defBz})
	require.Error(t, err, "issuer is not active")
}

func TestActivateRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)

	activate(t, srv, ctx, defBz, 1)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "active", rec.State)
	require.Equal(t, uint64(1), rec.ActionSeq)

	_, err := srv.ActivateRight(sdk.WrapSDKContext(ctx), &types.MsgActivateRight{Signer: addr(1), Definition: defBz, ActionSeq: 1})
	require.Error(t, err, "replay")
}

func TestActivateBeforeEffectiveTime(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) { d.EffectiveFrom = blockTime.Unix() + 1000 })
	issue(t, srv, ctx, addr(1), defBz)

	_, err := srv.ActivateRight(srvContext(ctx), &types.MsgActivateRight{Signer: addr(1), Definition: defBz, ActionSeq: 1})
	require.Error(t, err)
}

func TestExerciseRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	_, err := srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(1), Definition: defBz, ActionSeq: 2})
	require.Error(t, err, "signer does not control holder")

	_, err = srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 2})
	require.NoError(t, err)

	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "approved", rec.State, "no approval rules auto-approves")
	require.NotEmpty(t, rec.ExerciseId)
}

func TestExerciseWithApprovals(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Approvals = []pertypes.ApprovalRule{{Threshold: 2, Approvers: []string{"did:pokd:a1", "did:pokd:a2"}, Scope: "exercise"}}
	})
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	_, err := srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 2})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "exercised", rec.State)

	_, err = srv.ApproveRight(srvContext(ctx), &types.MsgApproveRight{Signer: addr(4), Definition: defBz, ActionSeq: 3})
	require.NoError(t, err)
	rec, _, _ = k.GetRight(ctx, id)
	require.Equal(t, "exercised", rec.State, "one of two approvals")
	require.Equal(t, uint64(3), rec.ActionSeq)

	_, err = srv.ApproveRight(srvContext(ctx), &types.MsgApproveRight{Signer: addr(5), Definition: defBz, ActionSeq: 4})
	require.NoError(t, err)
	rec, _, _ = k.GetRight(ctx, id)
	require.Equal(t, "approved", rec.State)
}

func TestApproveUnauthorized(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Approvals = []pertypes.ApprovalRule{{Threshold: 1, Approvers: []string{"did:pokd:a1"}, Scope: "exercise"}}
	})
	issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)
	_, err := srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 2})
	require.NoError(t, err)

	_, err = srv.ApproveRight(srvContext(ctx), &types.MsgApproveRight{Signer: addr(3), Definition: defBz, ActionSeq: 3})
	require.Error(t, err)
}

func TestRevokeRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)

	_, err := srv.RevokeRight(srvContext(ctx), &types.MsgRevokeRight{Signer: addr(2), Definition: defBz, ActionSeq: 1})
	require.Error(t, err, "not a revoker")

	_, err = srv.RevokeRight(srvContext(ctx), &types.MsgRevokeRight{Signer: addr(1), Definition: defBz, ActionSeq: 1})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "revoked", rec.State)

	_, err = srv.RevokeRight(srvContext(ctx), &types.MsgRevokeRight{Signer: addr(1), Definition: defBz, ActionSeq: 2})
	require.Error(t, err, "terminal state")
}

func TestRevokeByHolder(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)

	_, err := srv.RevokeRight(srvContext(ctx), &types.MsgRevokeRight{Signer: addr(3), Definition: defBz, ActionSeq: 1})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "revoked", rec.State)
}

func TestComposeRights(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	def1, _ := definition(t, func(d *pertypes.RightsDefinition) { d.Holder.Value = "did:pokd:holder1" })
	def2, _ := definition(t, func(d *pertypes.RightsDefinition) { d.Holder.Value = "did:pokd:holder2" })
	id1 := issue(t, srv, ctx, addr(1), def1)
	id2 := issue(t, srv, ctx, addr(1), def2)

	// Composer must control every component's current holder (audit R3-13);
	// addr(3) controls both holder1 and holder2 in the mock identity.
	msg := &types.MsgComposeRights{
		Signer: addr(3),
		Components: []*types.CompositionComponent{
			{RightsId: id1, Definition: def1, ObligationHash: []byte{1}, SettlementRef: "bank-a"},
			{RightsId: id2, Definition: def2, ObligationHash: []byte{2}, SettlementRef: "bank-b"},
		},
	}
	resp, err := srv.ComposeRights(srvContext(ctx), msg)
	require.NoError(t, err)
	require.Contains(t, resp.AggregateId, "per:composition:")
	_, found, err := k.GetComposition(ctx, resp.AggregateId)
	require.NoError(t, err)
	require.True(t, found)

	// Cycle is rejected.
	msg.Edges = []*types.CompositionEdge{
		{From: id1, To: id2, Kind: "requires"},
		{From: id2, To: id1, Kind: "requires"},
	}
	_, err = srv.ComposeRights(srvContext(ctx), msg)
	require.Error(t, err)

	// Definition must match the claimed rights id.
	msg.Edges = nil
	msg.Components[0].Definition = def2
	_, err = srv.ComposeRights(srvContext(ctx), msg)
	require.Error(t, err)
}

func srvContext(ctx sdk.Context) context.Context {
	return sdk.WrapSDKContext(ctx)
}

func TestTransferRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Transferability = pertypes.FreeWithPolicy
	})
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	// Stranger cannot transfer.
	_, err := srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(2), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:holder2",
	})
	require.Error(t, err)

	// Unregistered new holder rejected.
	_, err = srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:ghost",
	})
	require.Error(t, err)

	// Current holder (addr3 controls holder1) transfers to holder2.
	_, err = srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:holder2",
	})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "did:pokd:holder2", rec.HolderRef)
	require.Equal(t, uint64(2), rec.ActionSeq)

	// Old holder can no longer exercise; new holder (also addr3 in mock) can.
	_, err = srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 3})
	require.NoError(t, err)
}

func TestTransferBlockedForNonTransferable(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t) // NonTransferable by default
	issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	_, err := srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:holder2",
	})
	require.Error(t, err)
}

func TestTransferMarketRight(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Classification = pertypes.ClassificationMarket
		d.Profile = pertypes.ProfileRegulated
		d.Category = pertypes.CategoryRevenue
		d.Transferability = pertypes.IssuerApproved
		d.Settlement = pertypes.SettlementRequirements{ProviderClass: "mock-bank", Currency: "USD", RequiresConfirmation: true}
	})
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	// Holder initiates transfer -> enters PendingTransferTo awaiting issuer approval.
	_, err := srv.TransferRight(srvContext(ctx), &types.MsgTransferRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2, NewHolderDid: "did:pokd:holder2",
	})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "did:pokd:holder2", rec.PendingTransferTo)

	// Issuer approves transfer -> completes handoff to holder2.
	_, err = srv.ApproveTransfer(srvContext(ctx), &types.MsgApproveTransfer{
		Signer: addr(1), RightsId: id, Approve: true,
	})
	require.NoError(t, err)
	rec, _, _ = k.GetRight(ctx, id)
	require.Equal(t, "did:pokd:holder2", rec.HolderRef)
	require.Empty(t, rec.PendingTransferTo)
}

func TestDelegateAndExercise(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t, func(d *pertypes.RightsDefinition) {
		d.Delegation = pertypes.DelegationScoped
	})
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	resp, err := srv.DelegateRight(srvContext(ctx), &types.MsgDelegateRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2,
		DelegateDid: "did:pokd:holder2", ExpiresAtHeight: 100,
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.DelegationId)

	// Delegate (addr3 also controls holder2 in mock) exercises.
	_, err = srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 3})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "approved", rec.State)
}

func TestSuspendResume(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)

	_, err := srv.SuspendRight(srvContext(ctx), &types.MsgSuspendRight{
		Signer: addr(3), Definition: defBz, ActionSeq: 2,
	})
	require.Error(t, err, "holder cannot suspend")

	_, err = srv.SuspendRight(srvContext(ctx), &types.MsgSuspendRight{
		Signer: addr(1), Definition: defBz, ActionSeq: 2,
	})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "suspended", rec.State)
	require.Equal(t, "active", rec.SuspendedFrom)

	_, err = srv.ResumeRight(srvContext(ctx), &types.MsgResumeRight{
		Signer: addr(1), Definition: defBz, ActionSeq: 3,
	})
	require.NoError(t, err)
	rec, _, _ = k.GetRight(ctx, id)
	require.Equal(t, "active", rec.State)
}

func TestSettleRightRequiresConfirmedSettlement(t *testing.T) {
	k, ctx, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	defBz, _ := definition(t)
	id := issue(t, srv, ctx, addr(1), defBz)
	activate(t, srv, ctx, defBz, 1)
	_, err := srv.ExerciseRight(srvContext(ctx), &types.MsgExerciseRight{Signer: addr(3), Definition: defBz, ActionSeq: 2})
	require.NoError(t, err)

	testSettlement.records["settle-ok"].RightsId = id
	testSettlement.records["settle-ok"].PayeeRef = "did:pokd:holder1"
	testSettlement.records["settle-pend"].RightsId = id
	testSettlement.records["settle-pend"].PayeeRef = "did:pokd:holder1"

	// Pending settlement cannot settle.
	_, err = srv.SettleRight(srvContext(ctx), &types.MsgSettleRight{
		Signer: authorityAddr, Definition: defBz, ActionSeq: 3, SettlementId: "settle-pend",
	})
	require.Error(t, err)

	// Non-authority cannot settle.
	_, err = srv.SettleRight(srvContext(ctx), &types.MsgSettleRight{
		Signer: addr(1), Definition: defBz, ActionSeq: 3, SettlementId: "settle-ok",
	})
	require.Error(t, err)

	_, err = srv.SettleRight(srvContext(ctx), &types.MsgSettleRight{
		Signer: authorityAddr, Definition: defBz, ActionSeq: 3, SettlementId: "settle-ok",
	})
	require.NoError(t, err)
	rec, _, _ := k.GetRight(ctx, id)
	require.Equal(t, "settled", rec.State)
}
