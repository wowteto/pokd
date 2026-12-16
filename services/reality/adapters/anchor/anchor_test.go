package anchor

import (
	"context"
	"strings"
	"testing"

	perhash "github.com/pokd/pokd/per/hash"

	"github.com/pokd/pokd/services/reality/domain"
)

func testIntent() domain.AnchorIntent {
	return domain.AnchorIntent{
		SubjectID: "obj_123", HolderDID: "did:pokd:holder1",
		ContentHash: "sha256:abc123", DataReference: "https://storage.example/v.mp4",
		MediaType: "video/mp4", Category: "C",
	}
}

func TestBuildDefinitionValidatesAndDeterministic(t *testing.T) {
	def1, err := BuildDefinition(testIntent(), "did:pokd:reality-anchor", "CH", 1700000000)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if err := def1.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	_, id1, err := perhash.RightsID(def1)
	if err != nil {
		t.Fatal(err)
	}
	def2, _ := BuildDefinition(testIntent(), "did:pokd:reality-anchor", "CH", 1700000000)
	_, id2, _ := perhash.RightsID(def2)
	if id1 != id2 {
		t.Fatalf("non-deterministic rights id: %s vs %s", id1, id2)
	}
	other := testIntent()
	other.ContentHash = "sha256:different"
	def3, _ := BuildDefinition(other, "did:pokd:reality-anchor", "CH", 1700000000)
	_, id3, _ := perhash.RightsID(def3)
	if id1 == id3 {
		t.Fatalf("content change must change rights id")
	}
	if !strings.HasPrefix(id1, "per:right:") {
		t.Fatalf("rights id format: %s", id1)
	}
}

func TestBuildDefinitionRejectsNonDIDHolder(t *testing.T) {
	intent := testIntent()
	intent.HolderDID = "not-a-did"
	if _, err := BuildDefinition(intent, "did:pokd:reality-anchor", "CH", 1700000000); err == nil {
		t.Fatalf("non-DID holder accepted")
	}
}

func TestAddressVector(t *testing.T) {
	// Vector proven against sdk/typescript wallet.js (importWallet).
	addr, pub, err := AddressFromPrivKeyHex("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	if addr != "pokd1w508d6qejxtdg4y5r3zarvary0c5xw7knhe6u5" {
		t.Fatalf("address mismatch: %s", addr)
	}
	if len(pub) != 33 {
		t.Fatalf("compressed pubkey len=%d", len(pub))
	}
}

func TestFakeAnchor(t *testing.T) {
	f := NewFakeAnchor("")
	ref1, err := f.AnchorObject(context.Background(), testIntent())
	if err != nil {
		t.Fatal(err)
	}
	if ref1.ChainID != "fake-anchor-dev" || !strings.HasPrefix(ref1.RightsID, "per:right:") || ref1.TxHash == "" {
		t.Fatalf("fake ref: %+v", ref1)
	}
	ref2, _ := f.AnchorObject(context.Background(), testIntent())
	if ref2.RightsID != ref1.RightsID || f.Count() != 1 {
		t.Fatalf("fake anchor not idempotent: %+v count=%d", ref2, f.Count())
	}
	bad := testIntent()
	bad.HolderDID = "nope"
	if _, err := f.AnchorObject(context.Background(), bad); err == nil {
		t.Fatalf("fake anchor accepted non-DID holder")
	}
}

func TestProtoRoundtrip(t *testing.T) {
	raw := concat(fieldString(1, "pokd1abc"), fieldVarint(3, 42), fieldBytes(4, []byte{1, 2, 3}))
	fields, err := parseProtoFields(raw)
	if err != nil {
		t.Fatal(err)
	}
	if strField(fields, 1) != "pokd1abc" || intField(fields, 3) != 42 {
		t.Fatalf("parse mismatch: %+v", fields)
	}
	if len(fields[4]) != 1 || fields[4][0].Bytes[2] != 3 {
		t.Fatalf("bytes field mismatch")
	}
}
