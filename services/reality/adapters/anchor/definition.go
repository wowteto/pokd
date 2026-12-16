package anchor

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/pokd/pokd/per/types"

	"github.com/pokd/pokd/services/reality/domain"
)

// BuildDefinition constructs the canonical PER definition committed on-chain
// for a reality object anchor. The definition itself never goes on-chain —
// only its CBOR bytes inside MsgIssueRight (chain stores the rights id +
// hashes). Profile PER-Core / PER-N: a non-financial commitment that this
// content reference was registered by this issuer at this time. It claims
// nothing about truth, ownership, or value.
func BuildDefinition(intent domain.AnchorIntent, issuerDID, jurisdiction string, nowUnix int64) (*types.RightsDefinition, error) {
	if issuer := intent.IssuerDID; issuer != "" {
		issuerDID = issuer
	}
	if !strings.HasPrefix(intent.HolderDID, "did:") {
		return nil, fmt.Errorf("%w: holder DID must be a did:... value (got %q)", domain.ErrValidation, intent.HolderDID)
	}
	mediaType := intent.MediaType
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	contentHash := sha256.Sum256([]byte(intent.ContentHash))
	metadataCommitment := sha256.Sum256([]byte("pokd/reality/object/v1\n" + intent.SubjectID + "\n" + intent.ContentHash))
	legalHash := sha256.Sum256([]byte("pokd-reality-anchor/legal/v1"))
	def := &types.RightsDefinition{
		Protocol:           types.ProtocolVersion,
		Issuer:             issuerDID,
		Holder:             types.HolderRef{Kind: types.HolderDID, Value: intent.HolderDID},
		Classification:     types.ClassificationNetwork,
		Category:           types.CategoryContribution,
		Profile:            types.ProfileCore,
		MetadataCommitment: metadataCommitment[:],
		Evidence: []types.EvidenceRef{{
			Hash:            contentHash[:],
			MediaType:       mediaType,
			URI:             intent.DataReference,
			Confidentiality: "public",
		}},
		Permissions:     []types.Permission{types.PermissionView, types.PermissionExercise},
		EffectiveFrom:   nowUnix,
		Transferability: types.NonTransferable,
		Delegation:      types.DelegationNone,
		Revocation:      types.RevocationPolicy{Revokers: []string{"issuer", "holder"}, Unilateral: true},
		Jurisdiction:    types.Jurisdiction{Country: jurisdiction},
		LegalDocument:   types.LegalDocumentRef{Hash: legalHash[:], MediaType: "text/plain"},
		Extensions: map[string]string{
			"anchor":            "reality-service",
			"content_hash":      intent.ContentHash,
			"reality_category":  intent.Category,
			"reality_object_id": intent.SubjectID,
		},
	}
	if err := def.Validate(); err != nil {
		return nil, fmt.Errorf("anchor definition invalid: %w", err)
	}
	return def, nil
}
