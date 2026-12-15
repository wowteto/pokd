// Package domain holds the pure vocabulary of the Reality ecosystem:
// record types, lifecycle/state constants, validation and signing rules.
// It imports nothing from ports/app/adapters/api (dependency rule:
// domain depends on nothing in this module).
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Record kinds for the generic repository (storage vocabulary, ecosystem-wide).
const (
	KindObjects      = "objects"
	KindOffers       = "offers"
	KindQuotes       = "quotes"
	KindDemands      = "demands"
	KindMatches      = "matches"
	KindRights       = "rights"
	KindAgents       = "agents"
	KindOrders       = "orders"
	KindFulfillments = "fulfillments"
	KindProofs       = "proofs"
	KindDisputes     = "disputes"
	KindBounties     = "bounties"
	KindAudit        = "audit"
	KindIndexerEvts  = "indexer_events"
)

// Common errors surfaced to callers (transport maps these to status codes).
var (
	ErrNotFound        = errors.New("not found")
	ErrValidation      = errors.New("validation failed")
	ErrForbidden       = errors.New("forbidden")
	ErrConflict        = errors.New("conflict")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrDuplicate       = errors.New("duplicate")
	ErrIdempotencyDiff = errors.New("idempotency key reused with different payload")
)

// AnchorRef links an off-chain record to an on-chain commitment, when present.
type AnchorRef struct {
	ChainID  string `json:"chain_id,omitempty"`
	Height   int64  `json:"height,omitempty"`
	TxHash   string `json:"tx_hash,omitempty"`
	RightsID string `json:"rights_id,omitempty"`
}

// Finality labels (never upgraded client-side).
const (
	FinalityAnchored   = "anchored"
	FinalityOffChain   = "off-chain / non-final"
	FinalityOffChainOK = "off_chain_nonfinal"
)

// RealityObject is the RO-1 standardized resource representation.
// Raw media and personal data are never stored here.
type RealityObject struct {
	ID                 string     `json:"id"`
	SchemaVersion      string     `json:"schema_version"`
	TaxonomyVersion    string     `json:"taxonomy_version"`
	PrimaryType        string     `json:"primary_type"`
	SecondaryTypes     []string   `json:"secondary_types,omitempty"`
	Category           string     `json:"category"` // A..I
	Title              string     `json:"title"`
	Description        string     `json:"description,omitempty"`
	CreatorID          string     `json:"creator_id"`
	PublisherID        string     `json:"publisher_id"`
	ContentHash        string     `json:"content_hash"`
	MetadataHash       string     `json:"metadata_hash,omitempty"`
	DataReference      string     `json:"data_reference"`
	MediaType          string     `json:"media_type,omitempty"`
	Format             string     `json:"format,omitempty"`
	OriginType         string     `json:"origin_type"` // real|synthetic|...
	Synthetic          bool       `json:"synthetic"`
	LocationPrecision  string     `json:"location_precision,omitempty"`
	PrivacyClass       string     `json:"privacy_class"`
	Status             string     `json:"status"`
	Version            int        `json:"version"`
	SupersedesObjectID string     `json:"supersedes_object_id,omitempty"`
	RightsReferences   []string   `json:"rights_references,omitempty"`
	OfferReferences    []string   `json:"offer_references,omitempty"`
	Finality           string     `json:"finality"`
	Anchor             *AnchorRef `json:"anchor,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Offer is a ROFFER-1 commercial offer, separate from the object.
type Offer struct {
	ID                 string     `json:"id"`
	ObjectID           string     `json:"object_id"`
	SellerID           string     `json:"seller_id"`
	SellerAuthorityRef string     `json:"seller_authority_reference"`
	Version            int        `json:"version"`
	PricingModel       string     `json:"pricing_model"` // FIXED|PER_UNIT|QUOTED
	PriceMinor         int64      `json:"price_minor"`
	Currency           string     `json:"currency"`
	BillingUnit        string     `json:"billing_unit"`
	MinimumQuantity    int64      `json:"minimum_quantity,omitempty"`
	MaximumQuantity    int64      `json:"maximum_quantity,omitempty"`
	LicenseTemplateID  string     `json:"license_template_id"`
	RightsGranted      []string   `json:"rights_granted,omitempty"`
	DeliveryMethod     string     `json:"delivery_method,omitempty"`
	DeliveryFormat     string     `json:"delivery_format,omitempty"`
	FulfillmentModel   string     `json:"fulfillment_model"` // AUTOMATIC|BUYER_ACKNOWLEDGED|...
	RefundPolicy       string     `json:"refund_policy,omitempty"`
	TermsHash          string     `json:"terms_hash,omitempty"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	Status             string     `json:"status"` // ACTIVE|WITHDRAWN|EXPIRED
	SignerPublicKey    string     `json:"signer_public_key"`
	Signature          string     `json:"signature"`
	Nonce              uint64     `json:"nonce"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Quote is a signed, expiring price quote for QUOTED pricing.
type Quote struct {
	ID         string    `json:"id"`
	OfferID    string    `json:"offer_id"`
	BuyerID    string    `json:"buyer_id"`
	PriceMinor int64     `json:"price_minor"`
	Currency   string    `json:"currency"`
	ExpiresAt  time.Time `json:"expires_at"`
	Signature  string    `json:"signature"`
	CreatedAt  time.Time `json:"created_at"`
}

// Demand is an AI demand object (DO). Matching engine internals are post-MVP.
type Demand struct {
	ID               string     `json:"id"`
	RequesterID      string     `json:"requester_id"`
	AgentID          string     `json:"agent_id,omitempty"`
	TaskType         string     `json:"task_type"`
	ResourceType     string     `json:"resource_type,omitempty"`
	RequiredCategory string     `json:"required_category,omitempty"`
	Modality         string     `json:"modality,omitempty"`
	Quantity         int64      `json:"quantity,omitempty"`
	BudgetMinor      int64      `json:"budget_minor,omitempty"`
	Currency         string     `json:"currency,omitempty"`
	Deadline         *time.Time `json:"deadline,omitempty"`
	Visibility       string     `json:"visibility"`     // PUBLIC|PRIVATE|RESTRICTED
	FundingStatus    string     `json:"funding_status"` // FUNDED|UNFUNDED
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DemandMatch records how an offer relates to a demand.
type DemandMatch struct {
	ID        string    `json:"id"`
	DemandID  string    `json:"demand_id"`
	OfferID   string    `json:"offer_id"`
	Kind      string    `json:"kind"` // exact|compatible|partial|requires_new_collection
	Reasons   []string  `json:"reasons,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AgentPolicy is the spending policy bounding an agent (§6.3).
type AgentPolicy struct {
	MaxSinglePaymentMinor  int64      `json:"max_single_payment_minor"`
	DailyLimitMinor        int64      `json:"daily_limit_minor"`
	MonthlyLimitMinor      int64      `json:"monthly_limit_minor"`
	AllowedCurrencies      []string   `json:"allowed_currencies,omitempty"`
	AllowedCategories      []string   `json:"allowed_categories,omitempty"`
	AllowedRightsTypes     []string   `json:"allowed_rights_types,omitempty"`
	ApprovalThresholdMinor int64      `json:"approval_threshold_minor,omitempty"`
	RequiredHumanApproval  bool       `json:"required_human_approval,omitempty"`
	ExpiresAt              *time.Time `json:"expires_at,omitempty"`
}

// Agent is a registered AI agent identity (§6.1).
type Agent struct {
	ID                    string      `json:"id"`
	OwnerID               string      `json:"owner_id"`
	DeveloperID           string      `json:"developer_id,omitempty"`
	Name                  string      `json:"name"`
	Capabilities          []string    `json:"capabilities,omitempty"`
	SupportedPaymentRails []string    `json:"supported_payment_rails,omitempty"`
	PublicKey             string      `json:"public_key,omitempty"`
	Policy                AgentPolicy `json:"policy"`
	Status                string      `json:"status"` // ACTIVE|REVOKED
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`
}

// PERRight is a service-level PER right aligned to the §5 lifecycle subset.
type PERRight struct {
	ID                 string     `json:"id"`
	Issuer             string     `json:"issuer"`
	Beneficiary        string     `json:"beneficiary,omitempty"`
	SubjectObjectID    string     `json:"subject_object_id"`
	RightType          string     `json:"right_type"`  // TRAINING|ACCESS|USAGE|DERIVATIVE|SERVICE|REVENUE|...
	RightClass         string     `json:"right_class"` // PER_CORE|PER_CONTRACT|PER_REGULATED
	Scope              string     `json:"scope,omitempty"`
	AllowedActions     []string   `json:"allowed_actions,omitempty"`
	ProhibitedActions  []string   `json:"prohibited_actions,omitempty"`
	UsageLimit         int64      `json:"usage_limit,omitempty"`
	TransferPolicy     string     `json:"transfer_policy,omitempty"`
	SublicensingPolicy string     `json:"sublicensing_policy,omitempty"`
	RevocationPolicy   string     `json:"revocation_policy,omitempty"`
	Status             string     `json:"status"`
	PreDisputeStatus   string     `json:"pre_dispute_status,omitempty"`
	OrderID            string     `json:"order_id,omitempty"`
	PaymentVerified    bool       `json:"payment_verified"`
	FulfillmentDone    bool       `json:"fulfillment_done"`
	ParentRightID      string     `json:"parent_right_id,omitempty"`
	OfferID            string     `json:"offer_id,omitempty"`
	Anchor             *AnchorRef `json:"anchor,omitempty"`
	Finality           string     `json:"finality"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Order is a purchase of an offer (optionally via agent + quote).
type Order struct {
	ID               string    `json:"id"`
	BuyerID          string    `json:"buyer_id"`
	AgentID          string    `json:"agent_id,omitempty"`
	OfferID          string    `json:"offer_id"`
	ObjectID         string    `json:"object_id"`
	QuoteID          string    `json:"quote_id,omitempty"`
	RightIDs         []string  `json:"right_ids,omitempty"`
	Quantity         int64     `json:"quantity"`
	AskingPriceMinor int64     `json:"asking_price_minor"`
	PaidPriceMinor   int64     `json:"paid_price_minor,omitempty"`
	Currency         string    `json:"currency"`
	BillingUnit      string    `json:"billing_unit"`
	PaymentState     string    `json:"payment_state"`
	PaymentRef       string    `json:"payment_reference,omitempty"`
	ProviderRef      string    `json:"provider_reference,omitempty"`
	ReceiptID        string    `json:"receipt_id,omitempty"`
	RefundRef        string    `json:"refund_reference,omitempty"`
	FulfillmentID    string    `json:"fulfillment_id,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Fulfillment is a PoF record (§7.5).
type Fulfillment struct {
	ID                   string    `json:"id"`
	OrderID              string    `json:"order_id"`
	OfferID              string    `json:"offer_id"`
	ObjectID             string    `json:"object_id"`
	DeliveryHash         string    `json:"delivery_hash"`
	DeliveryMethod       string    `json:"delivery_method,omitempty"`
	Model                string    `json:"model"`
	SellerAttestation    string    `json:"seller_attestation,omitempty"`
	BuyerAcknowledgment  bool      `json:"buyer_acknowledgment"`
	VerifierAttestations []string  `json:"verifier_attestations,omitempty"`
	Status               string    `json:"status"` // DELIVERED|COMPLETED|REJECTED|DISPUTED
	FailureReason        string    `json:"failure_reason,omitempty"`
	RefundRef            string    `json:"refund_reference,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Proof is a PoUC proof record (§7.1).
type Proof struct {
	ID                string    `json:"id"`
	ContributorID     string    `json:"contributor_id"`
	SubjectID         string    `json:"subject_id"`
	ProofType         string    `json:"proof_type"` // POK|POI|POC|POV|POU|POUC_PRICING
	EvidenceHash      string    `json:"evidence_hash"`
	EvidenceReference string    `json:"evidence_reference,omitempty"`
	VerifierIDs       []string  `json:"verifier_ids,omitempty"`
	Score             float64   `json:"score,omitempty"`
	ScoreVersion      string    `json:"score_version,omitempty"`
	Notes             []string  `json:"notes,omitempty"`
	Status            string    `json:"status"` // SUBMITTED|VERIFIED|REJECTED
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Dispute is a dispute over a fulfillment or order.
type Dispute struct {
	ID         string    `json:"id"`
	TargetType string    `json:"target_type"` // FULFILLMENT|ORDER
	TargetID   string    `json:"target_id"`
	OpenedBy   string    `json:"opened_by"`
	ReasonHash string    `json:"reason_hash,omitempty"`
	Status     string    `json:"status"` // OPEN|RESOLVED
	Outcome    string    `json:"outcome,omitempty"`
	RefundRef  string    `json:"refund_reference,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Bounty is a reality bounty record (§10).
type Bounty struct {
	ID                 string    `json:"id"`
	RequesterID        string    `json:"requester_id"`
	DemandID           string    `json:"demand_id,omitempty"`
	Title              string    `json:"title"`
	TaskDescription    string    `json:"task_description,omitempty"`
	Quantity           int64     `json:"quantity,omitempty"`
	PriceMinor         int64     `json:"price_minor,omitempty"`
	BillingUnit        string    `json:"billing_unit,omitempty"`
	Currency           string    `json:"currency,omitempty"`
	BudgetStatus       string    `json:"budget_status"` // FUNDED|UNFUNDED
	FundingReference   string    `json:"funding_reference,omitempty"`
	RightsGranted      []string  `json:"rights_granted,omitempty"`
	QualityCriteria    string    `json:"quality_criteria,omitempty"`
	VerificationPolicy string    `json:"verification_policy,omitempty"`
	Status             string    `json:"status"`
	ClaimantID         string    `json:"claimant_id,omitempty"`
	SubmissionHash     string    `json:"submission_evidence_hash,omitempty"`
	RejectionReason    string    `json:"rejection_reason,omitempty"`
	SettlementRef      string    `json:"settlement_reference,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// AuditEvent is an append-only audit record.
type AuditEvent struct {
	ID             string    `json:"id"`
	Actor          string    `json:"actor"`
	Action         string    `json:"action"`
	Target         string    `json:"target"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	Detail         string    `json:"detail,omitempty"`
	At             time.Time `json:"at"`
}

// IdemRecord stores an idempotent mutation result.
type IdemRecord struct {
	Key         string `json:"key"`
	RequestHash string `json:"request_hash"`
	Status      int    `json:"status"`
	Body        string `json:"body"`
}

// Checkpoint is the indexer checkpoint.
type Checkpoint struct {
	Height int64            `json:"height"`
	Hash   string           `json:"hash"`
	Blocks map[int64]string `json:"blocks,omitempty"`
}

// ProjectedEvent is one indexer projection row.
type ProjectedEvent struct {
	ID     string `json:"id"`
	Height int64  `json:"height"`
	Hash   string `json:"hash"`
	TxHash string `json:"tx_hash"`
	Kind   string `json:"kind"`
}

// --- validation helpers ---

var (
	validCategories   = map[string]bool{"A": true, "B": true, "C": true, "D": true, "E": true, "F": true, "G": true, "H": true, "I": true}
	validPrimaryTypes = map[string]bool{
		"PhysicalResource": true, "DigitalResource": true, "DataResource": true,
		"HumanCapability": true, "MachineCapability": true, "ServiceResource": true,
		"KnowledgeResource": true, "ScientificResource": true, "SimulationResource": true,
		"OutcomeResource": true,
	}
	validPrivacyClasses = map[string]bool{
		"PUBLIC_METADATA": true, "PUBLIC_PREVIEW": true, "AUTHORIZED_ACCESS": true,
		"PRIVATE": true, "RESTRICTED": true, "DELETED_OR_WITHDRAWN": true,
	}
	validPricingModels     = map[string]bool{"FIXED": true, "PER_UNIT": true, "QUOTED": true}
	validFulfillmentModels = map[string]bool{
		"AUTOMATIC": true, "BUYER_ACKNOWLEDGED": true, "INDEPENDENTLY_VERIFIED": true,
		"MILESTONE": true, "USAGE_METERED": true,
	}
	validRightClasses = map[string]bool{"PER_CORE": true, "PER_CONTRACT": true, "PER_REGULATED": true}
	validProofTypes   = map[string]bool{"POK": true, "POI": true, "POC": true, "POV": true, "POU": true, "POUC_PRICING": true}
)

// forbiddenKeys are rejected anywhere in mutation payloads (privacy by schema).
var forbiddenKeys = map[string]bool{
	"password": true, "passwd": true, "secret": true, "seed": true, "mnemonic": true,
	"private_key": true, "privatekey": true, "email": true, "phone": true, "phone_number": true,
	"ssn": true, "social_security_number": true, "biometric": true, "biometrics": true,
	"raw_media": true, "media_bytes": true, "media_data": true, "base64_media": true,
	"credit_card": true, "card_number": true, "bank_account": true, "date_of_birth": true, "dob": true,
}

// ContainsForbiddenKey reports whether a decoded JSON value contains a
// forbidden key at any depth.
func ContainsForbiddenKey(v any) (string, bool) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			lk := strings.ToLower(k)
			if forbiddenKeys[lk] {
				return k, true
			}
			if found, ok := ContainsForbiddenKey(val); ok {
				return found, true
			}
		}
	case []any:
		for _, e := range t {
			if found, ok := ContainsForbiddenKey(e); ok {
				return found, true
			}
		}
	}
	return "", false
}

// CoarseLocation reduces numeric latitude/longitude to coarse precision.
func CoarseLocation(lat, lon float64) (string, float64, float64) {
	round1 := func(f float64) float64 {
		return float64(int(f*10)) / 10
	}
	return "coarse", round1(lat), round1(lon)
}

func require(cond bool, format string, args ...any) error {
	if !cond {
		return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
	}
	return nil
}
