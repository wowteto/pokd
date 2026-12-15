package domain

import (
	"crypto/ed25519"
	"testing"
)

func TestForbiddenKeyNested(t *testing.T) {
	v := map[string]any{"a": map[string]any{"b": []any{map[string]any{"Email": "x@y.z"}}}}
	k, bad := ContainsForbiddenKey(v)
	if !bad || k != "Email" {
		t.Fatalf("expected forbidden Email, got %q bad=%v", k, bad)
	}
	if _, bad := ContainsForbiddenKey(map[string]any{"title": "ok"}); bad {
		t.Fatalf("false positive")
	}
}

func TestCoarseLocation(t *testing.T) {
	prec, lat, lon := CoarseLocation(39.9042, 116.4074)
	if prec != "coarse" || lat != 39.9 || lon != 116.4 {
		t.Fatalf("%s %v %v", prec, lat, lon)
	}
}

func TestOfferSignVerify(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	o := &Offer{
		ID: NewID("off"), ObjectID: "obj_1", SellerID: "did:pokd:s1",
		SellerAuthorityRef: "auth:s1", Version: 1, PricingModel: "FIXED",
		PriceMinor: 100, Currency: "USD", BillingUnit: "per_image",
		LicenseTemplateID: "lic-1", FulfillmentModel: "AUTOMATIC", Nonce: 1,
	}
	if err := SignOffer(o, priv); err != nil {
		t.Fatal(err)
	}
	if err := VerifyOfferSignature(o); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	o.PriceMinor = 999
	if err := VerifyOfferSignature(o); err == nil {
		t.Fatalf("tampered offer accepted")
	}
}

func TestValidateOfferRequiresUnit(t *testing.T) {
	o := &Offer{PricingModel: "FIXED", Currency: "USD", SellerID: "s", SellerAuthorityRef: "a"}
	if err := ValidateOffer(o); err == nil {
		t.Fatalf("offer without billing unit accepted")
	}
}
