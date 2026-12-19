package api

import (
	"fmt"
	"testing"
	"time"

	"github.com/pokd/pokd/services/reality/domain"
)

func TestRealitySecurityHardeningQuoteOfferHumanApprovalAndFailClosedAuth(t *testing.T) {
	e := newTestEnv(t)
	seller, buyer, attacker := "did:pokd:seller-h", "did:pokd:buyer-h", "did:pokd:attacker-h"

	objA := e.mustObject(seller, "sha256:obj-a")
	oidA := objA["id"].(string)
	e.req("POST", fmt.Sprintf("/api/v1/objects/%s/publish", oidA), map[string]any{}, didH(seller))
	offA := e.mustOffer(oidA, seller, 100)
	offAID := offA["id"].(string)

	objB := e.mustObject(seller, "sha256:obj-b")
	oidB := objB["id"].(string)
	e.req("POST", fmt.Sprintf("/api/v1/objects/%s/publish", oidB), map[string]any{}, didH(seller))
	offB := e.mustOffer(oidB, seller, 10000)
	offBID := offB["id"].(string)

	// Quote is issued for Offer A (100), not Offer B (10000).
	quote := &domain.Quote{OfferID: offAID, BuyerID: buyer, PriceMinor: 100, Currency: "USD", ExpiresAt: time.Now().UTC().Add(time.Hour)}
	if err := domain.SignQuote(quote, e.priv); err != nil {
		t.Fatal(err)
	}
	code, qout := e.req("POST", fmt.Sprintf("/api/v1/offers/%s/quote", offAID), quote, didH(seller))
	if code != 201 {
		t.Fatalf("create quote: %d %v", code, qout)
	}
	qid := qout["id"].(string)

	// Attacker tries applying Offer A's cheap quote to Offer B: must be rejected!
	if code, _ := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "offer_id": offBID, "quote_id": qid, "quantity": 1,
	}, didH(buyer)); code != 400 {
		t.Fatalf("cross-offer quote substitution: expected 400, got %d", code)
	}

	// Agent requiring owner human approval above 500 minor units.
	code, ag := e.req("POST", "/api/v1/agents", map[string]any{
		"owner_id": buyer, "name": "guarded-agent",
		"policy": map[string]any{
			"required_human_approval":  true,
			"approval_threshold_minor": 500,
			"max_single_payment_minor": 20000,
		},
	}, didH(buyer))
	if code != 201 {
		t.Fatalf("create agent: %d %v", code, ag)
	}
	agID := ag["id"].(string)

	// Non-owner setting human_approved=true in JSON must fail (403)!
	if code, _ := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "agent_id": agID, "offer_id": offBID, "quantity": 1, "human_approved": true,
	}, didH(attacker)); code != 403 {
		t.Fatalf("self-approved non-owner order: expected 403, got %d", code)
	}

	// Owner with human_approved=true succeeds!
	if code, out := e.req("POST", "/api/v1/orders", map[string]any{
		"buyer_id": buyer, "agent_id": agID, "offer_id": offBID, "quantity": 1, "human_approved": true,
	}, didH(buyer)); code != 201 {
		t.Fatalf("owner-approved order: expected 201, got %d %v", code, out)
	}

	// Right exercise & revoke fail closed without X-POKD-DID header.
	code, right := e.req("POST", "/api/v1/rights", map[string]any{
		"issuer": seller, "subject_object_id": oidA, "right_type": "TRAINING",
		"right_class": "PER_CONTRACT", "offer_id": offAID,
	}, didH(seller))
	if code != 201 {
		t.Fatalf("create right: %d %v", code, right)
	}
	rid := right["id"].(string)
	e.req("POST", fmt.Sprintf("/api/v1/rights/%s/assign", rid), map[string]any{"beneficiary": buyer}, didH(seller))
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/rights/%s/exercise", rid), map[string]any{"actor": buyer}, nil); code != 401 {
		t.Fatalf("exercise without X-POKD-DID header: expected 401, got %d", code)
	}
	if code, _ := e.req("POST", fmt.Sprintf("/api/v1/rights/%s/revoke", rid), map[string]any{}, didH(attacker)); code != 403 {
		t.Fatalf("revoke by attacker: expected 403, got %d", code)
	}
}
