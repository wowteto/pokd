package reality

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ---------- getters ----------

func (s *Server) getObjectByID(id string) (*RealityObject, error) {
	var o RealityObject
	ok, err := s.Store.Get(KindObjects, id, &o)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Server) getOfferByID(id string) (*Offer, error) {
	var o Offer
	ok, err := s.Store.Get(KindOffers, id, &o)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Server) getRightByID(id string) (*PERRight, error) {
	var o PERRight
	ok, err := s.Store.Get(KindRights, id, &o)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Server) getOrderByID(id string) (*Order, error) {
	var o Order
	ok, err := s.Store.Get(KindOrders, id, &o)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Server) getAgentByID(id string) (*Agent, error) {
	var o Agent
	ok, err := s.Store.Get(KindAgents, id, &o)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

// ---------- objects ----------

func (s *Server) createObject(w http.ResponseWriter, r *http.Request) {
	var in RealityObject
	// Peek generic body for exact-coordinate fields (never stored).
	raw, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(strings.NewReader(string(raw)))
	var generic map[string]any
	_ = json.Unmarshal(raw, &generic)
	if err := json.Unmarshal(raw, &in); err != nil {
		fail(w, fmt.Errorf("%w: %v", ErrValidation, err))
		return
	}
	if err := require(validCategories[in.Category], "category must be A..I"); err != nil {
		fail(w, err)
		return
	}
	if err := require(validPrimaryTypes[in.PrimaryType], "primary_type required and must be in taxonomy"); err != nil {
		fail(w, err)
		return
	}
	if in.PrivacyClass == "" {
		in.PrivacyClass = "PUBLIC_METADATA"
	}
	if err := require(validPrivacyClasses[in.PrivacyClass], "invalid privacy_class"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.ContentHash != "" && in.DataReference != "" && in.PublisherID != "", "content_hash, data_reference and publisher_id required"); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	in.ID = NewID("obj")
	in.SchemaVersion = "RO-1"
	if in.TaxonomyVersion == "" {
		in.TaxonomyVersion = "v1"
	}
	in.Synthetic = in.OriginType == "synthetic" || in.Category == "G"
	if generic != nil {
		if _, hasLat := generic["latitude"]; hasLat {
			in.LocationPrecision = "coarse"
		}
		if _, hasLon := generic["longitude"]; hasLon {
			in.LocationPrecision = "coarse"
		}
	}
	if in.LocationPrecision == "" {
		in.LocationPrecision = "coarse"
	}
	in.Status = "REGISTERED"
	in.Version = 1
	in.Finality = FinalityOffChainOK
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindObjects, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.PublisherID, "object.create", in.ID, r.Header.Get("Idempotency-Key"), in.Category)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	var objs []*RealityObject
	if err := s.Store.List(KindObjects, &objs); err != nil {
		fail(w, err)
		return
	}
	q := r.URL.Query()
	did := actorID(r)
	out := []*RealityObject{}
	for _, o := range objs {
		if c := q.Get("category"); c != "" && o.Category != c {
			continue
		}
		if c := q.Get("primary_type"); c != "" && o.PrimaryType != c {
			continue
		}
		if c := q.Get("status"); c != "" && o.Status != c {
			continue
		}
		if (o.PrivacyClass == "PRIVATE" || o.PrivacyClass == "RESTRICTED") && did != o.PublisherID && did != o.CreatorID {
			continue
		}
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"objects": out, "count": len(out)})
}

func (s *Server) getObject(w http.ResponseWriter, r *http.Request) {
	o, err := s.getObjectByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) createObjectVersion(w http.ResponseWriter, r *http.Request) {
	old, err := s.getObjectByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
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
	nw := *old
	nw.ID = NewID("obj")
	nw.Version = old.Version + 1
	nw.SupersedesObjectID = old.ID
	nw.Status = "REGISTERED"
	nw.Anchor = nil
	nw.Finality = FinalityOffChainOK
	now := s.now()
	nw.CreatedAt, nw.UpdatedAt = now, now
	if patch.Title != "" {
		nw.Title = patch.Title
	}
	if patch.Description != "" {
		nw.Description = patch.Description
	}
	if patch.DataReference != "" {
		nw.DataReference = patch.DataReference
	}
	if patch.ContentHash != "" {
		nw.ContentHash = patch.ContentHash
	}
	if patch.Format != "" {
		nw.Format = patch.Format
	}
	if patch.MediaType != "" {
		nw.MediaType = patch.MediaType
	}
	old.Status = "SUPERSEDED"
	old.UpdatedAt = now
	if err := s.Store.Put(KindObjects, old.ID, old); err != nil {
		fail(w, err)
		return
	}
	if err := s.Store.Put(KindObjects, nw.ID, &nw); err != nil {
		fail(w, err)
		return
	}
	s.audit(actorID(r), "object.version", nw.ID, r.Header.Get("Idempotency-Key"), "supersedes "+old.ID)
	writeJSON(w, http.StatusCreated, &nw)
}

func (s *Server) publishObject(w http.ResponseWriter, r *http.Request) {
	o, err := s.getObjectByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if o.Status != "REGISTERED" {
		fail(w, fmt.Errorf("%w: only REGISTERED objects can be published (now %s)", ErrConflict, o.Status))
		return
	}
	o.Status = "PUBLISHED"
	o.UpdatedAt = s.now()
	if err := s.Store.Put(KindObjects, o.ID, o); err != nil {
		fail(w, err)
		return
	}
	s.audit(actorID(r), "object.publish", o.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) listObjectOffers(w http.ResponseWriter, r *http.Request) {
	objID := r.PathValue("id")
	var offers []*Offer
	if err := s.Store.List(KindOffers, &offers); err != nil {
		fail(w, err)
		return
	}
	out := []*Offer{}
	for _, o := range offers {
		if o.ObjectID == objID {
			out = append(out, o)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": out, "count": len(out)})
}

// ---------- offers & quotes ----------

func (s *Server) createOffer(w http.ResponseWriter, r *http.Request) {
	var in Offer
	if err := decodeJSON(r, &in); err != nil {
		fail(w, fmt.Errorf("%w: %v", ErrValidation, err))
		return
	}
	obj, err := s.getObjectByID(in.ObjectID)
	if err != nil {
		fail(w, err)
		return
	}
	if err := require(validPricingModels[in.PricingModel], "pricing_model must be FIXED, PER_UNIT or QUOTED"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.BillingUnit != "", "billing_unit required: a price without a unit is invalid"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.Currency != "", "currency required"); err != nil {
		fail(w, err)
		return
	}
	if err := require(len(in.RightsGranted) > 0 || in.LicenseTemplateID != "", "rights scope required: a price without rights scope is incomplete"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.SellerID != "" && in.SellerAuthorityRef != "", "seller_id and seller_authority_reference required"); err != nil {
		fail(w, err)
		return
	}
	if in.PricingModel != "QUOTED" {
		if err := require(in.PriceMinor >= 0, "price_minor must be >= 0"); err != nil {
			fail(w, err)
			return
		}
	}
	if in.FulfillmentModel == "" {
		in.FulfillmentModel = "AUTOMATIC"
	}
	if err := require(validFulfillmentModels[in.FulfillmentModel], "invalid fulfillment_model"); err != nil {
		fail(w, err)
		return
	}
	if in.ID == "" {
		in.ID = NewID("off")
	}
	if in.Version == 0 {
		in.Version = 1
	}
	if err := VerifyOfferSignature(&in); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	in.Status = "ACTIVE"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindOffers, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	if obj.Status == "REGISTERED" || obj.Status == "PUBLISHED" {
		obj.Status = "OFFERED"
	}
	obj.OfferReferences = append(obj.OfferReferences, in.ID)
	obj.UpdatedAt = now
	_ = s.Store.Put(KindObjects, obj.ID, obj)
	s.audit(in.SellerID, "offer.create", in.ID, r.Header.Get("Idempotency-Key"), in.PricingModel)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) listOffers(w http.ResponseWriter, r *http.Request) {
	var offers []*Offer
	if err := s.Store.List(KindOffers, &offers); err != nil {
		fail(w, err)
		return
	}
	q := r.URL.Query()
	out := []*Offer{}
	for _, o := range offers {
		if st := q.Get("status"); st != "" && o.Status != st {
			continue
		}
		if oid := q.Get("object_id"); oid != "" && o.ObjectID != oid {
			continue
		}
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": out, "count": len(out)})
}

func (s *Server) getOffer(w http.ResponseWriter, r *http.Request) {
	o, err := s.getOfferByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) withdrawOffer(w http.ResponseWriter, r *http.Request) {
	o, err := s.getOfferByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if actor := actorID(r); actor != "" && actor != o.SellerID {
		fail(w, fmt.Errorf("%w: only the seller can withdraw", ErrForbidden))
		return
	}
	o.Status = "WITHDRAWN"
	o.UpdatedAt = s.now()
	if err := s.Store.Put(KindOffers, o.ID, o); err != nil {
		fail(w, err)
		return
	}
	s.audit(o.SellerID, "offer.withdraw", o.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, o)
}

const quoteDomain = "pokd/reality/quote/v1"

func quoteBytes(q *Quote) ([]byte, error) {
	bz, err := json.Marshal(map[string]any{
		"offer_id": q.OfferID, "buyer_id": q.BuyerID, "price_minor": q.PriceMinor,
		"currency": q.Currency, "expires_unix": q.ExpiresAt.Unix(),
	})
	if err != nil {
		return nil, err
	}
	return append([]byte(quoteDomain+"\n"), bz...), nil
}

// SignQuote signs a quote with the seller key (client helper, also used in tests).
func SignQuote(q *Quote, priv ed25519.PrivateKey) error {
	bz, err := quoteBytes(q)
	if err != nil {
		return err
	}
	q.Signature = hex.EncodeToString(ed25519.Sign(priv, bz))
	return nil
}

func (s *Server) createQuote(w http.ResponseWriter, r *http.Request) {
	offer, err := s.getOfferByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var in Quote
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	in.OfferID = offer.ID
	if err := require(in.BuyerID != "" && in.Currency != "" && !in.ExpiresAt.IsZero(), "buyer_id, currency and expires_at required"); err != nil {
		fail(w, err)
		return
	}
	pub, err := hex.DecodeString(offer.SignerPublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		fail(w, fmt.Errorf("%w: offer signer key invalid", ErrValidation))
		return
	}
	sig, err := hex.DecodeString(in.Signature)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), mustQuoteBytes(&in), sig) {
		fail(w, fmt.Errorf("%w: quote signature verification failed", ErrValidation))
		return
	}
	in.ID = NewID("quo")
	in.CreatedAt = s.now()
	if err := s.Store.Put(KindQuotes, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(offer.SellerID, "quote.create", in.ID, r.Header.Get("Idempotency-Key"), offer.ID)
	writeJSON(w, http.StatusCreated, &in)
}

func mustQuoteBytes(q *Quote) []byte {
	bz, _ := quoteBytes(q)
	return bz
}

func (s *Server) getQuote(w http.ResponseWriter, r *http.Request) {
	var q Quote
	ok, err := s.Store.Get(KindQuotes, r.PathValue("id"), &q)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, &q)
}

// ---------- demands ----------

func (s *Server) createDemand(w http.ResponseWriter, r *http.Request) {
	var in Demand
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.RequesterID != "" && in.TaskType != "", "requester_id and task_type required"); err != nil {
		fail(w, err)
		return
	}
	if in.Visibility == "" {
		in.Visibility = "PUBLIC"
	}
	if in.BudgetMinor > 0 {
		in.FundingStatus = "FUNDED"
	} else {
		in.FundingStatus = "UNFUNDED"
	}
	now := s.now()
	in.ID = NewID("dem")
	in.Status = "PUBLISHED"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindDemands, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.RequesterID, "demand.create", in.ID, r.Header.Get("Idempotency-Key"), in.FundingStatus)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) listDemands(w http.ResponseWriter, r *http.Request) {
	var demands []*Demand
	if err := s.Store.List(KindDemands, &demands); err != nil {
		fail(w, err)
		return
	}
	did := actorID(r)
	out := []*Demand{}
	for _, d := range demands {
		if (d.Visibility == "PRIVATE" || d.Visibility == "RESTRICTED") && did != d.RequesterID {
			continue
		}
		out = append(out, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"demands": out, "count": len(out)})
}

func (s *Server) getDemand(w http.ResponseWriter, r *http.Request) {
	var d Demand
	ok, err := s.Store.Get(KindDemands, r.PathValue("id"), &d)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, &d)
}

func (s *Server) matchDemand(w http.ResponseWriter, r *http.Request) {
	var d Demand
	ok, err := s.Store.Get(KindDemands, r.PathValue("id"), &d)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	var req struct {
		OfferID string `json:"offer_id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.OfferID == "" {
		fail(w, fmt.Errorf("%w: offer_id required", ErrValidation))
		return
	}
	offer, err := s.getOfferByID(req.OfferID)
	if err != nil {
		fail(w, err)
		return
	}
	obj, err := s.getObjectByID(offer.ObjectID)
	if err != nil {
		fail(w, err)
		return
	}
	kind := "exact"
	var reasons []string
	catOK := d.RequiredCategory == "" || d.RequiredCategory == obj.Category
	if !catOK {
		kind = "requires_new_collection"
		reasons = append(reasons, fmt.Sprintf("category mismatch: demand %s vs object %s", d.RequiredCategory, obj.Category))
	} else if offer.MaximumQuantity > 0 && d.Quantity > offer.MaximumQuantity {
		kind = "partial"
		reasons = append(reasons, "quantity exceeds offer maximum")
	} else if d.BudgetMinor > 0 && offer.PriceMinor > d.BudgetMinor {
		kind = "compatible"
		reasons = append(reasons, "price exceeds demand budget")
	} else {
		reasons = append(reasons, "category, quantity and budget compatible")
	}
	m := &DemandMatch{ID: NewID("mat"), DemandID: d.ID, OfferID: offer.ID, Kind: kind, Reasons: reasons, CreatedAt: s.now()}
	if err := s.Store.Put(KindMatches, m.ID, m); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) listDemandMatches(w http.ResponseWriter, r *http.Request) {
	var matches []*DemandMatch
	if err := s.Store.List(KindMatches, &matches); err != nil {
		fail(w, err)
		return
	}
	out := []*DemandMatch{}
	for _, m := range matches {
		if m.DemandID == r.PathValue("id") {
			out = append(out, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"matches": out, "count": len(out)})
}

// ---------- rights ----------

func (s *Server) createRight(w http.ResponseWriter, r *http.Request) {
	var in PERRight
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(validRightClasses[in.RightClass], "right_class must be PER_CORE, PER_CONTRACT or PER_REGULATED"); err != nil {
		fail(w, err)
		return
	}
	if in.RightClass == "PER_REGULATED" {
		fail(w, fmt.Errorf("%w: PER_REGULATED issuance is disabled pending legal review", ErrForbidden))
		return
	}
	if err := require(in.Issuer != "" && in.SubjectObjectID != "" && in.RightType != "", "issuer, subject_object_id and right_type required"); err != nil {
		fail(w, err)
		return
	}
	if _, err := s.getObjectByID(in.SubjectObjectID); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	in.ID = NewID("rgt")
	in.Status = "CREATED"
	in.Finality = FinalityOffChainOK
	in.Version = 1
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindRights, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.Issuer, "right.create", in.ID, r.Header.Get("Idempotency-Key"), in.RightClass)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) listRights(w http.ResponseWriter, r *http.Request) {
	var rights []*PERRight
	if err := s.Store.List(KindRights, &rights); err != nil {
		fail(w, err)
		return
	}
	q := r.URL.Query()
	out := []*PERRight{}
	for _, x := range rights {
		if v := q.Get("beneficiary"); v != "" && x.Beneficiary != v {
			continue
		}
		if v := q.Get("subject_object_id"); v != "" && x.SubjectObjectID != v {
			continue
		}
		if v := q.Get("status"); v != "" && x.Status != v {
			continue
		}
		out = append(out, x)
	}
	writeJSON(w, http.StatusOK, map[string]any{"rights": out, "count": len(out)})
}

func (s *Server) getRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// maybeActivate enforces §5.3: payment + fulfillment required for ACTIVE.
func (s *Server) maybeActivate(x *PERRight) {
	if x.PaymentVerified && x.FulfillmentDone {
		if x.Status == "CREATED" || x.Status == "ASSIGNED" || x.Status == "VERIFIED" {
			x.Status = "ACTIVE"
		}
	}
}

func (s *Server) assignRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		Beneficiary string `json:"beneficiary"`
		Actor       string `json:"actor"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	if actor != "" && actor != x.Issuer {
		fail(w, fmt.Errorf("%w: only issuer can assign", ErrForbidden))
		return
	}
	if err := require(req.Beneficiary != "", "beneficiary required"); err != nil {
		fail(w, err)
		return
	}
	x.Beneficiary = req.Beneficiary
	if x.Status == "CREATED" {
		x.Status = "ASSIGNED"
	}
	s.maybeActivate(x)
	x.UpdatedAt = s.now()
	if err := s.Store.Put(KindRights, x.ID, x); err != nil {
		fail(w, err)
		return
	}
	s.audit(x.Issuer, "right.assign", x.ID, r.Header.Get("Idempotency-Key"), req.Beneficiary)
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) authorizeRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	// Authority condition: when linked to an offer, issuer must be the seller.
	if x.OfferID != "" {
		offer, err := s.getOfferByID(x.OfferID)
		if err != nil {
			fail(w, err)
			return
		}
		if x.Issuer != offer.SellerID {
			fail(w, fmt.Errorf("%w: issuer is not the offer seller (authority mismatch)", ErrForbidden))
			return
		}
	}
	if x.Status == "CREATED" || x.Status == "ASSIGNED" {
		x.Status = "VERIFIED"
	}
	s.maybeActivate(x)
	x.UpdatedAt = s.now()
	if err := s.Store.Put(KindRights, x.ID, x); err != nil {
		fail(w, err)
		return
	}
	s.audit(x.Issuer, "right.authorize", x.ID, r.Header.Get("Idempotency-Key"), x.Status)
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) revokeRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if x.Status == "SETTLED" {
		fail(w, fmt.Errorf("%w: settled rights cannot be revoked", ErrConflict))
		return
	}
	x.Status = "REVOKED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(KindRights, x.ID, x); err != nil {
		fail(w, err)
		return
	}
	s.audit(x.Issuer, "right.revoke", x.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) exerciseRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		Actor string `json:"actor"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	if actor != "" && x.Beneficiary != "" && actor != x.Beneficiary {
		fail(w, fmt.Errorf("%w: only beneficiary can exercise", ErrForbidden))
		return
	}
	if x.Status != "ACTIVE" {
		fail(w, fmt.Errorf("%w: right must be ACTIVE to exercise (now %s)", ErrConflict, x.Status))
		return
	}
	x.Status = "EXERCISED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(KindRights, x.ID, x); err != nil {
		fail(w, err)
		return
	}
	s.audit(x.Beneficiary, "right.exercise", x.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) settleRight(w http.ResponseWriter, r *http.Request) {
	x, err := s.getRightByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if x.Status != "EXERCISED" {
		fail(w, fmt.Errorf("%w: right must be EXERCISED to settle (now %s)", ErrConflict, x.Status))
		return
	}
	x.Status = "SETTLED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(KindRights, x.ID, x); err != nil {
		fail(w, err)
		return
	}
	s.audit(x.Issuer, "right.settle", x.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, x)
}

// ---------- agents ----------

func (s *Server) createAgent(w http.ResponseWriter, r *http.Request) {
	var in Agent
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.OwnerID != "" && in.Name != "", "owner_id and name required"); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	in.ID = NewID("agt")
	in.Status = "ACTIVE"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindAgents, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.OwnerID, "agent.create", in.ID, r.Header.Get("Idempotency-Key"), in.Name)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) listAgents(w http.ResponseWriter, r *http.Request) {
	var agents []*Agent
	if err := s.Store.List(KindAgents, &agents); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents, "count": len(agents)})
}

func (s *Server) getAgent(w http.ResponseWriter, r *http.Request) {
	a, err := s.getAgentByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) getAgentPolicy(w http.ResponseWriter, r *http.Request) {
	a, err := s.getAgentByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent_id": a.ID, "policy": a.Policy, "status": a.Status})
}

func (s *Server) updateAgentPolicy(w http.ResponseWriter, r *http.Request) {
	a, err := s.getAgentByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if actor := actorID(r); actor == "" || actor != a.OwnerID {
		fail(w, fmt.Errorf("%w: only the agent owner can update policy (agents cannot raise their own limits)", ErrForbidden))
		return
	}
	var pol AgentPolicy
	if err := decodeJSON(r, &pol); err != nil {
		fail(w, err)
		return
	}
	a.Policy = pol
	a.UpdatedAt = s.now()
	if err := s.Store.Put(KindAgents, a.ID, a); err != nil {
		fail(w, err)
		return
	}
	s.audit(a.OwnerID, "agent.policy", a.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) revokeAgent(w http.ResponseWriter, r *http.Request) {
	a, err := s.getAgentByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if actor := actorID(r); actor == "" || actor != a.OwnerID {
		fail(w, fmt.Errorf("%w: only the agent owner can revoke", ErrForbidden))
		return
	}
	a.Status = "REVOKED"
	a.UpdatedAt = s.now()
	if err := s.Store.Put(KindAgents, a.ID, a); err != nil {
		fail(w, err)
		return
	}
	s.audit(a.OwnerID, "agent.revoke", a.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, a)
}

// checkAgentPolicy enforces §6.3 on order creation.
func (s *Server) checkAgentPolicy(agent *Agent, total int64, currency, category string) error {
	if agent.Status != "ACTIVE" {
		return fmt.Errorf("%w: agent is not ACTIVE", ErrForbidden)
	}
	p := agent.Policy
	now := s.now()
	if p.ExpiresAt != nil && now.After(*p.ExpiresAt) {
		return fmt.Errorf("%w: agent policy expired", ErrForbidden)
	}
	if p.MaxSinglePaymentMinor > 0 && total > p.MaxSinglePaymentMinor {
		return fmt.Errorf("%w: exceeds maximumSinglePayment", ErrForbidden)
	}
	if len(p.AllowedCurrencies) > 0 && !containsStr(p.AllowedCurrencies, currency) {
		return fmt.Errorf("%w: currency not allowed for agent", ErrForbidden)
	}
	if len(p.AllowedCategories) > 0 && !containsStr(p.AllowedCategories, category) {
		return fmt.Errorf("%w: category not allowed for agent", ErrForbidden)
	}
	var orders []*Order
	if err := s.Store.List(KindOrders, &orders); err != nil {
		return err
	}
	var daySum, monthSum int64
	for _, o := range orders {
		if o.AgentID != agent.ID {
			continue
		}
		if o.Currency != currency {
			continue
		}
		if sameDay(o.CreatedAt, now) {
			daySum += o.AskingPriceMinor
		}
		if o.CreatedAt.Year() == now.Year() && o.CreatedAt.Month() == now.Month() {
			monthSum += o.AskingPriceMinor
		}
	}
	if p.DailyLimitMinor > 0 && daySum+total > p.DailyLimitMinor {
		return fmt.Errorf("%w: exceeds dailySpendingLimit", ErrForbidden)
	}
	if p.MonthlyLimitMinor > 0 && monthSum+total > p.MonthlyLimitMinor {
		return fmt.Errorf("%w: exceeds monthlySpendingLimit", ErrForbidden)
	}
	return nil
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// ---------- orders + webhook ----------

type createOrderRequest struct {
	BuyerID       string   `json:"buyer_id"`
	AgentID       string   `json:"agent_id,omitempty"`
	OfferID       string   `json:"offer_id"`
	QuoteID       string   `json:"quote_id,omitempty"`
	RightIDs      []string `json:"right_ids,omitempty"`
	Quantity      int64    `json:"quantity"`
	HumanApproved bool     `json:"human_approved,omitempty"`
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if err := require(req.BuyerID != "" && req.OfferID != "", "buyer_id and offer_id required"); err != nil {
		fail(w, err)
		return
	}
	offer, err := s.getOfferByID(req.OfferID)
	if err != nil {
		fail(w, err)
		return
	}
	if offer.Status != "ACTIVE" {
		fail(w, fmt.Errorf("%w: offer is not ACTIVE (%s)", ErrConflict, offer.Status))
		return
	}
	if offer.ExpiresAt != nil && s.now().After(*offer.ExpiresAt) {
		fail(w, fmt.Errorf("%w: offer expired", ErrConflict))
		return
	}
	obj, err := s.getObjectByID(offer.ObjectID)
	if err != nil {
		fail(w, err)
		return
	}
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	if offer.MinimumQuantity > 0 && qty < offer.MinimumQuantity {
		fail(w, fmt.Errorf("%w: quantity below offer minimum", ErrValidation))
		return
	}
	if offer.MaximumQuantity > 0 && qty > offer.MaximumQuantity {
		fail(w, fmt.Errorf("%w: quantity above offer maximum", ErrValidation))
		return
	}
	total := offer.PriceMinor
	if offer.PricingModel == "PER_UNIT" {
		total = offer.PriceMinor * qty
	}
	if req.QuoteID != "" {
		var quote Quote
		ok, err := s.Store.Get(KindQuotes, req.QuoteID, &quote)
		if err != nil || !ok {
			fail(w, fmt.Errorf("%w: quote not found", ErrNotFound))
			return
		}
		if s.now().After(quote.ExpiresAt) {
			fail(w, fmt.Errorf("%w: quote expired", ErrConflict))
			return
		}
		if quote.BuyerID != req.BuyerID || quote.Currency != offer.Currency {
			fail(w, fmt.Errorf("%w: quote buyer/currency mismatch", ErrValidation))
			return
		}
		total = quote.PriceMinor
	}
	if req.AgentID != "" {
		agent, err := s.getAgentByID(req.AgentID)
		if err != nil {
			fail(w, err)
			return
		}
		if err := s.checkAgentPolicy(agent, total, offer.Currency, obj.Category); err != nil {
			fail(w, err)
			return
		}
		p := agent.Policy
		if p.RequiredHumanApproval && p.ApprovalThresholdMinor > 0 && total > p.ApprovalThresholdMinor && !req.HumanApproved {
			fail(w, fmt.Errorf("%w: human approval required above threshold", ErrForbidden))
			return
		}
	}
	// Link rights (assignment preconditions).
	for _, rid := range req.RightIDs {
		right, err := s.getRightByID(rid)
		if err != nil {
			fail(w, err)
			return
		}
		if right.SubjectObjectID != offer.ObjectID {
			fail(w, fmt.Errorf("%w: right %s does not cover offer object", ErrValidation, rid))
			return
		}
		if right.Status != "ASSIGNED" && right.Status != "CREATED" && right.Status != "VERIFIED" {
			fail(w, fmt.Errorf("%w: right %s not assignable in status %s", ErrConflict, rid, right.Status))
			return
		}
	}
	now := s.now()
	order := &Order{
		ID: NewID("ord"), BuyerID: req.BuyerID, AgentID: req.AgentID,
		OfferID: offer.ID, ObjectID: offer.ObjectID, QuoteID: req.QuoteID,
		RightIDs: req.RightIDs, Quantity: qty,
		AskingPriceMinor: total, Currency: offer.Currency, BillingUnit: offer.BillingUnit,
		PaymentState: "PAYMENT_REQUIRED", Status: "CREATED",
		CreatedAt: now, UpdatedAt: now,
	}
	payReq, err := s.Payments.CreatePaymentRequest(r.Context(), order)
	if err != nil {
		fail(w, err)
		return
	}
	order.PaymentRef = payReq.ProviderRef
	if err := s.Store.Put(KindOrders, order.ID, order); err != nil {
		fail(w, err)
		return
	}
	for _, rid := range req.RightIDs {
		right, _ := s.getRightByID(rid)
		right.OrderID = order.ID
		right.OfferID = offer.ID
		_ = s.Store.Put(KindRights, rid, right)
	}
	order.Status = "PAYMENT_REQUIRED"
	_ = s.Store.Put(KindOrders, order.ID, order)
	s.audit(req.BuyerID, "order.create", order.ID, r.Header.Get("Idempotency-Key"), payReq.ProviderRef)
	writeJSON(w, http.StatusCreated, map[string]any{"order": order, "payment_request": payReq})
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	var orders []*Order
	if err := s.Store.List(KindOrders, &orders); err != nil {
		fail(w, err)
		return
	}
	q := r.URL.Query()
	out := []*Order{}
	for _, o := range orders {
		if v := q.Get("buyer_id"); v != "" && o.BuyerID != v {
			continue
		}
		if v := q.Get("agent_id"); v != "" && o.AgentID != v {
			continue
		}
		if v := q.Get("status"); v != "" && o.Status != v {
			continue
		}
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": out, "count": len(out)})
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	o, err := s.getOrderByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) getReceipt(w http.ResponseWriter, r *http.Request) {
	o, err := s.getOrderByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if o.PaymentState != "PAYMENT_SETTLED" && o.PaymentState != "PAYMENT_VERIFIED" {
		fail(w, fmt.Errorf("%w: no receipt before payment settles (state %s)", ErrConflict, o.PaymentState))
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
	ma, ok := s.Payments.(*ManualAdapter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "webhook adapter not configured")
		return
	}
	if err := ma.VerifyWebhookSignature(providerID, body, r.Header.Get("X-POKD-Signature")); err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	var conf PaymentConfirmation
	if err := json.Unmarshal(body, &conf); err != nil {
		writeError(w, http.StatusBadRequest, "invalid confirmation JSON")
		return
	}
	if conf.ProviderID == "" {
		conf.ProviderID = providerID
	}
	if conf.ProviderID != providerID {
		writeError(w, http.StatusUnauthorized, "provider mismatch")
		return
	}
	order, err := s.getOrderByID(conf.OrderID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if conf.AmountMinor != order.AskingPriceMinor || conf.Currency != order.Currency {
		writeError(w, http.StatusBadRequest, "amount/currency mismatch with order obligation")
		return
	}
	if err := ma.VerifyPayment(r.Context(), &conf); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrDuplicate) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	order.PaidPriceMinor = conf.AmountMinor
	order.ProviderRef = conf.ProviderRef
	order.PaymentRef = conf.ProviderRef
	order.PaymentState = "PAYMENT_SETTLED"
	order.ReceiptID = "rcpt_" + order.ID
	order.Status = "PAID"
	order.UpdatedAt = s.now()
	if err := s.Store.Put(KindOrders, order.ID, order); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, rid := range order.RightIDs {
		right, err := s.getRightByID(rid)
		if err != nil {
			continue
		}
		right.PaymentVerified = true
		s.maybeActivate(right)
		right.UpdatedAt = s.now()
		_ = s.Store.Put(KindRights, rid, right)
	}
	s.audit("provider:"+providerID, "payment.verified", order.ID, "", conf.ProviderRef)
	writeJSON(w, http.StatusOK, map[string]any{"order_id": order.ID, "payment_state": order.PaymentState, "receipt_id": order.ReceiptID})
}

// ---------- fulfillments ----------

func (s *Server) createFulfillment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID              string   `json:"order_id"`
		DeliveryHash         string   `json:"delivery_hash"`
		DeliveryMethod       string   `json:"delivery_method"`
		SellerID             string   `json:"seller_id"`
		SellerAttestation    string   `json:"seller_attestation"`
		VerifierAttestations []string `json:"verifier_attestations"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	order, err := s.getOrderByID(req.OrderID)
	if err != nil {
		fail(w, err)
		return
	}
	if order.PaymentState != "PAYMENT_SETTLED" && order.PaymentState != "PAYMENT_VERIFIED" {
		fail(w, fmt.Errorf("%w: fulfillment requires verified payment (state %s)", ErrConflict, order.PaymentState))
		return
	}
	offer, err := s.getOfferByID(order.OfferID)
	if err != nil {
		fail(w, err)
		return
	}
	obj, err := s.getObjectByID(order.ObjectID)
	if err != nil {
		fail(w, err)
		return
	}
	seller := req.SellerID
	if actor := actorID(r); actor != "" {
		seller = actor
	}
	if seller != "" && seller != offer.SellerID {
		fail(w, fmt.Errorf("%w: only the offer seller can attest delivery", ErrForbidden))
		return
	}
	if err := require(req.DeliveryHash != "", "delivery_hash required"); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	f := &Fulfillment{
		ID: NewID("ful"), OrderID: order.ID, OfferID: offer.ID, ObjectID: obj.ID,
		DeliveryHash: req.DeliveryHash, DeliveryMethod: req.DeliveryMethod,
		Model: offer.FulfillmentModel, SellerAttestation: req.SellerAttestation,
		VerifierAttestations: req.VerifierAttestations,
		CreatedAt:            now, UpdatedAt: now,
	}
	if req.DeliveryHash != obj.ContentHash {
		f.Status = "REJECTED"
		f.FailureReason = "delivery_hash does not match ordered content commitment"
	} else {
		switch offer.FulfillmentModel {
		case "AUTOMATIC":
			f.Status = "COMPLETED"
		case "INDEPENDENTLY_VERIFIED":
			if len(req.VerifierAttestations) > 0 {
				f.Status = "COMPLETED"
			} else {
				f.Status = "DELIVERED"
			}
		default: // BUYER_ACKNOWLEDGED, MILESTONE, USAGE_METERED
			f.Status = "DELIVERED"
		}
	}
	if err := s.Store.Put(KindFulfillments, f.ID, f); err != nil {
		fail(w, err)
		return
	}
	order.FulfillmentID = f.ID
	order.UpdatedAt = now
	_ = s.Store.Put(KindOrders, order.ID, order)
	if f.Status == "COMPLETED" {
		s.completeFulfillmentSideEffects(f, order)
	}
	s.audit(offer.SellerID, "fulfillment.create", f.ID, r.Header.Get("Idempotency-Key"), f.Status)
	writeJSON(w, http.StatusCreated, f)
}

func (s *Server) completeFulfillmentSideEffects(f *Fulfillment, order *Order) {
	for _, rid := range order.RightIDs {
		right, err := s.getRightByID(rid)
		if err != nil {
			continue
		}
		right.FulfillmentDone = true
		s.maybeActivate(right)
		right.UpdatedAt = s.now()
		_ = s.Store.Put(KindRights, rid, right)
	}
	if obj, err := s.getObjectByID(f.ObjectID); err == nil {
		if obj.Status == "OFFERED" {
			obj.Status = "LICENSED"
			obj.UpdatedAt = s.now()
			_ = s.Store.Put(KindObjects, obj.ID, obj)
		}
	}
	order.Status = "COMPLETED"
	order.UpdatedAt = s.now()
	_ = s.Store.Put(KindOrders, order.ID, order)
}

func (s *Server) getFulfillment(w http.ResponseWriter, r *http.Request) {
	var f Fulfillment
	ok, err := s.Store.Get(KindFulfillments, r.PathValue("id"), &f)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, &f)
}

func (s *Server) ackFulfillment(w http.ResponseWriter, r *http.Request) {
	var f Fulfillment
	ok, err := s.Store.Get(KindFulfillments, r.PathValue("id"), &f)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	var req struct {
		BuyerID     string   `json:"buyer_id"`
		VerifierIDs []string `json:"verifier_ids"`
	}
	_ = decodeJSON(r, &req)
	order, err := s.getOrderByID(f.OrderID)
	if err != nil {
		fail(w, err)
		return
	}
	switch f.Model {
	case "BUYER_ACKNOWLEDGED":
		buyer := req.BuyerID
		if a := actorID(r); a != "" {
			buyer = a
		}
		if buyer != "" && buyer != order.BuyerID {
			fail(w, fmt.Errorf("%w: only the buyer can acknowledge", ErrForbidden))
			return
		}
		f.BuyerAcknowledgment = true
	case "INDEPENDENTLY_VERIFIED":
		f.VerifierAttestations = append(f.VerifierAttestations, req.VerifierIDs...)
	default:
		// MILESTONE / USAGE_METERED / AUTOMATIC: ack completes with note.
		f.BuyerAcknowledgment = true
	}
	if f.Status == "DELIVERED" {
		f.Status = "COMPLETED"
	}
	f.UpdatedAt = s.now()
	if err := s.Store.Put(KindFulfillments, f.ID, &f); err != nil {
		fail(w, err)
		return
	}
	if f.Status == "COMPLETED" {
		s.completeFulfillmentSideEffects(&f, order)
	}
	s.audit(order.BuyerID, "fulfillment.ack", f.ID, r.Header.Get("Idempotency-Key"), f.Status)
	writeJSON(w, http.StatusOK, &f)
}

// ---------- proofs ----------

func (s *Server) createProof(w http.ResponseWriter, r *http.Request) {
	var in Proof
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(validProofTypes[in.ProofType], "proof_type must be POK, POI, POC, POV, POU or POUC_PRICING"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.ContributorID != "" && in.SubjectID != "" && in.EvidenceHash != "", "contributor_id, subject_id and evidence_hash required"); err != nil {
		fail(w, err)
		return
	}
	var proofs []*Proof
	_ = s.Store.List(KindProofs, &proofs)
	for _, p := range proofs {
		if p.ContributorID == in.ContributorID && p.EvidenceHash == in.EvidenceHash {
			fail(w, fmt.Errorf("%w: identical evidence already submitted by contributor", ErrDuplicate))
			return
		}
	}
	now := s.now()
	in.ID = NewID("prf")
	in.Status = "SUBMITTED"
	if in.ScoreVersion == "" {
		in.ScoreVersion = "v1"
	}
	in.CreatedAt, in.UpdatedAt = now, now
	if in.ProofType == "POUC_PRICING" {
		offer, err := s.getOfferByID(in.SubjectID)
		if err != nil {
			fail(w, err)
			return
		}
		var notes []string
		allOK := true
		if err := VerifyOfferSignature(offer); err != nil {
			notes = append(notes, "offer signature INVALID")
			allOK = false
		} else {
			notes = append(notes, "offer signature valid")
		}
		if offer.BillingUnit == "" {
			notes = append(notes, "billing unit MISSING")
			allOK = false
		} else {
			notes = append(notes, "billing unit present: "+offer.BillingUnit)
		}
		if len(offer.RightsGranted) == 0 && offer.LicenseTemplateID == "" {
			notes = append(notes, "rights scope MISSING")
			allOK = false
		} else {
			notes = append(notes, "rights scope present")
		}
		notes = append(notes, "checked: signature, unit completeness, rights completeness")
		notes = append(notes, "NOT checked: objective price fairness (PoUC-Pricing never certifies fairness)")
		in.Notes = notes
		if allOK {
			in.Status = "VERIFIED"
			in.Score = 1
		} else {
			in.Status = "REJECTED"
		}
	}
	if err := s.Store.Put(KindProofs, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.ContributorID, "proof.create", in.ID, r.Header.Get("Idempotency-Key"), in.ProofType)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) getProof(w http.ResponseWriter, r *http.Request) {
	var p Proof
	ok, err := s.Store.Get(KindProofs, r.PathValue("id"), &p)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, &p)
}

func (s *Server) listProofs(w http.ResponseWriter, r *http.Request) {
	var proofs []*Proof
	if err := s.Store.List(KindProofs, &proofs); err != nil {
		fail(w, err)
		return
	}
	q := r.URL.Query()
	out := []*Proof{}
	for _, p := range proofs {
		if v := q.Get("subject_id"); v != "" && p.SubjectID != v {
			continue
		}
		if v := q.Get("contributor_id"); v != "" && p.ContributorID != v {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	writeJSON(w, http.StatusOK, map[string]any{"proofs": out, "count": len(out)})
}

// ---------- disputes ----------

func (s *Server) createDispute(w http.ResponseWriter, r *http.Request) {
	var in Dispute
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.TargetType == "FULFILLMENT" || in.TargetType == "ORDER", "target_type must be FULFILLMENT or ORDER"); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.TargetID != "" && in.OpenedBy != "", "target_id and opened_by required"); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	in.ID = NewID("dsp")
	in.Status = "OPEN"
	in.CreatedAt, in.UpdatedAt = now, now
	if in.TargetType == "FULFILLMENT" {
		var f Fulfillment
		ok, err := s.Store.Get(KindFulfillments, in.TargetID, &f)
		if err != nil || !ok {
			fail(w, ErrNotFound)
			return
		}
		f.Status = "DISPUTED"
		f.UpdatedAt = now
		_ = s.Store.Put(KindFulfillments, f.ID, &f)
		if order, err := s.getOrderByID(f.OrderID); err == nil {
			for _, rid := range order.RightIDs {
				if right, err := s.getRightByID(rid); err == nil {
					right.PreDisputeStatus = right.Status
					right.Status = "SUSPENDED"
					right.UpdatedAt = now
					_ = s.Store.Put(KindRights, rid, right)
				}
			}
		}
	}
	if err := s.Store.Put(KindDisputes, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.OpenedBy, "dispute.create", in.ID, r.Header.Get("Idempotency-Key"), in.TargetID)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) getDispute(w http.ResponseWriter, r *http.Request) {
	var d Dispute
	ok, err := s.Store.Get(KindDisputes, r.PathValue("id"), &d)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, &d)
}

func (s *Server) resolveDispute(w http.ResponseWriter, r *http.Request) {
	var d Dispute
	ok, err := s.Store.Get(KindDisputes, r.PathValue("id"), &d)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		fail(w, err)
		return
	}
	var req struct {
		Outcome   string `json:"outcome"` // UPHOLD_SELLER|UPHOLD_BUYER
		RefundRef string `json:"refund_reference"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if err := require(req.Outcome == "UPHOLD_SELLER" || req.Outcome == "UPHOLD_BUYER", "outcome must be UPHOLD_SELLER or UPHOLD_BUYER"); err != nil {
		fail(w, err)
		return
	}
	now := s.now()
	d.Status = "RESOLVED"
	d.Outcome = req.Outcome
	d.RefundRef = req.RefundRef
	d.UpdatedAt = now
	if d.TargetType == "FULFILLMENT" {
		var f Fulfillment
		if ok, _ := s.Store.Get(KindFulfillments, d.TargetID, &f); ok {
			order, _ := s.getOrderByID(f.OrderID)
			if req.Outcome == "UPHOLD_SELLER" {
				f.Status = "COMPLETED"
			} else {
				f.Status = "REJECTED"
				f.FailureReason = "dispute upheld buyer"
				f.RefundRef = req.RefundRef
				if order != nil {
					if perr := s.Payments.ProcessRefund(r.Context(), order.ID, req.RefundRef); perr == nil {
						order.PaymentState = "REFUNDED"
						order.RefundRef = req.RefundRef
						order.UpdatedAt = now
						_ = s.Store.Put(KindOrders, order.ID, order)
					}
				}
			}
			f.UpdatedAt = now
			_ = s.Store.Put(KindFulfillments, f.ID, &f)
			if order != nil {
				for _, rid := range order.RightIDs {
					right, err := s.getRightByID(rid)
					if err != nil {
						continue
					}
					if req.Outcome == "UPHOLD_SELLER" {
						right.Status = right.PreDisputeStatus
						right.PreDisputeStatus = ""
						right.FulfillmentDone = true
						s.maybeActivate(right)
					} else {
						right.Status = "REVOKED"
						right.PreDisputeStatus = ""
					}
					right.UpdatedAt = now
					_ = s.Store.Put(KindRights, rid, right)
				}
				if req.Outcome == "UPHOLD_SELLER" {
					s.completeFulfillmentSideEffects(&f, order)
				}
			}
		}
	}
	if err := s.Store.Put(KindDisputes, d.ID, &d); err != nil {
		fail(w, err)
		return
	}
	s.audit(actorID(r), "dispute.resolve", d.ID, r.Header.Get("Idempotency-Key"), req.Outcome)
	writeJSON(w, http.StatusOK, &d)
}

// ---------- bounties ----------

func (s *Server) createBounty(w http.ResponseWriter, r *http.Request) {
	var in Bounty
	if err := decodeJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := require(in.RequesterID != "" && in.Title != "", "requester_id and title required"); err != nil {
		fail(w, err)
		return
	}
	// Funding honesty: FUNDED only with a funding reference.
	if in.FundingReference == "" {
		in.BudgetStatus = "UNFUNDED"
	} else {
		in.BudgetStatus = "FUNDED"
	}
	now := s.now()
	in.ID = NewID("bun")
	in.Status = "OPEN"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(KindBounties, in.ID, &in); err != nil {
		fail(w, err)
		return
	}
	s.audit(in.RequesterID, "bounty.create", in.ID, r.Header.Get("Idempotency-Key"), in.BudgetStatus)
	writeJSON(w, http.StatusCreated, &in)
}

func (s *Server) getBountyByID(id string) (*Bounty, error) {
	var b Bounty
	ok, err := s.Store.Get(KindBounties, id, &b)
	if err != nil || !ok {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (s *Server) listBounties(w http.ResponseWriter, r *http.Request) {
	var bounties []*Bounty
	if err := s.Store.List(KindBounties, &bounties); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bounties": bounties, "count": len(bounties)})
}

func (s *Server) getBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.getBountyByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) claimBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.getBountyByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		ClaimantID string `json:"claimant_id"`
	}
	_ = decodeJSON(r, &req)
	if b.Status != "OPEN" {
		fail(w, fmt.Errorf("%w: bounty not OPEN (now %s)", ErrConflict, b.Status))
		return
	}
	b.ClaimantID = req.ClaimantID
	b.Status = "CLAIMED"
	b.UpdatedAt = s.now()
	if err := s.Store.Put(KindBounties, b.ID, b); err != nil {
		fail(w, err)
		return
	}
	s.audit(req.ClaimantID, "bounty.claim", b.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) submitBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.getBountyByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		ClaimantID   string `json:"claimant_id"`
		EvidenceHash string `json:"evidence_hash"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if b.Status != "CLAIMED" {
		fail(w, fmt.Errorf("%w: bounty not CLAIMED (now %s)", ErrConflict, b.Status))
		return
	}
	if req.ClaimantID != "" && b.ClaimantID != "" && req.ClaimantID != b.ClaimantID {
		fail(w, fmt.Errorf("%w: claimant mismatch", ErrForbidden))
		return
	}
	var all []*Bounty
	_ = s.Store.List(KindBounties, &all)
	for _, other := range all {
		if other.ID != b.ID && other.ClaimantID == (req.ClaimantID) && other.SubmissionHash == req.EvidenceHash && req.EvidenceHash != "" {
			fail(w, fmt.Errorf("%w: duplicate submission evidence", ErrDuplicate))
			return
		}
	}
	b.SubmissionHash = req.EvidenceHash
	b.Status = "SUBMITTED"
	b.UpdatedAt = s.now()
	if err := s.Store.Put(KindBounties, b.ID, b); err != nil {
		fail(w, err)
		return
	}
	s.audit(req.ClaimantID, "bounty.submit", b.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) acceptBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.getBountyByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		Actor         string `json:"actor"`
		SettlementRef string `json:"settlement_reference"`
	}
	_ = decodeJSON(r, &req)
	actor := actorID(r)
	if actor == "" {
		actor = req.Actor
	}
	if actor != "" && actor != b.RequesterID {
		fail(w, fmt.Errorf("%w: only requester can accept", ErrForbidden))
		return
	}
	if b.Status != "SUBMITTED" {
		fail(w, fmt.Errorf("%w: bounty not SUBMITTED (now %s)", ErrConflict, b.Status))
		return
	}
	b.Status = "EARNED"
	b.SettlementRef = req.SettlementRef
	b.UpdatedAt = s.now()
	if err := s.Store.Put(KindBounties, b.ID, b); err != nil {
		fail(w, err)
		return
	}
	s.audit(b.RequesterID, "bounty.accept", b.ID, r.Header.Get("Idempotency-Key"), "")
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) rejectBounty(w http.ResponseWriter, r *http.Request) {
	b, err := s.getBountyByID(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &req)
	if err := require(req.Reason != "", "explicit rejection reason required"); err != nil {
		fail(w, err)
		return
	}
	b.Status = "REJECTED"
	b.RejectionReason = req.Reason
	b.UpdatedAt = s.now()
	if err := s.Store.Put(KindBounties, b.ID, b); err != nil {
		fail(w, err)
		return
	}
	s.audit(b.RequesterID, "bounty.reject", b.ID, r.Header.Get("Idempotency-Key"), req.Reason)
	writeJSON(w, http.StatusOK, b)
}
