package reality

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	adapters "github.com/pokd/pokd/services/settlement-adapters"
)

type testEnv struct {
	t    *testing.T
	srv  *httptest.Server
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	store := NewMemStore()
	pay := NewManualAdapter(map[string]string{"manual": "test-secret"})
	srv := NewServer(store, pay)
	srv.Chain = NewFakeAdapter("pokd-test")
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &testEnv{t: t, srv: ts, priv: priv, pub: pub}
}

func (e *testEnv) req(method, path string, body any, headers map[string]string) (int, map[string]any) {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		switch b := body.(type) {
		case []byte:
			rd = bytes.NewReader(b)
		case string:
			rd = strings.NewReader(b)
		default:
			bz, _ := json.Marshal(body)
			rd = bytes.NewReader(bz)
		}
	}
	r, _ := http.NewRequest(method, e.srv.URL+path, rd)
	r.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	_ = json.Unmarshal(data, &out)
	if resp.StatusCode >= 400 {
		e.t.Logf("%s %s -> %d %s", method, path, resp.StatusCode, string(data))
	}
	return resp.StatusCode, out
}

func didH(did string) map[string]string { return map[string]string{"X-POKD-DID": did} }

func (e *testEnv) mustObject(publisher, contentHash string) map[string]any {
	code, out := e.req("POST", "/api/v1/objects", map[string]any{
		"primary_type": "DataResource", "category": "C", "title": "grasp demo 1",
		"creator_id": publisher, "publisher_id": publisher,
		"content_hash": contentHash, "data_reference": "https://storage.example/obj1.mp4",
		"origin_type": "real", "privacy_class": "PUBLIC_METADATA", "media_type": "video/mp4",
	}, didH(publisher))
	if code != 201 {
		e.t.Fatalf("create object: %d %v", code, out)
	}
	return out
}

func (e *testEnv) signedOffer(objID, seller string, price int64) *Offer {
	o := &Offer{
		ID:       NewID("off"),
		ObjectID: objID, SellerID: seller, SellerAuthorityRef: "auth:" + seller,
		Version: 1, PricingModel: "FIXED", PriceMinor: price, Currency: "USD",
		BillingUnit: "per_video", LicenseTemplateID: "lic-training-v1",
		RightsGranted: []string{"TRAINING", "ACCESS"}, DeliveryMethod: "https_download",
		FulfillmentModel: "BUYER_ACKNOWLEDGED", Nonce: 7,
	}
	if err := SignOffer(o, e.priv); err != nil {
		e.t.Fatal(err)
	}
	return o
}

func (e *testEnv) mustOffer(objID, seller string, price int64) map[string]any {
	code, out := e.req("POST", "/api/v1/offers", e.signedOffer(objID, seller, price), didH(seller))
	if code != 201 {
		e.t.Fatalf("create offer: %d %v", code, out)
	}
	return out
}

// Full MVP user story (§19): register → offer → agent → right → order →
// webhook payment → delivery → PoF ack → PER ACTIVE → receipt.
func TestMVPLoop(t *testing.T) {
	e := newTestEnv(t)
	seller, buyer := "did:pokd:seller1", "did:pokd:buyer1"
	obj := e.mustObject(seller, "sha256:content1")
	oid := obj["id"].(string)
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/objects/%s/publish", oid), map[string]any{}, didH(seller)); code != 200 {
		t.Fatalf("publish %d", code)
	}
	offer := e.mustOffer(oid, seller, 1000)
	offID := offer["id"].(string)

	// Agent with policy.
	code, ag := e.req("POST", "/api/v1/agents", map[string]any{
		"owner_id": buyer, "name": "buyer-agent",
		"policy": map[string]any{"max_single_payment_minor": 5000, "daily_limit_minor": 20000,
			"allowed_currencies": []string{"USD"}, "allowed_categories": []string{"C"}},
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("agent %d %v", code, ag)
	}
	agentID := ag["id"].(string)

	// Right issued by seller (authority), assigned to buyer.
	code, right := e.req("POST", "/api/v1/rights", map[string]any{
		"issuer": seller, "subject_object_id": oid, "right_type": "TRAINING",
		"right_class": "PER_CONTRACT", "offer_id": offID,
	}, didH(seller))
	if code != 201 {
		t.Fatalf("right %d %v", code, right)
	}
	rightID := right["id"].(string)
	// offer_id is set server-side at order time; set for authority check via order flow.
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/rights/%s/assign", rightID), map[string]any{"beneficiary": buyer}, didH(seller)); code != 200 {
		t.Fatalf("assign %d", code)
	}

	// Order via agent.
	code, ordOut := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "agent_id": agentID, "offer_id": offID,
		"right_ids": []string{rightID}, "quantity": 1,
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("order %d %v", code, ordOut)
	}
	order := ordOut["order"].(map[string]any)
	orderID := order["id"].(string)

	// Receipt before payment must fail.
	if code, _ := e.req("GET", fmt.Sprintf("/api/v1/orders/%s/receipt", orderID), nil, nil); code != 409 {
		t.Fatalf("receipt before payment: want 409 got %d", code)
	}

	// Forged webhook.
	conf := PaymentConfirmation{OrderID: orderID, ProviderID: "manual", ProviderRef: "psp-1", Status: "succeeded", AmountMinor: 1000, Currency: "USD"}
	confBz, _ := json.Marshal(conf)
	badSig := hex.EncodeToString(adapters.ComputeWebhookSignature(confBz, "wrong-secret"))
	if code, _ := e.req("POST", "/webhooks/manual", confBz, map[string]string{"X-POKD-Signature": badSig}); code != 401 {
		t.Fatalf("forged webhook: want 401 got %d", code)
	}
	// Amount mismatch (valid sig over wrong amount).
	conf2 := conf
	conf2.AmountMinor = 999
	conf2.ProviderRef = "psp-2"
	bz2, _ := json.Marshal(conf2)
	sig2 := hex.EncodeToString(adapters.ComputeWebhookSignature(bz2, "test-secret"))
	if code, _ := e.req("POST", "/webhooks/manual", bz2, map[string]string{"X-POKD-Signature": sig2}); code != 400 {
		t.Fatalf("amount mismatch: want 400 got %d", code)
	}
	// Valid webhook.
	sig := hex.EncodeToString(adapters.ComputeWebhookSignature(confBz, "test-secret"))
	if code, out := e.req("POST", "/webhooks/manual", confBz, map[string]string{"X-POKD-Signature": sig}); code != 200 {
		t.Fatalf("webhook %d %v", code, out)
	}
	// Replay must be rejected.
	if code, _ := e.req("POST", "/webhooks/manual", confBz, map[string]string{"X-POKD-Signature": sig}); code != 409 {
		t.Fatalf("webhook replay: want 409 got %d", code)
	}

	// Paid but not delivered: right must NOT be ACTIVE (§5.3).
	code, rOut := e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if code != 200 || rOut["status"] == "ACTIVE" {
		t.Fatalf("right activated by payment alone: %d %v", code, rOut)
	}
	if rOut["payment_verified"] != true {
		t.Fatalf("payment_verified not set: %v", rOut)
	}

	// Delivery + buyer ack (BUYER_ACKNOWLEDGED model).
	code, ful := e.req("POST", "/api/v1/fulfillments", map[string]any{
		"order_id": orderID, "delivery_hash": "sha256:content1", "seller_id": seller,
		"delivery_method": "https_download",
	}, didH(seller))
	if code != 201 {
		t.Fatalf("fulfillment %d %v", code, ful)
	}
	if ful["status"] != "DELIVERED" {
		t.Fatalf("fulfillment status %v", ful["status"])
	}
	fulID := ful["id"].(string)
	code, ful2 := e.req("POST", fmt.Sprintf("/api/v1/fulfillments/%s/ack", fulID), map[string]any{"buyer_id": buyer}, didH(buyer))
	if code != 200 || ful2["status"] != "COMPLETED" {
		t.Fatalf("ack %d %v", code, ful2)
	}

	// Right now ACTIVE; exercise works.
	code, rOut = e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if rOut["status"] != "ACTIVE" {
		t.Fatalf("right not ACTIVE after PoF: %v", rOut)
	}
	if code, out := e.req("POST", fmt.Sprintf("/api/v1/rights/%s/exercise", rightID), map[string]any{}, didH(buyer)); code != 200 {
		t.Fatalf("exercise %d %v", code, out)
	}

	// Receipt available with evidence wording.
	code, rcpt := e.req("GET", fmt.Sprintf("/api/v1/orders/%s/receipt", orderID), nil, nil)
	if code != 200 || rcpt["paid_price_minor"].(float64) != 1000 {
		t.Fatalf("receipt %d %v", code, rcpt)
	}
	if !strings.Contains(fmt.Sprint(rcpt["note"]), "does not custody") {
		t.Fatalf("receipt note missing custody disclaimer: %v", rcpt)
	}
}

func TestOfferSignatureTamperAndMissingUnit(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	obj := e.mustObject(seller, "sha256:c1")
	o := e.signedOffer(obj["id"].(string), seller, 1000)
	o.PriceMinor = 1 // tamper after signing
	if code, _ := e.req("POST", "/api/v1/offers", o, didH(seller)); code != 400 {
		t.Fatalf("tampered offer: want 400 got %d", code)
	}
	o2 := e.signedOffer(obj["id"].(string), seller, 1000)
	o2.BillingUnit = ""
	if err := SignOffer(o2, e.priv); err != nil {
		t.Fatal(err)
	}
	if code, out := e.req("POST", "/api/v1/offers", o2, didH(seller)); code != 400 {
		t.Fatalf("missing billing unit: want 400 got %d %v", code, out)
	}
}

func TestObjectVersioningAndPrivacy(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	obj := e.mustObject(seller, "sha256:c1")
	oid := obj["id"].(string)
	code, v2 := e.req("POST", fmt.Sprintf("/api/v1/objects/%s/versions", oid),
		map[string]any{"title": "grasp demo 2", "content_hash": "sha256:c2"}, didH(seller))
	if code != 201 || v2["version"].(float64) != 2 || v2["supersedes_object_id"] != oid {
		t.Fatalf("version %d %v", code, v2)
	}
	_, old := e.req("GET", fmt.Sprintf("/api/v1/objects/%s", oid), nil, nil)
	if old["status"] != "SUPERSEDED" {
		t.Fatalf("old not superseded: %v", old)
	}
	// PII rejection.
	bad := map[string]any{
		"primary_type": "DataResource", "category": "A", "title": "x",
		"creator_id": seller, "publisher_id": seller, "content_hash": "h",
		"data_reference": "u", "email": "a@example.com",
	}
	if code, _ := e.req("POST", "/api/v1/objects", bad, didH(seller)); code != 400 {
		t.Fatalf("PII payload: want 400 got %d", code)
	}
	// Exact coordinates are reduced to coarse precision, never stored.
	loc := map[string]any{
		"primary_type": "DataResource", "category": "D", "title": "sensor",
		"creator_id": seller, "publisher_id": seller, "content_hash": "h2",
		"data_reference": "u2", "latitude": 39.9042, "longitude": 116.4074,
	}
	code, out := e.req("POST", "/api/v1/objects", loc, didH(seller))
	if code != 201 || out["location_precision"] != "coarse" {
		t.Fatalf("coarse location %d %v", code, out)
	}
	if _, present := out["latitude"]; present {
		t.Fatalf("exact latitude leaked: %v", out)
	}
}

func TestSyntheticLabelAndRegulatedRight(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	code, out := e.req("POST", "/api/v1/objects", map[string]any{
		"primary_type": "SimulationResource", "category": "G", "title": "sim",
		"creator_id": seller, "publisher_id": seller, "content_hash": "hsim",
		"data_reference": "u", "origin_type": "synthetic",
	}, didH(seller))
	if code != 201 || out["synthetic"] != true {
		t.Fatalf("synthetic %d %v", code, out)
	}
	objID := out["id"].(string)
	if code, _ := e.req("POST", "/api/v1/rights", map[string]any{
		"issuer": seller, "subject_object_id": objID, "right_type": "REVENUE",
		"right_class": "PER_REGULATED",
	}, didH(seller)); code != 403 {
		t.Fatalf("regulated right: want 403 got %d", code)
	}
}

func TestAgentPolicyEnforcement(t *testing.T) {
	e := newTestEnv(t)
	seller, buyer := "did:pokd:seller1", "did:pokd:buyer1"
	obj := e.mustObject(seller, "sha256:c1")
	offer := e.mustOffer(obj["id"].(string), seller, 1000)
	offID := offer["id"].(string)
	code, ag := e.req("POST", "/api/v1/agents", map[string]any{
		"owner_id": buyer, "name": "a",
		"policy": map[string]any{"max_single_payment_minor": 500},
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("agent %d %v", code, ag)
	}
	agentID := ag["id"].(string)
	// Over-limit order rejected.
	if code, _ := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "agent_id": agentID, "offer_id": offID, "quantity": 1,
	}, didH(buyer)); code != 403 {
		t.Fatalf("over-limit: want 403 got %d", code)
	}
	// Agent cannot raise own policy (no owner header).
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/agents/%s/authorize", agentID),
		map[string]any{"max_single_payment_minor": 999999}, didH("did:pokd:agent-itself")); code != 403 {
		t.Fatalf("self-escalation: want 403 got %d", code)
	}
	// Owner can.
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/agents/%s/authorize", agentID),
		map[string]any{"max_single_payment_minor": 5000}, didH(buyer)); code != 200 {
		t.Fatalf("owner policy update: want 200 got %d", code)
	}
}

func TestFulfillmentMismatchAndDispute(t *testing.T) {
	e := newTestEnv(t)
	seller, buyer := "did:pokd:seller1", "did:pokd:buyer1"
	// Reuse MVP helper flow inline (short version).
	obj := e.mustObject(seller, "sha256:c1")
	oid := obj["id"].(string)
	offer := e.mustOffer(oid, seller, 1000)
	offID := offer["id"].(string)
	code, right := e.req("POST", "/api/v1/rights", map[string]any{
		"issuer": seller, "subject_object_id": oid, "right_type": "TRAINING", "right_class": "PER_CORE",
	}, didH(seller))
	if code != 201 {
		t.Fatalf("right %d", code)
	}
	rightID := right["id"].(string)
	_, _ = e.req("POST", fmt.Sprintf("/api/v1/rights/%s/assign", rightID), map[string]any{"beneficiary": buyer}, didH(seller))
	code, ordOut := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "offer_id": offID, "right_ids": []string{rightID}, "quantity": 1,
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("order %d %v", code, ordOut)
	}
	orderID := ordOut["order"].(map[string]any)["id"].(string)
	conf := PaymentConfirmation{OrderID: orderID, ProviderID: "manual", ProviderRef: "psp-x", Status: "succeeded", AmountMinor: 1000, Currency: "USD"}
	bz, _ := json.Marshal(conf)
	sig := hex.EncodeToString(adapters.ComputeWebhookSignature(bz, "test-secret"))
	if code, _ := e.req("POST", "/webhooks/manual", bz, map[string]string{"X-POKD-Signature": sig}); code != 200 {
		t.Fatalf("webhook %d", code)
	}
	// Wrong delivery hash → REJECTED, right stays non-ACTIVE.
	code, ful := e.req("POST", "/api/v1/fulfillments", map[string]any{
		"order_id": orderID, "delivery_hash": "sha256:WRONG", "seller_id": seller,
	}, didH(seller))
	if code != 201 || ful["status"] != "REJECTED" {
		t.Fatalf("mismatch fulfillment %d %v", code, ful)
	}
	_, rOut := e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if rOut["status"] == "ACTIVE" {
		t.Fatalf("right activated despite failed delivery")
	}
	// Good delivery + ack, then dispute buyer-upheld → suspended then revoked.
	code, ful2 := e.req("POST", "/api/v1/fulfillments", map[string]any{
		"order_id": orderID, "delivery_hash": "sha256:c1", "seller_id": seller,
	}, didH(seller))
	fulID := ful2["id"].(string)
	_, _ = e.req("POST", fmt.Sprintf("/api/v1/fulfillments/%s/ack", fulID), map[string]any{"buyer_id": buyer}, didH(buyer))
	_, rOut = e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if rOut["status"] != "ACTIVE" {
		t.Fatalf("right should be ACTIVE before dispute: %v", rOut)
	}
	code, dsp := e.req("POST", "/api/v1/disputes", map[string]any{
		"target_type": "FULFILLMENT", "target_id": fulID, "opened_by": buyer, "reason_hash": "rh1",
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("dispute %d %v", code, dsp)
	}
	_, rOut = e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if rOut["status"] != "SUSPENDED" {
		t.Fatalf("right not suspended by dispute: %v", rOut)
	}
	code, res := e.req("POST", fmt.Sprintf("/api/v1/disputes/%s/resolve", dsp["id"].(string)),
		map[string]any{"outcome": "UPHOLD_BUYER", "refund_reference": "refund-1"}, didH(buyer))
	if code != 200 || res["status"] != "RESOLVED" {
		t.Fatalf("resolve %d %v", code, res)
	}
	_, rOut = e.req("GET", fmt.Sprintf("/api/v1/rights/%s", rightID), nil, nil)
	if rOut["status"] != "REVOKED" {
		t.Fatalf("buyer-upheld dispute should revoke: %v", rOut)
	}
	_, oOut := e.req("GET", fmt.Sprintf("/api/v1/orders/%s", orderID), nil, nil)
	if oOut["payment_state"] != "REFUNDED" {
		t.Fatalf("order not refunded: %v", oOut)
	}
}

func TestChainAdapterProfileD(t *testing.T) {
	ctx := context.Background()
	fake := NewFakeAdapter("pokd-test")
	if _, err := fake.GetCode(ctx, "0xabc"); !errors.Is(err, ErrEVMNotSupported) {
		t.Fatalf("fake GetCode err=%v", err)
	}
	if _, err := fake.Call(ctx, "0xabc", nil); !errors.Is(err, ErrEVMNotSupported) {
		t.Fatalf("fake Call err=%v", err)
	}
	if _, err := fake.EstimateGas(ctx, nil); !errors.Is(err, ErrEVMNotSupported) {
		t.Fatalf("fake EstimateGas err=%v", err)
	}
	cosmos := &CosmosAdapter{RPCURL: "http://127.0.0.1:1"}
	if _, err := cosmos.GetCode(ctx, "pokd1abc"); !errors.Is(err, ErrEVMNotSupported) {
		t.Fatalf("cosmos GetCode err=%v", err)
	}
	if id, err := fake.ChainID(ctx); err != nil || id != "pokd-test" {
		t.Fatalf("chain id %q %v", id, err)
	}
}

func TestIndexerReorg(t *testing.T) {
	store := NewMemStore()
	ix := NewIndexer(store)
	tx1 := &TxResult{Hash: "txA", Height: 5}
	reorg, err := ix.ApplyBlock(5, "hashA", []*TxResult{tx1})
	if err != nil || reorg {
		t.Fatalf("apply A reorg=%v err=%v", reorg, err)
	}
	reorg, err = ix.ApplyBlock(5, "hashB", []*TxResult{{Hash: "txB", Height: 5}})
	if err != nil || !reorg {
		t.Fatalf("apply B reorg=%v err=%v", reorg, err)
	}
	evts, _ := ix.Events()
	if len(evts) != 1 || evts[0].TxHash != "txB" || evts[0].Hash != "hashB" {
		t.Fatalf("events after reorg: %+v", evts)
	}
	cp, _ := store.Checkpoint()
	if cp.Height != 5 || cp.Hash != "hashB" {
		t.Fatalf("checkpoint %+v", cp)
	}
}

func TestIdempotencyRetry(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	body := map[string]any{
		"primary_type": "DataResource", "category": "A", "title": "idem",
		"creator_id": seller, "publisher_id": seller, "content_hash": "hi",
		"data_reference": "u",
	}
	h := map[string]string{"X-POKD-DID": seller, "Idempotency-Key": "k-1"}
	code1, out1 := e.req("POST", "/api/v1/objects", body, h)
	code2, out2 := e.req("POST", "/api/v1/objects", body, h)
	if code1 != 201 || code2 != 201 || out1["id"] != out2["id"] {
		t.Fatalf("idempotent retry: %d/%d %v %v", code1, code2, out1["id"], out2["id"])
	}
	body2 := map[string]any{
		"primary_type": "DataResource", "category": "B", "title": "different",
		"creator_id": seller, "publisher_id": seller, "content_hash": "hj",
		"data_reference": "u",
	}
	if code, _ := e.req("POST", "/api/v1/objects", body2, h); code != 409 {
		t.Fatalf("same key different payload: want 409 got %d", code)
	}
}

func TestAuthTokenRequired(t *testing.T) {
	store := NewMemStore()
	srv := NewServer(store, NewManualAdapter(map[string]string{"manual": "s"}))
	srv.Config.Token = "tok123"
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	e := &testEnv{t: t, srv: ts}
	if code, _ := e.req("GET", "/api/v1/objects", nil, nil); code != 401 {
		t.Fatalf("no token: want 401 got %d", code)
	}
	if code, _ := e.req("GET", "/api/v1/objects", nil, map[string]string{"X-POKD-Token": "tok123"}); code != 200 {
		t.Fatalf("with token: want 200 got %d", code)
	}
}

func TestBountyFundingHonestyAndDuplicate(t *testing.T) {
	e := newTestEnv(t)
	req1 := "did:pokd:req1"
	code, b1 := e.req("POST", "/api/v1/bounties", map[string]any{
		"requester_id": req1, "title": "collect grasps", "price_minor": 5000,
		"billing_unit": "per_demo", "currency": "USD",
	}, didH(req1))
	if code != 201 || b1["budget_status"] != "UNFUNDED" {
		t.Fatalf("unfunded bounty %d %v", code, b1)
	}
	code, b2 := e.req("POST", "/api/v1/bounties", map[string]any{
		"requester_id": req1, "title": "collect grasps 2", "funding_reference": "budget-1",
		"price_minor": 5000, "billing_unit": "per_demo", "currency": "USD",
	}, didH(req1))
	if code != 201 || b2["budget_status"] != "FUNDED" {
		t.Fatalf("funded bounty %d %v", code, b2)
	}
	b2id := b2["id"].(string)
	worker := "did:pokd:worker1"
	_, _ = e.req("POST", fmt.Sprintf("/api/v1/bounties/%s/claim", b2id), map[string]any{"claimant_id": worker}, didH(worker))
	code, sub := e.req("POST", fmt.Sprintf("/api/v1/bounties/%s/submit", b2id),
		map[string]any{"claimant_id": worker, "evidence_hash": "ev1"}, didH(worker))
	if code != 200 || sub["status"] != "SUBMITTED" {
		t.Fatalf("submit %d %v", code, sub)
	}
	code, acc := e.req("POST", fmt.Sprintf("/api/v1/bounties/%s/accept", b2id), map[string]any{"actor": req1}, didH(req1))
	if code != 200 || acc["status"] != "EARNED" {
		t.Fatalf("accept %d %v", code, acc)
	}
	// Rejection requires explicit reason.
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/bounties/%s/reject", b2id), map[string]any{}, didH(req1)); code != 400 {
		t.Fatalf("reject without reason: want 400 got %d", code)
	}
}

func TestPoUCPricingAndQuote(t *testing.T) {
	e := newTestEnv(t)
	seller, buyer := "did:pokd:seller1", "did:pokd:buyer1"
	obj := e.mustObject(seller, "sha256:c1")
	oid := obj["id"].(string)
	offer := e.mustOffer(oid, seller, 1000)
	offID := offer["id"].(string)
	code, proof := e.req("POST", "/api/v1/proofs", map[string]any{
		"contributor_id": buyer, "subject_id": offID, "proof_type": "POUC_PRICING",
		"evidence_hash": "ev-pricing-1",
	}, didH(buyer))
	if code != 201 || proof["status"] != "VERIFIED" {
		t.Fatalf("pouc pricing %d %v", code, proof)
	}
	notes := fmt.Sprint(proof["notes"])
	if !strings.Contains(notes, "NOT checked") || !strings.Contains(notes, "fairness") {
		t.Fatalf("fairness disclaimer missing: %s", notes)
	}
	// Duplicate evidence by same contributor rejected.
	if code, _ := e.req("POST", "/api/v1/proofs", map[string]any{
		"contributor_id": buyer, "subject_id": offID, "proof_type": "POU",
		"evidence_hash": "ev-pricing-1",
	}, didH(buyer)); code != 409 {
		t.Fatalf("duplicate proof: want 409 got %d", code)
	}
	// Quote flow: QUOTED offer + expired quote cannot be ordered.
	qo := e.signedOffer(oid, seller, 0)
	qo.PricingModel = "QUOTED"
	qo.Nonce = 8
	if err := SignOffer(qo, e.priv); err != nil {
		t.Fatal(err)
	}
	code, qoffer := e.req("POST", "/api/v1/offers", qo, didH(seller))
	if code != 201 {
		t.Fatalf("quoted offer %d %v", code, qoffer)
	}
	qoffID := qoffer["id"].(string)
	quote := &Quote{OfferID: qoffID, BuyerID: buyer, PriceMinor: 2500, Currency: "USD",
		ExpiresAt: time.Now().Add(-time.Hour).UTC()}
	if err := SignQuote(quote, e.priv); err != nil {
		t.Fatal(err)
	}
	code, qout := e.req("POST", fmt.Sprintf("/api/v1/offers/%s/quote", qoffID), quote, didH(seller))
	if code != 201 {
		t.Fatalf("quote %d %v", code, qout)
	}
	qid := qout["id"].(string)
	if code, _ := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "offer_id": qoffID, "quote_id": qid, "quantity": 1,
	}, didH(buyer)); code != 409 {
		t.Fatalf("expired quote order: want 409 got %d", code)
	}
}

func TestDemandMatchKinds(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	obj := e.mustObject(seller, "sha256:c1") // category C
	offer := e.mustOffer(obj["id"].(string), seller, 1000)
	offID := offer["id"].(string)
	code, dem := e.req("POST", "/api/v1/demands", map[string]any{
		"requester_id": "did:pokd:buyer9", "task_type": "TRAINING",
		"required_category": "C", "budget_minor": 2000, "currency": "USD", "quantity": 1,
	}, didH("did:pokd:buyer9"))
	if code != 201 {
		t.Fatalf("demand %d %v", code, dem)
	}
	code, m := e.req("POST", fmt.Sprintf("/api/v1/demands/%s/match", dem["id"].(string)),
		map[string]any{"offer_id": offID}, didH("did:pokd:buyer9"))
	if code != 201 || m["kind"] != "exact" {
		t.Fatalf("exact match %d %v", code, m)
	}
	code, dem2 := e.req("POST", "/api/v1/demands", map[string]any{
		"requester_id": "did:pokd:buyer9", "task_type": "TRAINING", "required_category": "F",
	}, didH("did:pokd:buyer9"))
	_, m2 := e.req("POST", fmt.Sprintf("/api/v1/demands/%s/match", dem2["id"].(string)),
		map[string]any{"offer_id": offID}, didH("did:pokd:buyer9"))
	if m2["kind"] != "requires_new_collection" {
		t.Fatalf("mismatch kind %v", m2)
	}
}

func TestWithdrawBlocksOrder(t *testing.T) {
	e := newTestEnv(t)
	seller := "did:pokd:seller1"
	obj := e.mustObject(seller, "sha256:c1")
	offer := e.mustOffer(obj["id"].(string), seller, 1000)
	offID := offer["id"].(string)
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/offers/%s/withdraw", offID), map[string]any{}, didH(seller)); code != 200 {
		t.Fatalf("withdraw %d", code)
	}
	if code, _ := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": "did:pokd:b1", "offer_id": offID, "quantity": 1,
	}, didH("did:pokd:b1")); code != 409 {
		t.Fatalf("order on withdrawn offer: want 409 got %d", code)
	}
}

func TestFileStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	fs, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	obj := &RealityObject{ID: "obj_x", Title: "persisted"}
	if err := fs.Put(KindObjects, obj.ID, obj); err != nil {
		t.Fatal(err)
	}
	fs2, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	var got RealityObject
	ok, err := fs2.Get(KindObjects, "obj_x", &got)
	if err != nil || !ok || got.Title != "persisted" {
		t.Fatalf("roundtrip ok=%v err=%v got=%+v", ok, err, got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("store file missing: %v", err)
	}
}
