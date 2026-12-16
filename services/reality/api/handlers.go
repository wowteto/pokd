package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/pokd/pokd/services/reality/app"
	"github.com/pokd/pokd/services/reality/domain"
)

// Thin REST handlers: decode → app.Service → JSON. No business rules here.

func (s *Server) createObject(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var in domain.RealityObject
	if err := json.Unmarshal(raw, &in); err != nil {
		fail(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
		return
	}
	var generic map[string]any
	_ = json.Unmarshal(raw, &generic)
	if generic != nil {
		if _, ok := generic["latitude"]; ok {
			in.LocationPrecision = "coarse"
		}
		if _, ok := generic["longitude"]; ok {
			in.LocationPrecision = "coarse"
		}
	}
	out, err := s.App.CreateObject(r.Context(), actorID(r), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.App.ListObjects(r.Context(), app.ObjectFilter{
		Category: q.Get("category"), PrimaryType: q.Get("primary_type"),
		Status: q.Get("status"), RequesterID: actorID(r),
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"objects": out, "count": len(out)})
}

func (s *Server) getObject(w http.ResponseWriter, r *http.Request) {
	o, err := s.App.GetObject(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) createObjectVersion(w http.ResponseWriter, r *http.Request) {
	var patch struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		DataReference string `json:"data_reference"`
		ContentHash   string `json:"content_hash"`
		Format        string `json:"format"`
		MediaType     string `json:"media_type"`
	}
	if err := decodeJSON(r, &patch); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateObjectVersion(r.Context(), actorID(r), r.PathValue("id"), app.ObjectPatch{
		Title: patch.Title, Description: patch.Description, DataReference: patch.DataReference,
		ContentHash: patch.ContentHash, Format: patch.Format, MediaType: patch.MediaType,
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) publishObject(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.PublishObject(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) anchorObject(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.AnchorObject(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) listObjectOffers(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.ListObjectOffers(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": out, "count": len(out)})
}

func (s *Server) createOffer(w http.ResponseWriter, r *http.Request) {
	var in domain.Offer
	if err := decodeJSON(r, &in); err != nil {
		fail(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
		return
	}
	out, err := s.App.CreateOffer(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listOffers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.App.ListOffers(r.Context(), q.Get("status"), q.Get("object_id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": out, "count": len(out)})
}

func (s *Server) getOffer(w http.ResponseWriter, r *http.Request) {
	o, err := s.App.GetOffer(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) withdrawOffer(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.WithdrawOffer(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createQuote(w http.ResponseWriter, r *http.Request) {
	var in domain.Quote
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateQuote(r.Context(), r.PathValue("id"), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) getQuote(w http.ResponseWriter, r *http.Request) {
	q, err := s.App.GetQuote(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (s *Server) createDemand(w http.ResponseWriter, r *http.Request) {
	var in domain.Demand
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateDemand(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listDemands(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.ListDemands(r.Context(), actorID(r))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"demands": out, "count": len(out)})
}

func (s *Server) getDemand(w http.ResponseWriter, r *http.Request) {
	d, err := s.App.GetDemand(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) matchDemand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OfferID string `json:"offer_id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.OfferID == "" {
		fail(w, fmt.Errorf("%w: offer_id required", domain.ErrValidation))
		return
	}
	out, err := s.App.MatchDemand(r.Context(), r.PathValue("id"), req.OfferID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listDemandMatches(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.ListDemandMatches(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"matches": out, "count": len(out)})
}

func (s *Server) createRight(w http.ResponseWriter, r *http.Request) {
	var in domain.PERRight
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateRight(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listRights(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.App.ListRights(r.Context(), app.RightFilter{
		Beneficiary: q.Get("beneficiary"), SubjectObjectID: q.Get("subject_object_id"), Status: q.Get("status"),
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rights": out, "count": len(out)})
}

func (s *Server) getRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.App.GetRight(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) assignRight(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Beneficiary string `json:"beneficiary"`
		Actor       string `json:"actor"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	out, err := s.App.AssignRight(r.Context(), actor, r.PathValue("id"), req.Beneficiary)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) authorizeRight(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.AuthorizeRight(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) revokeRight(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.RevokeRight(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) exerciseRight(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Actor string `json:"actor"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	out, err := s.App.ExerciseRight(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) settleRight(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.SettleRight(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createAgent(w http.ResponseWriter, r *http.Request) {
	var in domain.Agent
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateAgent(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listAgents(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.ListAgents(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": out, "count": len(out)})
}

func (s *Server) getAgent(w http.ResponseWriter, r *http.Request) {
	a, err := s.App.GetAgent(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) getAgentPolicy(w http.ResponseWriter, r *http.Request) {
	a, err := s.App.GetAgent(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent_id": a.ID, "policy": a.Policy, "status": a.Status})
}

func (s *Server) updateAgentPolicy(w http.ResponseWriter, r *http.Request) {
	var pol domain.AgentPolicy
	if err := decodeJSON(r, &pol); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.UpdateAgentPolicy(r.Context(), actorID(r), r.PathValue("id"), pol)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) revokeAgent(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.RevokeAgent(r.Context(), actorID(r), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var req app.CreateOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	order, payReq, err := s.App.CreateOrder(r.Context(), actorID(r), req)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"order": order, "payment_request": payReq})
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.App.ListOrders(r.Context(), app.OrderFilter{
		BuyerID: q.Get("buyer_id"), AgentID: q.Get("agent_id"), Status: q.Get("status"),
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": out, "count": len(out)})
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	o, err := s.App.GetOrder(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) getReceipt(w http.ResponseWriter, r *http.Request) {
	o, err := s.App.Receipt(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"receipt_id":         o.ReceiptID,
		"order_id":           o.ID,
		"provider_reference": o.ProviderRef,
		"paid_price_minor":   o.PaidPriceMinor,
		"asking_price_minor": o.AskingPriceMinor,
		"currency":           o.Currency,
		"payment_state":      o.PaymentState,
		"note":               "Payment evidence recorded. POKD does not custody these funds; this receipt does not by itself prove off-chain settlement between buyer and provider.",
	})
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	providerID := r.PathValue("providerID")
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body")
		return
	}
	var conf domain.PaymentConfirmation
	if err := json.Unmarshal(body, &conf); err != nil {
		writeError(w, http.StatusBadRequest, "invalid confirmation JSON")
		return
	}
	order, err := s.App.HandlePaymentWebhook(r.Context(), providerID, body, r.Header.Get("X-POKD-Signature"), &conf)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order_id": order.ID, "payment_state": order.PaymentState, "receipt_id": order.ReceiptID})
}

func (s *Server) createFulfillment(w http.ResponseWriter, r *http.Request) {
	var req app.CreateFulfillmentRequest
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateFulfillment(r.Context(), actorID(r), req)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) getFulfillment(w http.ResponseWriter, r *http.Request) {
	f, err := s.App.GetFulfillment(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) ackFulfillment(w http.ResponseWriter, r *http.Request) {
	var req app.AckFulfillmentRequest
	_ = decodeJSON(r, &req)
	out, err := s.App.AckFulfillment(r.Context(), actorID(r), r.PathValue("id"), req)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createProof(w http.ResponseWriter, r *http.Request) {
	var in domain.Proof
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateProof(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) getProof(w http.ResponseWriter, r *http.Request) {
	p, err := s.App.GetProof(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) listProofs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.App.ListProofs(r.Context(), app.ProofFilter{
		SubjectID: q.Get("subject_id"), ContributorID: q.Get("contributor_id"),
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proofs": out, "count": len(out)})
}

func (s *Server) createDispute(w http.ResponseWriter, r *http.Request) {
	var in domain.Dispute
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.OpenDispute(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) getDispute(w http.ResponseWriter, r *http.Request) {
	d, err := s.App.GetDispute(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) resolveDispute(w http.ResponseWriter, r *http.Request) {
	var req app.ResolveDisputeRequest
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.ResolveDispute(r.Context(), actorID(r), r.PathValue("id"), req)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createBounty(w http.ResponseWriter, r *http.Request) {
	var in domain.Bounty
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.CreateBounty(r.Context(), &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) listBounties(w http.ResponseWriter, r *http.Request) {
	out, err := s.App.ListBounties(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bounties": out, "count": len(out)})
}

func (s *Server) getBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.App.GetBounty(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) claimBounty(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClaimantID string `json:"claimant_id"`
	}
	_ = decodeJSON(r, &req)
	out, err := s.App.ClaimBounty(r.Context(), req.ClaimantID, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) submitBounty(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClaimantID   string `json:"claimant_id"`
		EvidenceHash string `json:"evidence_hash"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.SubmitBounty(r.Context(), req.ClaimantID, r.PathValue("id"), req.EvidenceHash)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) acceptBounty(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Actor         string `json:"actor"`
		SettlementRef string `json:"settlement_reference"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	out, err := s.App.AcceptBounty(r.Context(), actor, r.PathValue("id"), req.SettlementRef)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) rejectBounty(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	out, err := s.App.RejectBounty(r.Context(), actor, r.PathValue("id"), req.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
