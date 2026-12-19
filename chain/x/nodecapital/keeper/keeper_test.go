package keeper_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttime "github.com/cometbft/cometbft/types/time"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	economicstypes "github.com/pokd/pokd/chain/x/economics/types"
	settlementtypes "github.com/pokd/pokd/chain/x/settlement/types"

	"github.com/pokd/pokd/chain/x/nodecapital/keeper"
	"github.com/pokd/pokd/chain/x/nodecapital/types"
)

var (
	authorityAddr = sdk.AccAddress(bytes.Repeat([]byte{9}, 20)).String()
	operatorAddr  = sdk.AccAddress(bytes.Repeat([]byte{1}, 20)).String()
	customerAddr  = sdk.AccAddress(bytes.Repeat([]byte{3}, 20)).String()
	supporterAddr = sdk.AccAddress(bytes.Repeat([]byte{4}, 20)).String()
	blockTime     = time.Unix(1_700_000_000, 0).UTC()
	hash32        = bytes.Repeat([]byte{0xAB}, 32)
)

type mockIdentity struct {
	controllers map[string]map[string]bool
	payAddrs    map[string]string
}

func (m *mockIdentity) IsController(_ sdk.Context, did, addr string) (bool, error) {
	return m.controllers[did][addr], nil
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

type mockEconomics struct {
	budgets  map[string]*economicstypes.BudgetRecord
	proofs   map[string]*economicstypes.ContributionProofRecord
	consumed map[string]string
}

func (m *mockEconomics) GetBudget(_ sdk.Context, id string) (*economicstypes.BudgetRecord, bool, error) {
	b, ok := m.budgets[id]
	return b, ok, nil
}

func (m *mockEconomics) GetProof(_ sdk.Context, id string) (*economicstypes.ContributionProofRecord, bool, error) {
	p, ok := m.proofs[id]
	return p, ok, nil
}

func (m *mockEconomics) IsProofConsumed(_ sdk.Context, proofID string) (string, bool, error) {
	c, ok := m.consumed[proofID]
	return c, ok, nil
}

func (m *mockEconomics) ConsumeProof(_ sdk.Context, proofID, consumerID string) error {
	if m.consumed == nil {
		m.consumed = map[string]string{}
	}
	m.consumed[proofID] = consumerID
	return nil
}

func (m *mockEconomics) SpendBudget(_ sdk.Context, budgetID string, amount int64) (*economicstypes.BudgetRecord, error) {
	b, ok := m.budgets[budgetID]
	if !ok {
		return nil, economicstypes.ErrNotFound
	}
	if amount <= 0 || b.SpentAmount > b.TotalAmount || amount > b.TotalAmount-b.SpentAmount {
		return nil, economicstypes.ErrBudget
	}
	b.SpentAmount += amount
	return b, nil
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

func setup(t *testing.T) (keeper.Keeper, sdk.Context, *mockEconomics, *mockSettlement) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ss := runtime.NewKVStoreService(key)
	testCtx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test"))
	ctx := testCtx.Ctx.WithBlockHeader(cmtproto.Header{Time: cmttime.Now(), Height: 10})
	ctx = ctx.WithBlockTime(blockTime)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	id := &mockIdentity{controllers: map[string]map[string]bool{
		"did:pokd:operator1":  {operatorAddr: true},
		"did:pokd:customer1":  {customerAddr: true},
		"did:pokd:supporter1": {supporterAddr: true},
	}}
	econ := &mockEconomics{
		budgets: map[string]*economicstypes.BudgetRecord{
			"budget1": {
				BudgetId: "budget1", HolderDid: "did:pokd:customer1", FundingSource: "enterprise_subscription",
				FundingEvidenceHash: hash32, Currency: "USD", TotalAmount: 100000, Status: "active",
			},
		},
		proofs: map[string]*economicstypes.ContributionProofRecord{
			"proof1": {ProofId: "proof1", Did: "did:pokd:operator1", Kind: "pomv", EvidenceHash: hash32},
		},
	}
	settle := &mockSettlement{records: map[string]*settlementtypes.SettlementRecord{
		"settle-1":    {SettlementId: "settle-1", Amount: 10000, Currency: "USD", Status: settlementtypes.SettlementSettled, PayerRef: "did:pokd:customer1", PayeeRef: "did:pokd:operator1"},
		"settle-pend": {SettlementId: "settle-pend", Amount: 10000, Currency: "USD", Status: settlementtypes.SettlementPending, PayerRef: "did:pokd:customer1", PayeeRef: "did:pokd:operator1"},
		"settle-loss": {SettlementId: "settle-loss", Amount: 1000, Currency: "USD", Status: settlementtypes.SettlementSettled, PayerRef: "did:pokd:customer1", PayeeRef: "did:pokd:operator1"},
	}}
	k := keeper.NewKeeper(ss, encCfg.Codec, id, econ, settle)
	require.NoError(t, k.InitGenesis(ctx, &types.GenesisState{Params: &types.Params{Authority: authorityAddr}}))
	return k, ctx, econ, settle
}

func wrap(ctx sdk.Context) context.Context { return sdk.WrapSDKContext(ctx) }

func registerNode(t *testing.T, srv types.MsgServer, ctx sdk.Context, nodeType string) {
	t.Helper()
	_, err := srv.RegisterNode(wrap(ctx), &types.MsgRegisterNode{
		Signer: operatorAddr, NodeId: "node1", OperatorDid: "did:pokd:operator1",
		NodeType: nodeType, Services: []string{"rpc"}, Region: "CH",
	})
	require.NoError(t, err)
}

func publishProject(t *testing.T, srv types.MsgServer, ctx sdk.Context, supportTypes []string, legalReview []byte) {
	t.Helper()
	_, err := srv.PublishProject(wrap(ctx), &types.MsgPublishProject{
		Signer: operatorAddr, ProjectId: "proj1", OperatorDid: "did:pokd:operator1", NodeId: "node1",
		NodeType:  types.NodeHome,
		TitleHash: hash32, EquipmentHash: hash32, BudgetAmount: 500000, Currency: "USD",
		UseOfFundsHash: hash32, OperationsPlanHash: hash32, ServiceCapacityHash: hash32,
		CustomerProofHash: hash32, OperatingCostHash: hash32, RiskDisclosureHash: hash32, ExitTermsHash: hash32,
		SupportTypes: supportTypes, LegalReviewHash: legalReview,
	})
	require.NoError(t, err)
}

func acceptedOrder(t *testing.T, srv types.MsgServer, ctx sdk.Context) {
	t.Helper()
	_, err := srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "order1", CustomerDid: "did:pokd:customer1", NodeId: "node1",
		ServiceType: "rpc", BudgetId: "budget1", Amount: 10000, Currency: "USD",
	})
	require.NoError(t, err)
	_, err = srv.AcceptOrder(wrap(ctx), &types.MsgAcceptOrder{Signer: operatorAddr, OrderId: "order1"})
	require.NoError(t, err)
	_, err = srv.CompleteOrder(wrap(ctx), &types.MsgCompleteOrder{Signer: operatorAddr, OrderId: "order1", ProofId: "proof1"})
	require.NoError(t, err)
	_, err = srv.AcceptDelivery(wrap(ctx), &types.MsgAcceptDelivery{Signer: customerAddr, OrderId: "order1"})
	require.NoError(t, err)
}

func TestRegisterNode(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)

	_, err := srv.RegisterNode(wrap(ctx), &types.MsgRegisterNode{
		Signer: customerAddr, NodeId: "node1", OperatorDid: "did:pokd:operator1", NodeType: types.NodeHome,
	})
	require.Error(t, err, "signer does not control operator")

	_, err = srv.RegisterNode(wrap(ctx), &types.MsgRegisterNode{
		Signer: operatorAddr, NodeId: "node1", OperatorDid: "did:pokd:operator1", NodeType: "castle",
	})
	require.Error(t, err, "invalid node type")

	registerNode(t, srv, ctx, types.NodeHome)
	n, found, err := k.GetNode(ctx, "node1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.NodeActive, n.Status)

	for _, nt := range []string{types.NodeMobile, types.NodeValidator, types.NodeEdge} {
		_, err := srv.RegisterNode(wrap(ctx), &types.MsgRegisterNode{
			Signer: operatorAddr, NodeId: "node-" + nt, OperatorDid: "did:pokd:operator1", NodeType: nt,
		})
		require.NoError(t, err, nt)
	}
}

func TestProjectDisclosureAndLegalGate(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)

	// Missing disclosure hash.
	_, err := srv.PublishProject(wrap(ctx), &types.MsgPublishProject{
		Signer: operatorAddr, ProjectId: "proj-bad", OperatorDid: "did:pokd:operator1", NodeId: "node1",
		NodeType: types.NodeHome, TitleHash: hash32, EquipmentHash: hash32,
		BudgetAmount: 1000, Currency: "USD", SupportTypes: []string{"A"},
	})
	require.Error(t, err)

	// Malformed non-empty legal review hash (must be empty or 32 bytes) is rejected.
	_, err = srv.PublishProject(wrap(ctx), &types.MsgPublishProject{
		Signer: operatorAddr, ProjectId: "proj-bad-legal", OperatorDid: "did:pokd:operator1", NodeId: "node1",
		NodeType:  types.NodeHome,
		TitleHash: hash32, EquipmentHash: hash32, BudgetAmount: 1000, Currency: "USD",
		UseOfFundsHash: hash32, OperationsPlanHash: hash32, ServiceCapacityHash: hash32,
		CustomerProofHash: hash32, OperatingCostHash: hash32, RiskDisclosureHash: hash32, ExitTermsHash: hash32,
		SupportTypes: []string{"C"}, LegalReviewHash: []byte{1, 2},
	})
	require.Error(t, err)

	// Type C without optional LegalReviewHash now publishes cleanly, and C with LegalReviewHash also publishes.
	publishProject(t, srv, ctx, []string{"A", "B", "C", "D"}, nil)
	_, err = srv.PublishProject(wrap(ctx), &types.MsgPublishProject{
		Signer: operatorAddr, ProjectId: "proj2", OperatorDid: "did:pokd:operator1", NodeId: "node1",
		NodeType:  types.NodeHome,
		TitleHash: hash32, EquipmentHash: hash32, BudgetAmount: 1000, Currency: "USD",
		UseOfFundsHash: hash32, OperationsPlanHash: hash32, ServiceCapacityHash: hash32,
		CustomerProofHash: hash32, OperatingCostHash: hash32, RiskDisclosureHash: hash32, ExitTermsHash: hash32,
		SupportTypes: []string{"C"}, LegalReviewHash: hash32,
	})
	require.NoError(t, err)

	p, found, err := k.GetProject(ctx, "proj1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, types.ProjectPublished, p.Status)
}

func TestSupportIntentGates(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	publishProject(t, srv, ctx, []string{"A", "B"}, nil)

	// Type C not offered by this project.
	_, err := srv.RecordSupportIntent(wrap(ctx), &types.MsgRecordSupportIntent{
		Signer: supporterAddr, IntentId: "int-c", ProjectId: "proj1", SupporterDid: "did:pokd:supporter1",
		SupportType: "C", Amount: 100, Currency: "USD", TermsHash: hash32,
	})
	require.Error(t, err)

	// Type A works.
	_, err = srv.RecordSupportIntent(wrap(ctx), &types.MsgRecordSupportIntent{
		Signer: supporterAddr, IntentId: "int-a", ProjectId: "proj1", SupporterDid: "did:pokd:supporter1",
		SupportType: "A", Amount: 100, Currency: "USD", TermsHash: hash32,
	})
	require.NoError(t, err)

	intents, err := k.GetIntentsByProject(ctx, "proj1")
	require.NoError(t, err)
	require.Len(t, intents, 1)
}

func TestOrderFlowAndRevenue(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	publishProject(t, srv, ctx, []string{"A", "B"}, nil)
	acceptedOrder(t, srv, ctx)

	// Gross 10000, cost 6000, reserve 1000 -> distributable 3000; 70/20 split works for published project.
	_, err := srv.RecordRevenue(wrap(ctx), &types.MsgRecordRevenue{
		Signer: customerAddr, RevenueId: "rev1", OrderId: "order1",
		GrossAmount: 10000, OperatingCost: 6000, Reserve: 1000, OperatorBps: 7000, BackerBps: 2000,
	})
	require.NoError(t, err)

	rev, found, err := k.GetRevenue(ctx, "rev1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(3000), rev.DistributableProfit)
	require.Equal(t, int64(2100), rev.OperatorShare)
	require.Equal(t, int64(600), rev.BackerShare)

	// Pending settlement is not enough (fresh setup; re-linking is forbidden).
	k2, ctx2, _, _ := setup(t)
	srv2 := keeper.NewMsgServerImpl(k2)
	registerNode(t, srv2, ctx2, types.NodeHome)
	acceptedOrder(t, srv2, ctx2)
	_, err = srv2.RecordRevenue(wrap(ctx2), &types.MsgRecordRevenue{
		Signer: customerAddr, RevenueId: "rev1", OrderId: "order1",
		GrossAmount: 10000, OperatingCost: 6000, Reserve: 1000, OperatorBps: 7000,
	})
	require.NoError(t, err)
	_, err = srv2.LinkRevenueSettlement(wrap(ctx2), &types.MsgLinkRevenueSettlement{
		Signer: authorityAddr, RevenueId: "rev1", SettlementId: "settle-pend",
	})
	require.NoError(t, err)
	_, err = srv2.MarkRevenueSettled(wrap(ctx2), &types.MsgMarkRevenueSettled{Signer: authorityAddr, RevenueId: "rev1"})
	require.Error(t, err, "pending settlement cannot settle revenue")

	// Settlement link + settle (main flow).
	_, err = srv.LinkRevenueSettlement(wrap(ctx), &types.MsgLinkRevenueSettlement{
		Signer: authorityAddr, RevenueId: "rev1", SettlementId: "settle-1",
	})
	require.NoError(t, err)
	_, err = srv.MarkRevenueSettled(wrap(ctx), &types.MsgMarkRevenueSettled{Signer: authorityAddr, RevenueId: "rev1"})
	require.NoError(t, err)

	rev, _, _ = k.GetRevenue(ctx, "rev1")
	require.Equal(t, types.RevenueSettled, rev.State)
}

func TestRevenueLossFloorAndBackerGate(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	// Legally reviewed project for this node enables backer shares.
	publishProject(t, srv, ctx, []string{"C"}, hash32)
	acceptedOrder(t, srv, ctx)

	// Loss: gross must equal order amount (10000, audit R3-06); costs exceed
	// gross -> distributable 0, shares 0.
	_, err := srv.RecordRevenue(wrap(ctx), &types.MsgRecordRevenue{
		Signer: customerAddr, RevenueId: "rev-loss", OrderId: "order1",
		GrossAmount: 10000, OperatingCost: 12000, Reserve: 500, OperatorBps: 5000, BackerBps: 3000,
	})
	require.NoError(t, err)
	rev, _, _ := k.GetRevenue(ctx, "rev-loss")
	require.Equal(t, int64(0), rev.DistributableProfit)
	require.Equal(t, int64(0), rev.OperatorShare)
	require.Equal(t, int64(0), rev.BackerShare)
}

func TestOrderRequiresFundedBudgetAndProof(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)

	// Unknown budget.
	_, err := srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "o-bad", CustomerDid: "did:pokd:customer1", NodeId: "node1",
		ServiceType: "rpc", BudgetId: "nope", Amount: 1, Currency: "USD",
	})
	require.Error(t, err)

	// Amount above remaining budget.
	_, err = srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "o-big", CustomerDid: "did:pokd:customer1", NodeId: "node1",
		ServiceType: "rpc", BudgetId: "budget1", Amount: 999999, Currency: "USD",
	})
	require.Error(t, err)

	_, err = srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "order1", CustomerDid: "did:pokd:customer1", NodeId: "node1",
		ServiceType: "rpc", BudgetId: "budget1", Amount: 10000, Currency: "USD",
	})
	require.NoError(t, err)
	_, err = srv.AcceptOrder(wrap(ctx), &types.MsgAcceptOrder{Signer: operatorAddr, OrderId: "order1"})
	require.NoError(t, err)

	// Unknown proof.
	_, err = srv.CompleteOrder(wrap(ctx), &types.MsgCompleteOrder{Signer: operatorAddr, OrderId: "order1", ProofId: "missing"})
	require.Error(t, err)
}

func TestExitedNodeCannotAccept(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)

	_, err := srv.CreateOrder(wrap(ctx), &types.MsgCreateOrder{
		Signer: customerAddr, OrderId: "order1", CustomerDid: "did:pokd:customer1", NodeId: "node1",
		ServiceType: "rpc", BudgetId: "budget1", Amount: 100, Currency: "USD",
	})
	require.NoError(t, err)

	_, err = srv.UpdateNodeStatus(wrap(ctx), &types.MsgUpdateNodeStatus{Signer: operatorAddr, NodeId: "node1", Status: types.NodeExited})
	require.NoError(t, err)

	_, err = srv.AcceptOrder(wrap(ctx), &types.MsgAcceptOrder{Signer: operatorAddr, OrderId: "order1"})
	require.Error(t, err)
}

func TestPerformanceAuthorityOnly(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)

	_, err := srv.UpdatePerformance(wrap(ctx), &types.MsgUpdatePerformance{
		Signer: operatorAddr, NodeId: "node1", UptimeBps: 9900,
	})
	require.Error(t, err, "operator cannot self-report")

	_, err = srv.UpdatePerformance(wrap(ctx), &types.MsgUpdatePerformance{
		Signer: authorityAddr, NodeId: "node1", UptimeBps: 15000,
	})
	require.Error(t, err, "bps out of range")

	_, err = srv.UpdatePerformance(wrap(ctx), &types.MsgUpdatePerformance{
		Signer: authorityAddr, NodeId: "node1",
		UptimeBps: 9900, LatencyMs: 40, AccuracyBps: 9950, TaskCompletionBps: 9800,
		SecurityBps: 9000, ReliabilityBps: 9700, CostEfficiencyBps: 8000, DisputesCount: 1,
	})
	require.NoError(t, err)

	perf, found, err := k.GetPerformance(ctx, "node1")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint32(9900), perf.UptimeBps)
}

func TestRevenueWithTax(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	acceptedOrder(t, srv, ctx)

	// Gross 10000 - cost 2000 - tax 1000 - reserve 1000 = 6000 distributable.
	_, err := srv.RecordRevenue(wrap(ctx), &types.MsgRecordRevenue{
		Signer: customerAddr, RevenueId: "rev-tax", OrderId: "order1",
		GrossAmount: 10000, OperatingCost: 2000, TaxAmount: 1000, Reserve: 1000, OperatorBps: 10000,
	})
	require.NoError(t, err)
	rev, found, err := k.GetRevenue(ctx, "rev-tax")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(6000), rev.DistributableProfit)
	require.Equal(t, int64(6000), rev.OperatorShare)
	require.Equal(t, int64(1000), rev.TaxAmount)
}

func TestGenesisRoundTrip(t *testing.T) {
	k, ctx, _, _ := setup(t)
	srv := keeper.NewMsgServerImpl(k)
	registerNode(t, srv, ctx, types.NodeHome)
	publishProject(t, srv, ctx, []string{"A"}, nil)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, exported.Nodes, 1)
	require.Len(t, exported.Projects, 1)

	k2, ctx2, _, _ := setup(t)
	require.NoError(t, k2.InitGenesis(ctx2, exported))
}
