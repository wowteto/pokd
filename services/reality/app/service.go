// Package app contains the Reality ecosystem application services: use-case
// orchestration over ports (store / chain / payment / event bus). It imports
// domain and ports only — never concrete adapters and never net/http — so
// every ecosystem entrypoint (REST, SDK, MCP, workers) shares one logic core.
package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/pokd/pokd/services/reality/domain"
	"github.com/pokd/pokd/services/reality/ports"
)

// Service is the application service composing all ecosystem ports.
type Service struct {
	Store    ports.Store
	Chain    ports.ChainAdapter // optional; nil = off-chain mode
	Payments ports.PaymentAdapter
	Anchor   ports.Anchor   // optional; nil = records stay off-chain / non-final
	Bus      ports.EventBus // optional; nil = publishing disabled
	Now      func() time.Time
}

func NewService(store ports.Store, payments ports.PaymentAdapter, bus ports.EventBus) *Service {
	return &Service{Store: store, Payments: payments, Bus: bus, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) publish(kind, actor, target, detail string) {
	if s.Bus == nil {
		return
	}
	_ = s.Bus.Publish(context.Background(), domain.Event{
		Kind: kind, Actor: actor, Target: target, Detail: detail, At: s.now(),
	})
}

func (s *Service) audit(actor, action, target, detail string) {
	_ = s.Store.AuditAdd(&domain.AuditEvent{
		ID: domain.NewID("aud"), Actor: actor, Action: action, Target: target, Detail: detail, At: s.now(),
	})
}

// ---------- typed getters ----------

func (s *Service) GetObject(id string) (*domain.RealityObject, error) {
	var o domain.RealityObject
	ok, err := s.Store.Get(domain.KindObjects, id, &o)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &o, nil
}

func (s *Service) GetOffer(id string) (*domain.Offer, error) {
	var o domain.Offer
	ok, err := s.Store.Get(domain.KindOffers, id, &o)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &o, nil
}

func (s *Service) GetQuote(id string) (*domain.Quote, error) {
	var q domain.Quote
	ok, err := s.Store.Get(domain.KindQuotes, id, &q)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &q, nil
}

func (s *Service) GetDemand(id string) (*domain.Demand, error) {
	var d domain.Demand
	ok, err := s.Store.Get(domain.KindDemands, id, &d)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &d, nil
}

func (s *Service) GetRight(id string) (*domain.PERRight, error) {
	var x domain.PERRight
	ok, err := s.Store.Get(domain.KindRights, id, &x)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &x, nil
}

func (s *Service) GetAgent(id string) (*domain.Agent, error) {
	var a domain.Agent
	ok, err := s.Store.Get(domain.KindAgents, id, &a)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &a, nil
}

func (s *Service) GetOrder(id string) (*domain.Order, error) {
	var o domain.Order
	ok, err := s.Store.Get(domain.KindOrders, id, &o)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &o, nil
}

func (s *Service) GetFulfillment(id string) (*domain.Fulfillment, error) {
	var f domain.Fulfillment
	ok, err := s.Store.Get(domain.KindFulfillments, id, &f)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &f, nil
}

func (s *Service) GetProof(id string) (*domain.Proof, error) {
	var p domain.Proof
	ok, err := s.Store.Get(domain.KindProofs, id, &p)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &p, nil
}

func (s *Service) GetDispute(id string) (*domain.Dispute, error) {
	var d domain.Dispute
	ok, err := s.Store.Get(domain.KindDisputes, id, &d)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &d, nil
}

func (s *Service) GetBounty(id string) (*domain.Bounty, error) {
	var b domain.Bounty
	ok, err := s.Store.Get(domain.KindBounties, id, &b)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &b, nil
}

// ---------- objects ----------

func (s *Service) CreateObject(ctx context.Context, actor string, in *domain.RealityObject) (*domain.RealityObject, error) {
	if err := domain.ValidateObject(in); err != nil {
		return nil, err
	}
	now := s.now()
	in.ID = domain.NewID("obj")
	in.SchemaVersion = "RO-1"
	if in.TaxonomyVersion == "" {
		in.TaxonomyVersion = "v1"
	}
	in.Synthetic = in.OriginType == "synthetic" || in.Category == "G"
	if in.LocationPrecision == "" {
		in.LocationPrecision = "coarse"
	}
	in.Status = "REGISTERED"
	in.Version = 1
	in.Finality = domain.FinalityOffChainOK
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindObjects, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.PublisherID, "object.create", in.ID, in.Category)
	s.publish(domain.EventObjectCreated, in.PublisherID, in.ID, in.Category)
	// Optional ecosystem anchoring: best-effort, never fails registration.
	// On failure the record honestly remains off-chain / non-final.
	if s.Anchor != nil {
		_ = s.tryAnchor(ctx, in, actor)
	}
	return in, nil
}

// tryAnchor commits the object through the anchor port and downgrades/upgrades
// the finality label to match reality: success = anchored with chain refs,
// failure = unchanged off-chain record plus audit/event evidence.
func (s *Service) tryAnchor(ctx context.Context, obj *domain.RealityObject, actor string) error {
	if s.Anchor == nil {
		return fmt.Errorf("%w: anchoring not configured", domain.ErrValidation)
	}
	intent := domain.AnchorIntent{
		SubjectID:     obj.ID,
		HolderDID:     obj.PublisherID,
		ContentHash:   obj.ContentHash,
		DataReference: obj.DataReference,
		MediaType:     obj.MediaType,
		Category:      obj.Category,
	}
	ref, err := s.Anchor.AnchorObject(ctx, intent)
	if err != nil {
		s.audit(actor, "object.anchor_failed", obj.ID, err.Error())
		s.publish(domain.EventObjectAnchorFailed, actor, obj.ID, err.Error())
		return err
	}
	obj.Anchor = ref
	obj.Finality = domain.FinalityAnchored
	obj.UpdatedAt = s.now()
	if perr := s.Store.Put(domain.KindObjects, obj.ID, obj); perr != nil {
		return perr
	}
	s.audit(actor, "object.anchor", obj.ID, ref.RightsID)
	s.publish(domain.EventObjectAnchored, actor, obj.ID, ref.RightsID)
	return nil
}

// AnchorObject anchors a previously registered object (idempotent: an already
// anchored object is returned unchanged).
func (s *Service) AnchorObject(ctx context.Context, actor, objectID string) (*domain.RealityObject, error) {
	obj, err := s.GetObject(objectID)
	if err != nil {
		return nil, err
	}
	if obj.Anchor != nil && obj.Finality == domain.FinalityAnchored {
		return obj, nil
	}
	if err := s.tryAnchor(ctx, obj, actor); err != nil {
		return nil, err
	}
	return obj, nil
}

type ObjectFilter struct {
	Category, PrimaryType, Status, RequesterID string
}

func (s *Service) ListObjects(ctx context.Context, f ObjectFilter) ([]*domain.RealityObject, error) {
	var objs []*domain.RealityObject
	if err := s.Store.List(domain.KindObjects, &objs); err != nil {
		return nil, err
	}
	out := []*domain.RealityObject{}
	for _, o := range objs {
		if f.Category != "" && o.Category != f.Category {
			continue
		}
		if f.PrimaryType != "" && o.PrimaryType != f.PrimaryType {
			continue
		}
		if f.Status != "" && o.Status != f.Status {
			continue
		}
		if (o.PrivacyClass == "PRIVATE" || o.PrivacyClass == "RESTRICTED") &&
			f.RequesterID != o.PublisherID && f.RequesterID != o.CreatorID {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

type ObjectPatch struct {
	Title, Description, DataReference, ContentHash, Format, MediaType string
}

func (s *Service) CreateObjectVersion(ctx context.Context, actor, oldID string, patch ObjectPatch) (*domain.RealityObject, error) {
	old, err := s.GetObject(oldID)
	if err != nil {
		return nil, err
	}
	nw := *old
	nw.ID = domain.NewID("obj")
	nw.Version = old.Version + 1
	nw.SupersedesObjectID = old.ID
	nw.Status = "REGISTERED"
	nw.Anchor = nil
	nw.Finality = domain.FinalityOffChainOK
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
	if err := s.Store.Put(domain.KindObjects, old.ID, old); err != nil {
		return nil, err
	}
	if err := s.Store.Put(domain.KindObjects, nw.ID, &nw); err != nil {
		return nil, err
	}
	s.audit(actor, "object.version", nw.ID, "supersedes "+old.ID)
	s.publish(domain.EventObjectSuperseded, actor, nw.ID, old.ID)
	return &nw, nil
}

func (s *Service) PublishObject(ctx context.Context, actor, id string) (*domain.RealityObject, error) {
	o, err := s.GetObject(id)
	if err != nil {
		return nil, err
	}
	if o.Status != "REGISTERED" {
		return nil, fmt.Errorf("%w: only REGISTERED objects can be published (now %s)", domain.ErrConflict, o.Status)
	}
	o.Status = "PUBLISHED"
	o.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindObjects, o.ID, o); err != nil {
		return nil, err
	}
	s.audit(actor, "object.publish", o.ID, "")
	s.publish(domain.EventObjectPublished, actor, o.ID, "")
	return o, nil
}

func (s *Service) ListObjectOffers(ctx context.Context, objectID string) ([]*domain.Offer, error) {
	var offers []*domain.Offer
	if err := s.Store.List(domain.KindOffers, &offers); err != nil {
		return nil, err
	}
	out := []*domain.Offer{}
	for _, o := range offers {
		if o.ObjectID == objectID {
			out = append(out, o)
		}
	}
	return out, nil
}

// ---------- offers & quotes ----------

func (s *Service) CreateOffer(ctx context.Context, in *domain.Offer) (*domain.Offer, error) {
	obj, err := s.GetObject(in.ObjectID)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidateOffer(in); err != nil {
		return nil, err
	}
	if in.ID == "" {
		in.ID = domain.NewID("off")
	}
	if in.Version == 0 {
		in.Version = 1
	}
	if err := domain.VerifyOfferSignature(in); err != nil {
		return nil, err
	}
	now := s.now()
	in.Status = "ACTIVE"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindOffers, in.ID, in); err != nil {
		return nil, err
	}
	if obj.Status == "REGISTERED" || obj.Status == "PUBLISHED" {
		obj.Status = "OFFERED"
	}
	obj.OfferReferences = append(obj.OfferReferences, in.ID)
	obj.UpdatedAt = now
	_ = s.Store.Put(domain.KindObjects, obj.ID, obj)
	s.audit(in.SellerID, "offer.create", in.ID, in.PricingModel)
	s.publish(domain.EventOfferCreated, in.SellerID, in.ID, in.PricingModel)
	return in, nil
}

func (s *Service) ListOffers(ctx context.Context, status, objectID string) ([]*domain.Offer, error) {
	var offers []*domain.Offer
	if err := s.Store.List(domain.KindOffers, &offers); err != nil {
		return nil, err
	}
	out := []*domain.Offer{}
	for _, o := range offers {
		if status != "" && o.Status != status {
			continue
		}
		if objectID != "" && o.ObjectID != objectID {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

func (s *Service) WithdrawOffer(ctx context.Context, actor, id string) (*domain.Offer, error) {
	o, err := s.GetOffer(id)
	if err != nil {
		return nil, err
	}
	if actor != "" && actor != o.SellerID {
		return nil, fmt.Errorf("%w: only the seller can withdraw", domain.ErrForbidden)
	}
	o.Status = "WITHDRAWN"
	o.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindOffers, o.ID, o); err != nil {
		return nil, err
	}
	s.audit(o.SellerID, "offer.withdraw", o.ID, "")
	s.publish(domain.EventOfferWithdrawn, o.SellerID, o.ID, "")
	return o, nil
}

func (s *Service) CreateQuote(ctx context.Context, offerID string, in *domain.Quote) (*domain.Quote, error) {
	offer, err := s.GetOffer(offerID)
	if err != nil {
		return nil, err
	}
	in.OfferID = offer.ID
	if in.BuyerID == "" || in.Currency == "" || in.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: buyer_id, currency and expires_at required", domain.ErrValidation)
	}
	if err := domain.VerifyQuoteSignature(in, offer.SignerPublicKey); err != nil {
		return nil, err
	}
	in.ID = domain.NewID("quo")
	in.CreatedAt = s.now()
	if err := s.Store.Put(domain.KindQuotes, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(offer.SellerID, "quote.create", in.ID, offer.ID)
	s.publish(domain.EventQuoteCreated, offer.SellerID, in.ID, offer.ID)
	return in, nil
}

// ---------- demands ----------

func (s *Service) CreateDemand(ctx context.Context, in *domain.Demand) (*domain.Demand, error) {
	if in.RequesterID == "" || in.TaskType == "" {
		return nil, fmt.Errorf("%w: requester_id and task_type required", domain.ErrValidation)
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
	in.ID = domain.NewID("dem")
	in.Status = "PUBLISHED"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindDemands, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.RequesterID, "demand.create", in.ID, in.FundingStatus)
	s.publish(domain.EventDemandCreated, in.RequesterID, in.ID, in.FundingStatus)
	return in, nil
}

func (s *Service) ListDemands(ctx context.Context, requesterID string) ([]*domain.Demand, error) {
	var demands []*domain.Demand
	if err := s.Store.List(domain.KindDemands, &demands); err != nil {
		return nil, err
	}
	out := []*domain.Demand{}
	for _, d := range demands {
		if (d.Visibility == "PRIVATE" || d.Visibility == "RESTRICTED") && requesterID != d.RequesterID {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *Service) MatchDemand(ctx context.Context, demandID, offerID string) (*domain.DemandMatch, error) {
	d, err := s.GetDemand(demandID)
	if err != nil {
		return nil, err
	}
	offer, err := s.GetOffer(offerID)
	if err != nil {
		return nil, err
	}
	obj, err := s.GetObject(offer.ObjectID)
	if err != nil {
		return nil, err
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
	m := &domain.DemandMatch{ID: domain.NewID("mat"), DemandID: d.ID, OfferID: offer.ID, Kind: kind, Reasons: reasons, CreatedAt: s.now()}
	if err := s.Store.Put(domain.KindMatches, m.ID, m); err != nil {
		return nil, err
	}
	s.publish(domain.EventDemandMatched, d.RequesterID, m.ID, kind)
	return m, nil
}

func (s *Service) ListDemandMatches(ctx context.Context, demandID string) ([]*domain.DemandMatch, error) {
	var matches []*domain.DemandMatch
	if err := s.Store.List(domain.KindMatches, &matches); err != nil {
		return nil, err
	}
	out := []*domain.DemandMatch{}
	for _, m := range matches {
		if m.DemandID == demandID {
			out = append(out, m)
		}
	}
	return out, nil
}

// ---------- rights ----------

// maybeActivate enforces §5.3: payment + fulfillment required for ACTIVE.
// Returns true when the status changed.
func (s *Service) maybeActivate(x *domain.PERRight) bool {
	if x.PaymentVerified && x.FulfillmentDone {
		if x.Status == "CREATED" || x.Status == "ASSIGNED" || x.Status == "VERIFIED" {
			x.Status = "ACTIVE"
			s.publish(domain.EventRightActivated, x.Issuer, x.ID, x.RightType)
			return true
		}
	}
	return false
}

func (s *Service) CreateRight(ctx context.Context, in *domain.PERRight) (*domain.PERRight, error) {
	if err := domain.ValidateRightClass(in.RightClass); err != nil {
		return nil, err
	}
	if in.Issuer == "" || in.SubjectObjectID == "" || in.RightType == "" {
		return nil, fmt.Errorf("%w: issuer, subject_object_id and right_type required", domain.ErrValidation)
	}
	if _, err := s.GetObject(in.SubjectObjectID); err != nil {
		return nil, err
	}
	now := s.now()
	in.ID = domain.NewID("rgt")
	in.Status = "CREATED"
	in.Finality = domain.FinalityOffChainOK
	in.Version = 1
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindRights, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.Issuer, "right.create", in.ID, in.RightClass)
	s.publish(domain.EventRightCreated, in.Issuer, in.ID, in.RightClass)
	return in, nil
}

type RightFilter struct{ Beneficiary, SubjectObjectID, Status string }

func (s *Service) ListRights(ctx context.Context, f RightFilter) ([]*domain.PERRight, error) {
	var rights []*domain.PERRight
	if err := s.Store.List(domain.KindRights, &rights); err != nil {
		return nil, err
	}
	out := []*domain.PERRight{}
	for _, x := range rights {
		if f.Beneficiary != "" && x.Beneficiary != f.Beneficiary {
			continue
		}
		if f.SubjectObjectID != "" && x.SubjectObjectID != f.SubjectObjectID {
			continue
		}
		if f.Status != "" && x.Status != f.Status {
			continue
		}
		out = append(out, x)
	}
	return out, nil
}

func (s *Service) AssignRight(ctx context.Context, actor, id, beneficiary string) (*domain.PERRight, error) {
	x, err := s.GetRight(id)
	if err != nil {
		return nil, err
	}
	if actor != "" && actor != x.Issuer {
		return nil, fmt.Errorf("%w: only issuer can assign", domain.ErrForbidden)
	}
	if beneficiary == "" {
		return nil, fmt.Errorf("%w: beneficiary required", domain.ErrValidation)
	}
	x.Beneficiary = beneficiary
	if x.Status == "CREATED" {
		x.Status = "ASSIGNED"
	}
	s.maybeActivate(x)
	x.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindRights, x.ID, x); err != nil {
		return nil, err
	}
	s.audit(x.Issuer, "right.assign", x.ID, beneficiary)
	s.publish(domain.EventRightAssigned, x.Issuer, x.ID, beneficiary)
	return x, nil
}

func (s *Service) AuthorizeRight(ctx context.Context, actor, id string) (*domain.PERRight, error) {
	x, err := s.GetRight(id)
	if err != nil {
		return nil, err
	}
	if x.OfferID != "" {
		offer, err := s.GetOffer(x.OfferID)
		if err != nil {
			return nil, err
		}
		if x.Issuer != offer.SellerID {
			return nil, fmt.Errorf("%w: issuer is not the offer seller (authority mismatch)", domain.ErrForbidden)
		}
	}
	if x.Status == "CREATED" || x.Status == "ASSIGNED" {
		x.Status = "VERIFIED"
	}
	s.maybeActivate(x)
	x.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindRights, x.ID, x); err != nil {
		return nil, err
	}
	s.audit(x.Issuer, "right.authorize", x.ID, x.Status)
	s.publish(domain.EventRightAuthorized, x.Issuer, x.ID, x.Status)
	return x, nil
}

func (s *Service) RevokeRight(ctx context.Context, actor, id string) (*domain.PERRight, error) {
	if actor == "" {
		return nil, fmt.Errorf("%w: actor DID required to revoke right", domain.ErrUnauthorized)
	}
	x, err := s.GetRight(id)
	if err != nil {
		return nil, err
	}
	if actor != x.Issuer {
		return nil, fmt.Errorf("%w: only issuer can revoke right", domain.ErrForbidden)
	}
	if x.Status == "SETTLED" {
		return nil, fmt.Errorf("%w: settled rights cannot be revoked", domain.ErrConflict)
	}
	x.Status = "REVOKED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindRights, x.ID, x); err != nil {
		return nil, err
	}
	s.audit(x.Issuer, "right.revoke", x.ID, "")
	s.publish(domain.EventRightRevoked, x.Issuer, x.ID, "")
	return x, nil
}

func (s *Service) ExerciseRight(ctx context.Context, actor, id string) (*domain.PERRight, error) {
	if actor == "" {
		return nil, fmt.Errorf("%w: actor DID required to exercise right", domain.ErrUnauthorized)
	}
	x, err := s.GetRight(id)
	if err != nil {
		return nil, err
	}
	if x.Beneficiary != "" && actor != x.Beneficiary {
		return nil, fmt.Errorf("%w: only beneficiary can exercise", domain.ErrForbidden)
	}
	if x.Status != "ACTIVE" {
		return nil, fmt.Errorf("%w: right must be ACTIVE to exercise (now %s)", domain.ErrConflict, x.Status)
	}
	x.Status = "EXERCISED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindRights, x.ID, x); err != nil {
		return nil, err
	}
	s.audit(x.Beneficiary, "right.exercise", x.ID, "")
	s.publish(domain.EventRightExercised, x.Beneficiary, x.ID, "")
	return x, nil
}

func (s *Service) SettleRight(ctx context.Context, actor, id string) (*domain.PERRight, error) {
	if actor == "" {
		return nil, fmt.Errorf("%w: actor DID required to settle right", domain.ErrUnauthorized)
	}
	x, err := s.GetRight(id)
	if err != nil {
		return nil, err
	}
	if actor != x.Issuer {
		return nil, fmt.Errorf("%w: only issuer can settle right", domain.ErrForbidden)
	}
	if x.Status != "EXERCISED" {
		return nil, fmt.Errorf("%w: right must be EXERCISED to settle (now %s)", domain.ErrConflict, x.Status)
	}
	x.Status = "SETTLED"
	x.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindRights, x.ID, x); err != nil {
		return nil, err
	}
	s.audit(x.Issuer, "right.settle", x.ID, "")
	s.publish(domain.EventRightSettled, x.Issuer, x.ID, "")
	return x, nil
}

// ---------- agents ----------

func (s *Service) CreateAgent(ctx context.Context, in *domain.Agent) (*domain.Agent, error) {
	if in.OwnerID == "" || in.Name == "" {
		return nil, fmt.Errorf("%w: owner_id and name required", domain.ErrValidation)
	}
	now := s.now()
	in.ID = domain.NewID("agt")
	in.Status = "ACTIVE"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindAgents, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.OwnerID, "agent.create", in.ID, in.Name)
	s.publish(domain.EventAgentCreated, in.OwnerID, in.ID, in.Name)
	return in, nil
}

func (s *Service) ListAgents(ctx context.Context) ([]*domain.Agent, error) {
	var agents []*domain.Agent
	if err := s.Store.List(domain.KindAgents, &agents); err != nil {
		return nil, err
	}
	return agents, nil
}

func (s *Service) UpdateAgentPolicy(ctx context.Context, actor, id string, pol domain.AgentPolicy) (*domain.Agent, error) {
	a, err := s.GetAgent(id)
	if err != nil {
		return nil, err
	}
	if actor == "" || actor != a.OwnerID {
		return nil, fmt.Errorf("%w: only the agent owner can update policy (agents cannot raise their own limits)", domain.ErrForbidden)
	}
	a.Policy = pol
	a.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindAgents, a.ID, a); err != nil {
		return nil, err
	}
	s.audit(a.OwnerID, "agent.policy", a.ID, "")
	s.publish(domain.EventAgentPolicyUpdated, a.OwnerID, a.ID, "")
	return a, nil
}

func (s *Service) RevokeAgent(ctx context.Context, actor, id string) (*domain.Agent, error) {
	a, err := s.GetAgent(id)
	if err != nil {
		return nil, err
	}
	if actor == "" || actor != a.OwnerID {
		return nil, fmt.Errorf("%w: only the agent owner can revoke", domain.ErrForbidden)
	}
	a.Status = "REVOKED"
	a.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindAgents, a.ID, a); err != nil {
		return nil, err
	}
	s.audit(a.OwnerID, "agent.revoke", a.ID, "")
	s.publish(domain.EventAgentRevoked, a.OwnerID, a.ID, "")
	return a, nil
}

func (s *Service) checkAgentPolicy(agent *domain.Agent, total int64, currency, category string) error {
	if agent.Status != "ACTIVE" {
		return fmt.Errorf("%w: agent is not ACTIVE", domain.ErrForbidden)
	}
	p := agent.Policy
	now := s.now()
	if p.ExpiresAt != nil && now.After(*p.ExpiresAt) {
		return fmt.Errorf("%w: agent policy expired", domain.ErrForbidden)
	}
	if p.MaxSinglePaymentMinor > 0 && total > p.MaxSinglePaymentMinor {
		return fmt.Errorf("%w: exceeds maximumSinglePayment", domain.ErrForbidden)
	}
	if len(p.AllowedCurrencies) > 0 && !containsStr(p.AllowedCurrencies, currency) {
		return fmt.Errorf("%w: currency not allowed for agent", domain.ErrForbidden)
	}
	if len(p.AllowedCategories) > 0 && !containsStr(p.AllowedCategories, category) {
		return fmt.Errorf("%w: category not allowed for agent", domain.ErrForbidden)
	}
	var orders []*domain.Order
	if err := s.Store.List(domain.KindOrders, &orders); err != nil {
		return err
	}
	var daySum, monthSum int64
	for _, o := range orders {
		if o.AgentID != agent.ID || o.Currency != currency {
			continue
		}
		if sameDay(o.CreatedAt, now) {
			daySum += o.AskingPriceMinor
		}
		if o.CreatedAt.Year() == now.Year() && o.CreatedAt.Month() == now.Month() {
			monthSum += o.AskingPriceMinor
		}
	}
	if p.DailyLimitMinor > 0 && (daySum > p.DailyLimitMinor || total > p.DailyLimitMinor-daySum) {
		return fmt.Errorf("%w: exceeds dailySpendingLimit", domain.ErrForbidden)
	}
	if p.MonthlyLimitMinor > 0 && (monthSum > p.MonthlyLimitMinor || total > p.MonthlyLimitMinor-monthSum) {
		return fmt.Errorf("%w: exceeds monthlySpendingLimit", domain.ErrForbidden)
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

// ---------- orders + payment confirmation ----------

type CreateOrderRequest struct {
	BuyerID       string   `json:"buyer_id"`
	AgentID       string   `json:"agent_id,omitempty"`
	OfferID       string   `json:"offer_id"`
	QuoteID       string   `json:"quote_id,omitempty"`
	RightIDs      []string `json:"right_ids,omitempty"`
	Quantity      int64    `json:"quantity"`
	HumanApproved bool     `json:"human_approved,omitempty"`
}

func (s *Service) CreateOrder(ctx context.Context, actor string, req CreateOrderRequest) (*domain.Order, *domain.PaymentRequest, error) {
	if s.Payments == nil {
		return nil, nil, fmt.Errorf("%w: payment adapter not configured", domain.ErrValidation)
	}
	if req.BuyerID == "" || req.OfferID == "" {
		return nil, nil, fmt.Errorf("%w: buyer_id and offer_id required", domain.ErrValidation)
	}
	offer, err := s.GetOffer(req.OfferID)
	if err != nil {
		return nil, nil, err
	}
	if offer.Status != "ACTIVE" {
		return nil, nil, fmt.Errorf("%w: offer is not ACTIVE (%s)", domain.ErrConflict, offer.Status)
	}
	if offer.ExpiresAt != nil && s.now().After(*offer.ExpiresAt) {
		return nil, nil, fmt.Errorf("%w: offer expired", domain.ErrConflict)
	}
	obj, err := s.GetObject(offer.ObjectID)
	if err != nil {
		return nil, nil, err
	}
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	if offer.MinimumQuantity > 0 && qty < offer.MinimumQuantity {
		return nil, nil, fmt.Errorf("%w: quantity below offer minimum", domain.ErrValidation)
	}
	if offer.MaximumQuantity > 0 && qty > offer.MaximumQuantity {
		return nil, nil, fmt.Errorf("%w: quantity above offer maximum", domain.ErrValidation)
	}
	total := offer.PriceMinor
	if offer.PricingModel == "PER_UNIT" {
		if offer.PriceMinor > 0 && qty > math.MaxInt64/offer.PriceMinor {
			return nil, nil, fmt.Errorf("%w: order total overflow", domain.ErrValidation)
		}
		total = offer.PriceMinor * qty
	}
	if req.QuoteID != "" {
		quote, err := s.GetQuote(req.QuoteID)
		if err != nil {
			return nil, nil, err
		}
		if s.now().After(quote.ExpiresAt) {
			return nil, nil, fmt.Errorf("%w: quote expired", domain.ErrConflict)
		}
		if quote.OfferID != offer.ID || quote.BuyerID != req.BuyerID || quote.Currency != offer.Currency {
			return nil, nil, fmt.Errorf("%w: quote offer/buyer/currency mismatch", domain.ErrValidation)
		}
		total = quote.PriceMinor
	}
	if req.AgentID != "" {
		agent, err := s.GetAgent(req.AgentID)
		if err != nil {
			return nil, nil, err
		}
		if err := s.checkAgentPolicy(agent, total, offer.Currency, obj.Category); err != nil {
			return nil, nil, err
		}
		p := agent.Policy
		if p.RequiredHumanApproval && p.ApprovalThresholdMinor > 0 && total > p.ApprovalThresholdMinor {
			if !req.HumanApproved || actor != agent.OwnerID {
				return nil, nil, fmt.Errorf("%w: authenticated human approval from agent owner required above threshold", domain.ErrForbidden)
			}
		}
	}
	for _, rid := range req.RightIDs {
		right, err := s.GetRight(rid)
		if err != nil {
			return nil, nil, err
		}
		if right.SubjectObjectID != offer.ObjectID {
			return nil, nil, fmt.Errorf("%w: right %s does not cover offer object", domain.ErrValidation, rid)
		}
		if right.Status != "ASSIGNED" && right.Status != "CREATED" && right.Status != "VERIFIED" {
			return nil, nil, fmt.Errorf("%w: right %s not assignable in status %s", domain.ErrConflict, rid, right.Status)
		}
	}
	now := s.now()
	order := &domain.Order{
		ID: domain.NewID("ord"), BuyerID: req.BuyerID, AgentID: req.AgentID,
		OfferID: offer.ID, ObjectID: offer.ObjectID, QuoteID: req.QuoteID,
		RightIDs: req.RightIDs, Quantity: qty,
		AskingPriceMinor: total, Currency: offer.Currency, BillingUnit: offer.BillingUnit,
		PaymentState: "PAYMENT_REQUIRED", Status: "CREATED",
		CreatedAt: now, UpdatedAt: now,
	}
	payReq, err := s.Payments.CreatePaymentRequest(ctx, order)
	if err != nil {
		return nil, nil, err
	}
	order.PaymentRef = payReq.ProviderRef
	if err := s.Store.Put(domain.KindOrders, order.ID, order); err != nil {
		return nil, nil, err
	}
	for _, rid := range req.RightIDs {
		right, _ := s.GetRight(rid)
		right.OrderID = order.ID
		right.OfferID = offer.ID
		_ = s.Store.Put(domain.KindRights, rid, right)
	}
	order.Status = "PAYMENT_REQUIRED"
	_ = s.Store.Put(domain.KindOrders, order.ID, order)
	s.audit(req.BuyerID, "order.create", order.ID, payReq.ProviderRef)
	s.publish(domain.EventOrderCreated, req.BuyerID, order.ID, payReq.ProviderRef)
	return order, payReq, nil
}

type OrderFilter struct{ BuyerID, AgentID, Status string }

func (s *Service) ListOrders(ctx context.Context, f OrderFilter) ([]*domain.Order, error) {
	var orders []*domain.Order
	if err := s.Store.List(domain.KindOrders, &orders); err != nil {
		return nil, err
	}
	out := []*domain.Order{}
	for _, o := range orders {
		if f.BuyerID != "" && o.BuyerID != f.BuyerID {
			continue
		}
		if f.AgentID != "" && o.AgentID != f.AgentID {
			continue
		}
		if f.Status != "" && o.Status != f.Status {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

// Receipt returns the order only once payment has settled (evidence view).
func (s *Service) Receipt(orderID string) (*domain.Order, error) {
	o, err := s.GetOrder(orderID)
	if err != nil {
		return nil, err
	}
	if o.PaymentState != "PAYMENT_SETTLED" && o.PaymentState != "PAYMENT_VERIFIED" {
		return nil, fmt.Errorf("%w: no receipt before payment settles (state %s)", domain.ErrConflict, o.PaymentState)
	}
	return o, nil
}

// HandlePaymentWebhook authenticates a raw provider callback (via the payment
// port), binds it to the order obligation, and settles links. Transport
// passes raw bytes + signature; trust decisions live here and in the adapter.
func (s *Service) HandlePaymentWebhook(ctx context.Context, providerID string, body []byte, signatureHex string, conf *domain.PaymentConfirmation) (*domain.Order, error) {
	if s.Payments == nil {
		return nil, fmt.Errorf("%w: payment adapter not configured", domain.ErrValidation)
	}
	if err := s.Payments.VerifyWebhookSignature(providerID, body, signatureHex); err != nil {
		return nil, err
	}
	if conf.ProviderID == "" {
		conf.ProviderID = providerID
	}
	if conf.ProviderID != providerID {
		return nil, fmt.Errorf("%w: provider mismatch", domain.ErrUnauthorized)
	}
	order, err := s.GetOrder(conf.OrderID)
	if err != nil {
		return nil, err
	}
	if conf.AmountMinor != order.AskingPriceMinor || conf.Currency != order.Currency {
		return nil, fmt.Errorf("%w: amount/currency mismatch with order obligation", domain.ErrValidation)
	}
	if err := s.Payments.VerifyPayment(ctx, conf); err != nil {
		return nil, err
	}
	order.PaidPriceMinor = conf.AmountMinor
	order.ProviderRef = conf.ProviderRef
	order.PaymentRef = conf.ProviderRef
	order.PaymentState = "PAYMENT_SETTLED"
	order.ReceiptID = "rcpt_" + order.ID
	order.Status = "PAID"
	order.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindOrders, order.ID, order); err != nil {
		return nil, err
	}
	for _, rid := range order.RightIDs {
		right, err := s.GetRight(rid)
		if err != nil {
			continue
		}
		right.PaymentVerified = true
		s.maybeActivate(right)
		right.UpdatedAt = s.now()
		_ = s.Store.Put(domain.KindRights, rid, right)
	}
	s.audit("provider:"+providerID, "payment.verified", order.ID, conf.ProviderRef)
	s.publish(domain.EventPaymentSettled, "provider:"+providerID, order.ID, conf.ProviderRef)
	return order, nil
}

// ---------- fulfillments ----------

type CreateFulfillmentRequest struct {
	OrderID              string   `json:"order_id"`
	DeliveryHash         string   `json:"delivery_hash"`
	DeliveryMethod       string   `json:"delivery_method"`
	SellerID             string   `json:"seller_id"`
	SellerAttestation    string   `json:"seller_attestation"`
	VerifierAttestations []string `json:"verifier_attestations"`
}

func (s *Service) completeFulfillmentSideEffects(f *domain.Fulfillment, order *domain.Order) {
	for _, rid := range order.RightIDs {
		right, err := s.GetRight(rid)
		if err != nil {
			continue
		}
		right.FulfillmentDone = true
		s.maybeActivate(right)
		right.UpdatedAt = s.now()
		_ = s.Store.Put(domain.KindRights, rid, right)
	}
	if obj, err := s.GetObject(f.ObjectID); err == nil {
		if obj.Status == "OFFERED" {
			obj.Status = "LICENSED"
			obj.UpdatedAt = s.now()
			_ = s.Store.Put(domain.KindObjects, obj.ID, obj)
		}
	}
	order.Status = "COMPLETED"
	order.UpdatedAt = s.now()
	_ = s.Store.Put(domain.KindOrders, order.ID, order)
}

func (s *Service) CreateFulfillment(ctx context.Context, actor string, req CreateFulfillmentRequest) (*domain.Fulfillment, error) {
	order, err := s.GetOrder(req.OrderID)
	if err != nil {
		return nil, err
	}
	if order.PaymentState != "PAYMENT_SETTLED" && order.PaymentState != "PAYMENT_VERIFIED" {
		return nil, fmt.Errorf("%w: fulfillment requires verified payment (state %s)", domain.ErrConflict, order.PaymentState)
	}
	offer, err := s.GetOffer(order.OfferID)
	if err != nil {
		return nil, err
	}
	obj, err := s.GetObject(order.ObjectID)
	if err != nil {
		return nil, err
	}
	seller := req.SellerID
	if actor != "" {
		seller = actor
	}
	if seller != "" && seller != offer.SellerID {
		return nil, fmt.Errorf("%w: only the offer seller can attest delivery", domain.ErrForbidden)
	}
	if req.DeliveryHash == "" {
		return nil, fmt.Errorf("%w: delivery_hash required", domain.ErrValidation)
	}
	now := s.now()
	f := &domain.Fulfillment{
		ID: domain.NewID("ful"), OrderID: order.ID, OfferID: offer.ID, ObjectID: obj.ID,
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
		default:
			f.Status = "DELIVERED"
		}
	}
	if err := s.Store.Put(domain.KindFulfillments, f.ID, f); err != nil {
		return nil, err
	}
	order.FulfillmentID = f.ID
	order.UpdatedAt = now
	_ = s.Store.Put(domain.KindOrders, order.ID, order)
	if f.Status == "COMPLETED" {
		s.completeFulfillmentSideEffects(f, order)
		s.publish(domain.EventFulfillmentComplete, offer.SellerID, f.ID, order.ID)
	}
	s.audit(offer.SellerID, "fulfillment.create", f.ID, f.Status)
	s.publish(domain.EventFulfillmentCreated, offer.SellerID, f.ID, f.Status)
	return f, nil
}

type AckFulfillmentRequest struct {
	BuyerID     string   `json:"buyer_id"`
	VerifierIDs []string `json:"verifier_ids"`
}

func (s *Service) AckFulfillment(ctx context.Context, actor, id string, req AckFulfillmentRequest) (*domain.Fulfillment, error) {
	f, err := s.GetFulfillment(id)
	if err != nil {
		return nil, err
	}
	order, err := s.GetOrder(f.OrderID)
	if err != nil {
		return nil, err
	}
	switch f.Model {
	case "BUYER_ACKNOWLEDGED":
		buyer := req.BuyerID
		if actor != "" {
			buyer = actor
		}
		if buyer != "" && buyer != order.BuyerID {
			return nil, fmt.Errorf("%w: only the buyer can acknowledge", domain.ErrForbidden)
		}
		f.BuyerAcknowledgment = true
	case "INDEPENDENTLY_VERIFIED":
		f.VerifierAttestations = append(f.VerifierAttestations, req.VerifierIDs...)
	default:
		f.BuyerAcknowledgment = true
	}
	if f.Status == "DELIVERED" {
		f.Status = "COMPLETED"
	}
	f.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindFulfillments, f.ID, &f); err != nil {
		return nil, err
	}
	if f.Status == "COMPLETED" {
		s.completeFulfillmentSideEffects(f, order)
		s.publish(domain.EventFulfillmentComplete, order.BuyerID, f.ID, order.ID)
	}
	s.audit(order.BuyerID, "fulfillment.ack", f.ID, f.Status)
	return f, nil
}

// ---------- proofs ----------

func (s *Service) CreateProof(ctx context.Context, in *domain.Proof) (*domain.Proof, error) {
	if err := domain.ValidateProofType(in.ProofType); err != nil {
		return nil, err
	}
	if in.ContributorID == "" || in.SubjectID == "" || in.EvidenceHash == "" {
		return nil, fmt.Errorf("%w: contributor_id, subject_id and evidence_hash required", domain.ErrValidation)
	}
	var proofs []*domain.Proof
	_ = s.Store.List(domain.KindProofs, &proofs)
	for _, p := range proofs {
		if p.ContributorID == in.ContributorID && p.EvidenceHash == in.EvidenceHash {
			return nil, fmt.Errorf("%w: identical evidence already submitted by contributor", domain.ErrDuplicate)
		}
	}
	now := s.now()
	in.ID = domain.NewID("prf")
	in.Status = "SUBMITTED"
	if in.ScoreVersion == "" {
		in.ScoreVersion = "v1"
	}
	in.CreatedAt, in.UpdatedAt = now, now
	if in.ProofType == "POUC_PRICING" {
		offer, err := s.GetOffer(in.SubjectID)
		if err != nil {
			return nil, err
		}
		var notes []string
		allOK := true
		if err := domain.VerifyOfferSignature(offer); err != nil {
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
	if err := s.Store.Put(domain.KindProofs, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.ContributorID, "proof.create", in.ID, in.ProofType)
	s.publish(domain.EventProofCreated, in.ContributorID, in.ID, in.ProofType)
	return in, nil
}

type ProofFilter struct{ SubjectID, ContributorID string }

func (s *Service) ListProofs(ctx context.Context, f ProofFilter) ([]*domain.Proof, error) {
	var proofs []*domain.Proof
	if err := s.Store.List(domain.KindProofs, &proofs); err != nil {
		return nil, err
	}
	out := []*domain.Proof{}
	for _, p := range proofs {
		if f.SubjectID != "" && p.SubjectID != f.SubjectID {
			continue
		}
		if f.ContributorID != "" && p.ContributorID != f.ContributorID {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// ---------- disputes ----------

func (s *Service) OpenDispute(ctx context.Context, in *domain.Dispute) (*domain.Dispute, error) {
	if in.TargetType != "FULFILLMENT" && in.TargetType != "ORDER" {
		return nil, fmt.Errorf("%w: target_type must be FULFILLMENT or ORDER", domain.ErrValidation)
	}
	if in.TargetID == "" || in.OpenedBy == "" {
		return nil, fmt.Errorf("%w: target_id and opened_by required", domain.ErrValidation)
	}
	now := s.now()
	in.ID = domain.NewID("dsp")
	in.Status = "OPEN"
	in.CreatedAt, in.UpdatedAt = now, now
	if in.TargetType == "FULFILLMENT" {
		f, err := s.GetFulfillment(in.TargetID)
		if err != nil {
			return nil, err
		}
		f.Status = "DISPUTED"
		f.UpdatedAt = now
		_ = s.Store.Put(domain.KindFulfillments, f.ID, f)
		if order, err := s.GetOrder(f.OrderID); err == nil {
			for _, rid := range order.RightIDs {
				if right, err := s.GetRight(rid); err == nil {
					right.PreDisputeStatus = right.Status
					right.Status = "SUSPENDED"
					right.UpdatedAt = now
					_ = s.Store.Put(domain.KindRights, rid, right)
				}
			}
		}
	}
	if err := s.Store.Put(domain.KindDisputes, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.OpenedBy, "dispute.create", in.ID, in.TargetID)
	s.publish(domain.EventDisputeOpened, in.OpenedBy, in.ID, in.TargetID)
	return in, nil
}

type ResolveDisputeRequest struct {
	Outcome   string `json:"outcome"`
	RefundRef string `json:"refund_reference"`
}

func (s *Service) ResolveDispute(ctx context.Context, actor, id string, req ResolveDisputeRequest) (*domain.Dispute, error) {
	d, err := s.GetDispute(id)
	if err != nil {
		return nil, err
	}
	if req.Outcome != "UPHOLD_SELLER" && req.Outcome != "UPHOLD_BUYER" {
		return nil, fmt.Errorf("%w: outcome must be UPHOLD_SELLER or UPHOLD_BUYER", domain.ErrValidation)
	}
	now := s.now()
	d.Status = "RESOLVED"
	d.Outcome = req.Outcome
	d.RefundRef = req.RefundRef
	d.UpdatedAt = now
	if d.TargetType == "FULFILLMENT" {
		if f, err := s.GetFulfillment(d.TargetID); err == nil {
			order, _ := s.GetOrder(f.OrderID)
			if req.Outcome == "UPHOLD_SELLER" {
				f.Status = "COMPLETED"
			} else {
				f.Status = "REJECTED"
				f.FailureReason = "dispute upheld buyer"
				f.RefundRef = req.RefundRef
				if order != nil && s.Payments != nil {
					if perr := s.Payments.ProcessRefund(ctx, order.ID, req.RefundRef); perr == nil {
						order.PaymentState = "REFUNDED"
						order.RefundRef = req.RefundRef
						order.UpdatedAt = now
						_ = s.Store.Put(domain.KindOrders, order.ID, order)
						s.publish(domain.EventPaymentRefunded, actor, order.ID, req.RefundRef)
					}
				}
			}
			f.UpdatedAt = now
			_ = s.Store.Put(domain.KindFulfillments, f.ID, f)
			if order != nil {
				for _, rid := range order.RightIDs {
					right, err := s.GetRight(rid)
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
					_ = s.Store.Put(domain.KindRights, rid, right)
				}
				if req.Outcome == "UPHOLD_SELLER" {
					s.completeFulfillmentSideEffects(f, order)
				}
			}
		}
	}
	if err := s.Store.Put(domain.KindDisputes, d.ID, d); err != nil {
		return nil, err
	}
	s.audit(actor, "dispute.resolve", d.ID, req.Outcome)
	s.publish(domain.EventDisputeResolved, actor, d.ID, req.Outcome)
	return d, nil
}

// ---------- bounties ----------

func (s *Service) CreateBounty(ctx context.Context, in *domain.Bounty) (*domain.Bounty, error) {
	if in.RequesterID == "" || in.Title == "" {
		return nil, fmt.Errorf("%w: requester_id and title required", domain.ErrValidation)
	}
	if in.FundingReference == "" {
		in.BudgetStatus = "UNFUNDED"
	} else {
		in.BudgetStatus = "FUNDED"
	}
	now := s.now()
	in.ID = domain.NewID("bun")
	in.Status = "OPEN"
	in.CreatedAt, in.UpdatedAt = now, now
	if err := s.Store.Put(domain.KindBounties, in.ID, in); err != nil {
		return nil, err
	}
	s.audit(in.RequesterID, "bounty.create", in.ID, in.BudgetStatus)
	s.publish(domain.EventBountyCreated, in.RequesterID, in.ID, in.BudgetStatus)
	return in, nil
}

func (s *Service) ListBounties(ctx context.Context) ([]*domain.Bounty, error) {
	var bounties []*domain.Bounty
	if err := s.Store.List(domain.KindBounties, &bounties); err != nil {
		return nil, err
	}
	return bounties, nil
}

func (s *Service) ClaimBounty(ctx context.Context, claimantID, id string) (*domain.Bounty, error) {
	b, err := s.GetBounty(id)
	if err != nil {
		return nil, err
	}
	if b.Status != "OPEN" {
		return nil, fmt.Errorf("%w: bounty not OPEN (now %s)", domain.ErrConflict, b.Status)
	}
	b.ClaimantID = claimantID
	b.Status = "CLAIMED"
	b.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindBounties, b.ID, b); err != nil {
		return nil, err
	}
	s.audit(claimantID, "bounty.claim", b.ID, "")
	s.publish(domain.EventBountyClaimed, claimantID, b.ID, "")
	return b, nil
}

func (s *Service) SubmitBounty(ctx context.Context, claimantID, id, evidenceHash string) (*domain.Bounty, error) {
	b, err := s.GetBounty(id)
	if err != nil {
		return nil, err
	}
	if b.Status != "CLAIMED" {
		return nil, fmt.Errorf("%w: bounty not CLAIMED (now %s)", domain.ErrConflict, b.Status)
	}
	if claimantID != "" && b.ClaimantID != "" && claimantID != b.ClaimantID {
		return nil, fmt.Errorf("%w: claimant mismatch", domain.ErrForbidden)
	}
	var all []*domain.Bounty
	_ = s.Store.List(domain.KindBounties, &all)
	for _, other := range all {
		if other.ID != b.ID && other.ClaimantID == claimantID && other.SubmissionHash == evidenceHash && evidenceHash != "" {
			return nil, fmt.Errorf("%w: duplicate submission evidence", domain.ErrDuplicate)
		}
	}
	b.SubmissionHash = evidenceHash
	b.Status = "SUBMITTED"
	b.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindBounties, b.ID, b); err != nil {
		return nil, err
	}
	s.audit(claimantID, "bounty.submit", b.ID, "")
	s.publish(domain.EventBountySubmitted, claimantID, b.ID, "")
	return b, nil
}

func (s *Service) AcceptBounty(ctx context.Context, actor, id, settlementRef string) (*domain.Bounty, error) {
	b, err := s.GetBounty(id)
	if err != nil {
		return nil, err
	}
	if actor != "" && actor != b.RequesterID {
		return nil, fmt.Errorf("%w: only requester can accept", domain.ErrForbidden)
	}
	if b.Status != "SUBMITTED" {
		return nil, fmt.Errorf("%w: bounty not SUBMITTED (now %s)", domain.ErrConflict, b.Status)
	}
	b.Status = "EARNED"
	b.SettlementRef = settlementRef
	b.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindBounties, b.ID, b); err != nil {
		return nil, err
	}
	s.audit(b.RequesterID, "bounty.accept", b.ID, "")
	s.publish(domain.EventBountyClosed, b.RequesterID, b.ID, "EARNED")
	return b, nil
}

func (s *Service) RejectBounty(ctx context.Context, actor, id, reason string) (*domain.Bounty, error) {
	b, err := s.GetBounty(id)
	if err != nil {
		return nil, err
	}
	if actor != "" && actor != b.RequesterID {
		return nil, fmt.Errorf("%w: only requester can reject", domain.ErrForbidden)
	}
	if reason == "" {
		return nil, fmt.Errorf("%w: explicit rejection reason required", domain.ErrValidation)
	}
	b.Status = "REJECTED"
	b.RejectionReason = reason
	b.UpdatedAt = s.now()
	if err := s.Store.Put(domain.KindBounties, b.ID, b); err != nil {
		return nil, err
	}
	s.audit(b.RequesterID, "bounty.reject", b.ID, reason)
	s.publish(domain.EventBountyClosed, b.RequesterID, b.ID, "REJECTED")
	return b, nil
}

// AuditList returns the audit trail (operator view).
func (s *Service) AuditList(ctx context.Context) ([]*domain.AuditEvent, error) {
	return s.Store.AuditList()
}

// IsNotFound helps transports distinguish missing records after wrapping.
func IsNotFound(err error) bool { return errors.Is(err, domain.ErrNotFound) }
