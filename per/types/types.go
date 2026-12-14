// Package types defines the chain-independent PER rights object.
//
// PER represents economic rights as canonical, content-addressed documents plus a
// lifecycle state. It does not create legal title or determine legal classification.
package types

// ProtocolVersion is the PER wire protocol version.
const ProtocolVersion = "per/1"

// Profile is the execution/compliance profile of a right.
type Profile string

const (
	ProfileCore      Profile = "core"
	ProfileContract  Profile = "contract"
	ProfileRegulated Profile = "regulated"
)

// profileRank orders profiles by restrictiveness.
func (p Profile) Rank() int {
	switch p {
	case ProfileCore:
		return 0
	case ProfileContract:
		return 1
	case ProfileRegulated:
		return 2
	default:
		return -1
	}
}

// MostRestrictive returns the most restrictive of two profiles.
func MostRestrictive(a, b Profile) Profile {
	if a.Rank() >= b.Rank() {
		return a
	}
	return b
}

// Category is a semantic rights category. It is metadata, not a legal
// classification.
type Category string

const (
	CategoryContribution Category = "contribution"
	CategoryReward       Category = "reward"
	CategoryGrant        Category = "grant"
	CategoryService      Category = "service"
	CategoryGovernance   Category = "governance"
	CategoryAccess       Category = "access"
	CategoryDelegation   Category = "delegation"
	CategoryPaymentClaim Category = "contractual_payment_claim"
	CategoryRevenue      Category = "revenue"
	CategoryOwnership    Category = "ownership_interest"
	CategoryFundInterest Category = "fund_interest"
)

// AllowedIn reports whether a category may be represented in a profile.
// Regulated categories are gated by issuer authorization on-chain; this only
// enforces profile/category consistency.
func AllowedIn(c Category, p Profile) bool {
	switch c {
	case CategoryContribution, CategoryGrant, CategoryService, CategoryGovernance,
		CategoryAccess, CategoryDelegation:
		return p == ProfileCore || p == ProfileContract
	case CategoryReward:
		return p == ProfileCore || p == ProfileContract
	case CategoryPaymentClaim:
		return p == ProfileContract
	case CategoryRevenue, CategoryOwnership, CategoryFundInterest:
		return p == ProfileRegulated
	default:
		return false
	}
}

// HolderKind describes how the holder reference is expressed.
type HolderKind string

const (
	HolderDID        HolderKind = "did"
	HolderCommitment HolderKind = "commitment"
	HolderPredicate  HolderKind = "predicate"
)

// HolderRef is a privacy-preserving reference to the rights holder.
type HolderRef struct {
	Kind  HolderKind `cbor:"kind"`
	Value string     `cbor:"value"`
}

// EvidenceRef is a content-addressed evidence reference.
type EvidenceRef struct {
	Hash            []byte `cbor:"hash"`
	MediaType       string `cbor:"media_type"`
	URI             string `cbor:"uri,omitempty"`
	Confidentiality string `cbor:"confidentiality"`
}

// Condition is a machine-checkable predicate plus a human-readable reference.
type Condition struct {
	Kind           string `cbor:"kind"`
	ExpressionHash []byte `cbor:"expression_hash"`
	HumanReadable  string `cbor:"human_readable"`
}

// Permission is an action a right may allow.
type Permission string

const (
	PermissionExercise Permission = "exercise"
	PermissionTransfer Permission = "transfer"
	PermissionDelegate Permission = "delegate"
	PermissionRevoke   Permission = "revoke"
	PermissionView     Permission = "view"
)

// ApprovalRule is an m-of-n approval over approver DIDs.
type ApprovalRule struct {
	Threshold uint32   `cbor:"threshold"`
	Approvers []string `cbor:"approvers"`
	Scope     string   `cbor:"scope"`
}

// RevocationPolicy defines who may revoke and under what conditions.
type RevocationPolicy struct {
	Revokers             []string `cbor:"revokers"`
	Unilateral           bool     `cbor:"unilateral"`
	DisputeWindowSeconds uint64   `cbor:"dispute_window_seconds"`
}

// Jurisdiction is issuer-level legal metadata. It is never personal location data.
type Jurisdiction struct {
	Country     string `cbor:"country"` // ISO 3166-1 alpha-2
	Subdivision string `cbor:"subdivision,omitempty"`
	LegalBasis  string `cbor:"legal_basis_ref,omitempty"`
}

// LegalDocumentRef references an off-chain legal document.
type LegalDocumentRef struct {
	Hash            []byte `cbor:"hash"`
	MediaType       string `cbor:"media_type"`
	URI             string `cbor:"uri,omitempty"`
	Confidentiality string `cbor:"confidentiality"`
}

// SettlementRequirements constrain how a right may be settled.
type SettlementRequirements struct {
	ProviderClass        string `cbor:"provider_class"`
	Currency             string `cbor:"currency"`
	RequiresConfirmation bool   `cbor:"requires_confirmation"`
	ReconciliationRef    string `cbor:"reconciliation_ref,omitempty"`
}

// TransferabilityPolicy controls transfer behavior.
type TransferabilityPolicy string

const (
	NonTransferable TransferabilityPolicy = "non_transferable"
	IssuerApproved  TransferabilityPolicy = "issuer_approved"
	FreeWithPolicy  TransferabilityPolicy = "free_with_policy"
)

// DelegationPolicy controls delegation behavior.
type DelegationPolicy string

const (
	DelegationNone   DelegationPolicy = "none"
	DelegationScoped DelegationPolicy = "scoped"
	DelegationFull   DelegationPolicy = "full"
)

// Classifications (3.0). Empty means legacy/unclassified (treated as 1.0).
const (
	ClassificationNetwork    = "PER-N"
	ClassificationService    = "PER-S"
	ClassificationProject    = "PER-P"
	ClassificationGovernance = "PER-G"
	ClassificationMarket     = "PER-M"
)

// RightsDefinition is the canonical off-chain rights document. Its deterministic
// CBOR encoding is hashed into its rights id.
//
// Schema 2.0 fields are all omitempty: a definition that leaves them empty
// encodes byte-identically to schema 1.0, preserving existing rights ids.
type RightsDefinition struct {
	Protocol            string                 `cbor:"protocol"`
	SchemaVersion       string                 `cbor:"schema_version,omitempty"`
	Issuer              string                 `cbor:"issuer"`
	Holder              HolderRef              `cbor:"holder"`
	Classification      string                 `cbor:"classification,omitempty"`
	Category            Category               `cbor:"category"`
	Profile             Profile                `cbor:"profile"`
	ProjectID           string                 `cbor:"project_id,omitempty"`
	EntitlementType     string                 `cbor:"entitlement_type,omitempty"`
	EligibilityPolicy   string                 `cbor:"eligibility_policy,omitempty"`
	IssuancePolicy      string                 `cbor:"issuance_policy,omitempty"`
	SupplyPolicy        string                 `cbor:"supply_policy,omitempty"`
	ExercisePolicy      string                 `cbor:"exercise_policy,omitempty"`
	LegalClassification string                 `cbor:"legal_classification,omitempty"`
	FundingSourceRef    string                 `cbor:"funding_source,omitempty"`
	PaymentFormulaHash  []byte                 `cbor:"payment_formula,omitempty"`
	DisputeResolution   string                 `cbor:"dispute_resolution,omitempty"`
	MetadataCommitment  []byte                 `cbor:"metadata_commitment,omitempty"`
	Evidence            []EvidenceRef          `cbor:"evidence,omitempty"`
	Conditions          []Condition            `cbor:"conditions,omitempty"`
	Permissions         []Permission           `cbor:"permissions"`
	EffectiveFrom       int64                  `cbor:"effective_from"`
	ExpiresAt           *int64                 `cbor:"expires_at,omitempty"`
	Transferability     TransferabilityPolicy  `cbor:"transferability"`
	Delegation          DelegationPolicy       `cbor:"delegation"`
	Revocation          RevocationPolicy       `cbor:"revocation"`
	Jurisdiction        Jurisdiction           `cbor:"jurisdiction"`
	LegalDocument       LegalDocumentRef       `cbor:"legal_document"`
	Settlement          SettlementRequirements `cbor:"settlement"`
	Approvals           []ApprovalRule         `cbor:"approvals,omitempty"`
	Extensions          map[string]string      `cbor:"extensions,omitempty"`
}
