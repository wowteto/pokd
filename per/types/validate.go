package types

import (
	"fmt"
	"strings"
)

// Validate checks a rights definition for structural correctness and
// profile/category consistency. Issuer authorization is enforced on-chain, not
// here.
func (d *RightsDefinition) Validate() error {
	if d == nil {
		return fmt.Errorf("per: definition is nil")
	}
	if d.Protocol != ProtocolVersion {
		return fmt.Errorf("per: unsupported protocol %q", d.Protocol)
	}
	if d.SchemaVersion != "" && d.SchemaVersion != "2.0" {
		return fmt.Errorf("per: unsupported schema_version %q", d.SchemaVersion)
	}
	if err := d.validateClassification(); err != nil {
		return err
	}
	if len(d.PaymentFormulaHash) != 0 && len(d.PaymentFormulaHash) != 32 {
		return fmt.Errorf("per: payment_formula hash must be 32 bytes")
	}
	if len(d.MetadataCommitment) != 0 && len(d.MetadataCommitment) != 32 {
		return fmt.Errorf("per: metadata commitment must be 32 bytes")
	}
	if !strings.HasPrefix(d.Issuer, "did:") || len(d.Issuer) < 8 {
		return fmt.Errorf("per: issuer must be a DID")
	}
	if err := d.Holder.validate(); err != nil {
		return err
	}
	if d.Profile.Rank() < 0 {
		return fmt.Errorf("per: unknown profile %q", d.Profile)
	}
	if !AllowedIn(d.Category, d.Profile) {
		return fmt.Errorf("per: category %q is not allowed in profile %q", d.Category, d.Profile)
	}
	if len(d.Permissions) == 0 {
		return fmt.Errorf("per: at least one permission is required")
	}
	seenPerm := map[Permission]bool{}
	for _, p := range d.Permissions {
		if !knownPermission(p) {
			return fmt.Errorf("per: unknown permission %q", p)
		}
		if seenPerm[p] {
			return fmt.Errorf("per: duplicate permission %q", p)
		}
		seenPerm[p] = true
	}
	if d.EffectiveFrom <= 0 {
		return fmt.Errorf("per: effective_from must be a positive unix time")
	}
	if d.ExpiresAt != nil && *d.ExpiresAt <= d.EffectiveFrom {
		return fmt.Errorf("per: expires_at must be after effective_from")
	}
	if d.Transferability != NonTransferable && d.Transferability != IssuerApproved && d.Transferability != FreeWithPolicy {
		return fmt.Errorf("per: unknown transferability %q", d.Transferability)
	}
	if d.Delegation != DelegationNone && d.Delegation != DelegationScoped && d.Delegation != DelegationFull {
		return fmt.Errorf("per: unknown delegation %q", d.Delegation)
	}
	// Audit F-09b: policy fields and the permissions list must agree — a
	// transferable right must grant the transfer permission, and a delegable
	// right must grant the delegate permission. Handlers re-check both.
	if d.Transferability != NonTransferable && !seenPerm[PermissionTransfer] {
		return fmt.Errorf("per: transferable rights must include the transfer permission")
	}
	if d.Delegation != DelegationNone && !seenPerm[PermissionDelegate] {
		return fmt.Errorf("per: delegable rights must include the delegate permission")
	}
	if len(d.Revocation.Revokers) == 0 {
		return fmt.Errorf("per: revocation policy requires at least one revoker")
	}
	for _, r := range d.Revocation.Revokers {
		switch r {
		case "issuer", "holder", "governance", "court":
		default:
			return fmt.Errorf("per: unknown revoker %q", r)
		}
	}
	if len(d.Jurisdiction.Country) != 2 || strings.ToUpper(d.Jurisdiction.Country) != d.Jurisdiction.Country {
		return fmt.Errorf("per: jurisdiction country must be ISO 3166-1 alpha-2 uppercase")
	}
	if len(d.LegalDocument.Hash) != 32 {
		return fmt.Errorf("per: legal document hash must be 32 bytes")
	}
	if d.LegalDocument.MediaType == "" {
		return fmt.Errorf("per: legal document media type is required")
	}
	for i, e := range d.Evidence {
		if len(e.Hash) != 32 {
			return fmt.Errorf("per: evidence[%d] hash must be 32 bytes", i)
		}
		if e.MediaType == "" {
			return fmt.Errorf("per: evidence[%d] media type is required", i)
		}
	}
	for i, a := range d.Approvals {
		if a.Threshold == 0 {
			return fmt.Errorf("per: approvals[%d] threshold must be positive", i)
		}
		if int(a.Threshold) > len(a.Approvers) {
			return fmt.Errorf("per: approvals[%d] threshold exceeds approver count", i)
		}
		seen := map[string]bool{}
		for _, approver := range a.Approvers {
			if !strings.HasPrefix(approver, "did:") {
				return fmt.Errorf("per: approvals[%d] approver must be a DID", i)
			}
			if seen[approver] {
				return fmt.Errorf("per: approvals[%d] duplicate approver", i)
			}
			seen[approver] = true
		}
	}
	if d.Profile == ProfileContract || d.Profile == ProfileRegulated {
		if d.Settlement.ProviderClass == "" || d.Settlement.Currency == "" {
			return fmt.Errorf("per: settlement provider_class and currency are required for profile %q", d.Profile)
		}
	}
	return nil
}

// validateClassification enforces 3.0 classification/profile/category consistency.
// Empty classification (legacy 1.0 definitions) is always allowed.
func (d *RightsDefinition) validateClassification() error {
	switch d.Classification {
	case "":
		return nil
	case ClassificationNetwork:
		if d.Profile != ProfileCore {
			return fmt.Errorf("per: PER-N requires core profile")
		}
		switch d.Category {
		case CategoryRevenue, CategoryOwnership, CategoryFundInterest, CategoryPaymentClaim:
			return fmt.Errorf("per: PER-N cannot use financial category %q", d.Category)
		}
	case ClassificationService:
		if d.Profile != ProfileContract {
			return fmt.Errorf("per: PER-S requires contract profile")
		}
		switch d.Category {
		case CategoryService, CategoryReward, CategoryPaymentClaim:
		default:
			return fmt.Errorf("per: PER-S category must be service/reward/payment claim")
		}
	case ClassificationProject:
		if d.Profile != ProfileContract && d.Profile != ProfileRegulated {
			return fmt.Errorf("per: PER-P requires contract or regulated profile")
		}
		if d.Category == CategoryGovernance {
			return fmt.Errorf("per: PER-P cannot use governance category")
		}
	case ClassificationGovernance:
		if d.Profile != ProfileCore {
			return fmt.Errorf("per: PER-G requires core profile")
		}
		if d.Category != CategoryGovernance {
			return fmt.Errorf("per: PER-G requires governance category")
		}
	case ClassificationMarket:
		if d.Profile != ProfileRegulated {
			return fmt.Errorf("per: PER-M requires regulated profile")
		}
		if d.Transferability == FreeWithPolicy {
			return fmt.Errorf("per: PER-M cannot be freely transferable")
		}
	default:
		return fmt.Errorf("per: unknown classification %q", d.Classification)
	}
	return nil
}

func (h HolderRef) validate() error {
	if h.Value == "" {
		return fmt.Errorf("per: holder value is required")
	}
	switch h.Kind {
	case HolderDID:
		if !strings.HasPrefix(h.Value, "did:") {
			return fmt.Errorf("per: holder of kind did must be a DID")
		}
	case HolderCommitment, HolderPredicate:
		// Opaque but bounded; formats are validated by the commitment scheme.
		if len(h.Value) < 8 || len(h.Value) > 256 {
			return fmt.Errorf("per: holder reference length out of range")
		}
	default:
		return fmt.Errorf("per: unknown holder kind %q", h.Kind)
	}
	return nil
}

func knownPermission(p Permission) bool {
	switch p {
	case PermissionExercise, PermissionTransfer, PermissionDelegate, PermissionRevoke, PermissionView:
		return true
	default:
		return false
	}
}
