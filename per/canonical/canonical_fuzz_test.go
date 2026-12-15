package canonical_test

import (
	"bytes"
	"testing"

	"github.com/pokd/pokd/per/canonical"
	"github.com/pokd/pokd/per/types"
)

func seedDefinition() *types.RightsDefinition {
	return &types.RightsDefinition{
		Protocol: types.ProtocolVersion,
		Issuer:   "did:pokd:issuer1",
		Holder:   types.HolderRef{Kind: types.HolderDID, Value: "did:pokd:holder1"},
		Category: types.CategoryContribution,
		Profile:  types.ProfileCore,
		Permissions: []types.Permission{
			types.PermissionView, types.PermissionExercise,
			types.PermissionTransfer, types.PermissionDelegate,
		},
		EffectiveFrom:   1700000000,
		Transferability: types.NonTransferable,
		Delegation:      types.DelegationNone,
		Revocation:      types.RevocationPolicy{Revokers: []string{"issuer"}},
		Jurisdiction:    types.Jurisdiction{Country: "CH"},
		LegalDocument: types.LegalDocumentRef{
			Hash:      bytes.Repeat([]byte{1}, 32),
			MediaType: "application/pdf",
		},
	}
}

// FuzzDecodeRightsDefinition fuzzes canonical CBOR decoding of PER
// definitions: decoding must never panic, and any successfully decoded
// value must re-encode deterministically (round-trip stability).
func FuzzDecodeRightsDefinition(f *testing.F) {
	valid, err := canonical.Encode(seedDefinition())
	if err != nil {
		f.Fatalf("seed encode: %v", err)
	}
	f.Add(valid)
	f.Add([]byte{})
	f.Add([]byte{0xFF})
	f.Add([]byte("not cbor at all"))

	f.Fuzz(func(t *testing.T, data []byte) {
		var def types.RightsDefinition
		if err := canonical.Decode(data, &def); err != nil {
			return
		}
		bz, err := canonical.Encode(&def)
		if err != nil {
			t.Fatalf("re-encode of decoded definition failed: %v", err)
		}
		var def2 types.RightsDefinition
		if err := canonical.Decode(bz, &def2); err != nil {
			t.Fatalf("re-decode of re-encoded definition failed: %v", err)
		}
		bz2, err := canonical.Encode(&def2)
		if err != nil {
			t.Fatalf("second re-encode failed: %v", err)
		}
		if !bytes.Equal(bz, bz2) {
			t.Fatalf("non-deterministic re-encoding:\n%x\n%x", bz, bz2)
		}
	})
}

// FuzzDecodeAny fuzzes decoding into a generic map: must never panic.
func FuzzDecodeAny(f *testing.F) {
	f.Add([]byte{0xA0})
	f.Add([]byte{0x83, 0x01, 0x02, 0x03})
	f.Fuzz(func(t *testing.T, data []byte) {
		var v map[string]any
		_ = canonical.Decode(data, &v)
	})
}
