package domain

import "fmt"

// Domain validators used by the application layer. They encode §2/§3/§5
// structural rules independent of any transport or storage.

func ValidateObject(o *RealityObject) error {
	if err := require(validCategories[o.Category], "category must be A..I"); err != nil {
		return err
	}
	if err := require(validPrimaryTypes[o.PrimaryType], "primary_type required and must be in taxonomy"); err != nil {
		return err
	}
	if o.PrivacyClass == "" {
		o.PrivacyClass = "PUBLIC_METADATA"
	}
	if err := require(validPrivacyClasses[o.PrivacyClass], "invalid privacy_class"); err != nil {
		return err
	}
	return require(o.ContentHash != "" && o.DataReference != "" && o.PublisherID != "",
		"content_hash, data_reference and publisher_id required")
}

func ValidateOffer(o *Offer) error {
	if err := require(validPricingModels[o.PricingModel], "pricing_model must be FIXED, PER_UNIT or QUOTED"); err != nil {
		return err
	}
	if err := require(o.BillingUnit != "", "billing_unit required: a price without a unit is invalid"); err != nil {
		return err
	}
	if err := require(o.Currency != "", "currency required"); err != nil {
		return err
	}
	if err := require(len(o.RightsGranted) > 0 || o.LicenseTemplateID != "",
		"rights scope required: a price without rights scope is incomplete"); err != nil {
		return err
	}
	if err := require(o.SellerID != "" && o.SellerAuthorityRef != "",
		"seller_id and seller_authority_reference required"); err != nil {
		return err
	}
	if o.PricingModel != "QUOTED" {
		if err := require(o.PriceMinor >= 0, "price_minor must be >= 0"); err != nil {
			return err
		}
	}
	if o.FulfillmentModel == "" {
		o.FulfillmentModel = "AUTOMATIC"
	}
	return require(validFulfillmentModels[o.FulfillmentModel], "invalid fulfillment_model")
}

func ValidateRightClass(class string) error {
	return require(validRightClasses[class], "right_class must be PER_CORE, PER_CONTRACT or PER_REGULATED")
}

func ValidateProofType(t string) error {
	return require(validProofTypes[t], "proof_type must be POK, POI, POC, POV, POU or POUC_PRICING")
}

// ErrRegulatedDisabled marks PER-Regulated issuance (legal gate L2-L4 open).
var ErrRegulatedDisabled = fmt.Errorf("%w: PER_REGULATED issuance is disabled pending legal review", ErrForbidden)
