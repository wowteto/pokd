// Package hash computes PER content identifiers.
package hash

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"

	"github.com/pokd/pokd/per/canonical"
	"github.com/pokd/pokd/per/types"
)

// Domain separation tags.
const (
	DomainRightsV1      = "per/rights/v1"
	DomainCompositionV1 = "per/composition/v1"
)

// Digest hashes domain || canonicalCBOR(v) with SHA-256.
func Digest(domain string, v any) ([]byte, error) {
	bz, err := canonical.Encode(v)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write(bz)
	return h.Sum(nil), nil
}

// RightsID returns the raw digest and the human-readable multibase id of a
// rights definition.
func RightsID(d *types.RightsDefinition) ([]byte, string, error) {
	raw, err := Digest(DomainRightsV1, d)
	if err != nil {
		return nil, "", err
	}
	return raw, "per:right:" + MultibaseBase32(raw), nil
}

// MultibaseBase32 encodes bytes as multibase base32 (lowercase, no padding,
// prefix "b").
func MultibaseBase32(bz []byte) string {
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	return "b" + strings.ToLower(enc.EncodeToString(bz))
}
