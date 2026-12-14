// Package canonical provides deterministic CBOR encoding for PER documents.
package canonical

import (
	"fmt"

	"github.com/fxamacker/cbor/v2"
)

var (
	// encMode is RFC 8949 core deterministic encoding: shortest integer forms,
	// definite lengths, and bytewise-sorted map keys.
	encMode cbor.EncMode
	// decMode rejects duplicate keys, indefinite lengths, tags and deeply
	// nested or oversized documents.
	decMode cbor.DecMode
)

func init() {
	var err error
	encMode, err = cbor.CoreDetEncOptions().EncMode()
	if err != nil {
		panic(err)
	}
	decMode, err = cbor.DecOptions{
		DupMapKey:        cbor.DupMapKeyEnforcedAPF,
		IndefLength:      cbor.IndefLengthForbidden,
		TagsMd:           cbor.TagsForbidden,
		MaxNestedLevels:  32,
		MaxArrayElements: 1024,
		MaxMapPairs:      1024,
	}.DecMode()
	if err != nil {
		panic(err)
	}
}

// Encode returns the deterministic CBOR encoding of v.
// Structs must use explicit cbor tags; maps must be restricted to types whose
// keys sort deterministically.
func Encode(v any) ([]byte, error) {
	if v == nil {
		return nil, fmt.Errorf("canonical: cannot encode nil")
	}
	bz, err := encMode.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("canonical: encode: %w", err)
	}
	return bz, nil
}

// Decode decodes CBOR bytes into v with strict limits. It does not enforce
// canonical form on input; callers that verify ids re-encode and compare.
func Decode(bz []byte, v any) error {
	if err := decMode.Unmarshal(bz, v); err != nil {
		return fmt.Errorf("canonical: decode: %w", err)
	}
	return nil
}
