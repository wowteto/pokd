package reality

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Offer signing: Ed25519 over domain-separated canonical JSON of the offer
// (all fields except Signature/Status/timestamps). The server verifies on
// create; clients use SignOffer with their key.

const offerDomain = "pokd/reality/offer/v1"

type offerSigning struct {
	ID                 string   `json:"id"`
	ObjectID           string   `json:"object_id"`
	SellerID           string   `json:"seller_id"`
	SellerAuthorityRef string   `json:"seller_authority_reference"`
	Version            int      `json:"version"`
	PricingModel       string   `json:"pricing_model"`
	PriceMinor         int64    `json:"price_minor"`
	Currency           string   `json:"currency"`
	BillingUnit        string   `json:"billing_unit"`
	MinimumQuantity    int64    `json:"minimum_quantity,omitempty"`
	MaximumQuantity    int64    `json:"maximum_quantity,omitempty"`
	LicenseTemplateID  string   `json:"license_template_id"`
	RightsGranted      []string `json:"rights_granted,omitempty"`
	DeliveryMethod     string   `json:"delivery_method,omitempty"`
	DeliveryFormat     string   `json:"delivery_format,omitempty"`
	FulfillmentModel   string   `json:"fulfillment_model"`
	TermsHash          string   `json:"terms_hash,omitempty"`
	ExpiresAtUnix      int64    `json:"expires_at_unix,omitempty"`
	Nonce              uint64   `json:"nonce"`
}

func offerSigningOf(o *Offer) offerSigning {
	s := offerSigning{
		ID: o.ID, ObjectID: o.ObjectID, SellerID: o.SellerID,
		SellerAuthorityRef: o.SellerAuthorityRef, Version: o.Version,
		PricingModel: o.PricingModel, PriceMinor: o.PriceMinor, Currency: o.Currency,
		BillingUnit: o.BillingUnit, MinimumQuantity: o.MinimumQuantity,
		MaximumQuantity: o.MaximumQuantity, LicenseTemplateID: o.LicenseTemplateID,
		RightsGranted: o.RightsGranted, DeliveryMethod: o.DeliveryMethod,
		DeliveryFormat: o.DeliveryFormat, FulfillmentModel: o.FulfillmentModel,
		TermsHash: o.TermsHash, Nonce: o.Nonce,
	}
	if o.ExpiresAt != nil {
		s.ExpiresAtUnix = o.ExpiresAt.Unix()
	}
	return s
}

func offerBytes(o *Offer) ([]byte, error) {
	bz, err := json.Marshal(offerSigningOf(o))
	if err != nil {
		return nil, err
	}
	return append([]byte(offerDomain+"\n"), bz...), nil
}

// SignOffer signs an offer with priv and fills Signature + SignerPublicKey.
func SignOffer(o *Offer, priv ed25519.PrivateKey) error {
	bz, err := offerBytes(o)
	if err != nil {
		return err
	}
	pub := priv.Public().(ed25519.PublicKey)
	o.SignerPublicKey = hex.EncodeToString(pub)
	o.Signature = hex.EncodeToString(ed25519.Sign(priv, bz))
	return nil
}

// VerifyOfferSignature checks signature against the declared signer key.
func VerifyOfferSignature(o *Offer) error {
	if o.SignerPublicKey == "" || o.Signature == "" {
		return fmt.Errorf("%w: offer signature missing", ErrValidation)
	}
	pub, err := hex.DecodeString(o.SignerPublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: offer signer key invalid", ErrValidation)
	}
	sig, err := hex.DecodeString(o.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("%w: offer signature invalid", ErrValidation)
	}
	bz, err := offerBytes(o)
	if err != nil {
		return err
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), bz, sig) {
		return fmt.Errorf("%w: offer signature verification failed", ErrValidation)
	}
	return nil
}
