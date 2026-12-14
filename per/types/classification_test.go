package types_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/per/types"
)

func TestClassificationValidation(t *testing.T) {
	// Legacy (no classification) remains valid.
	require.NoError(t, validDefinition().Validate())

	cases := []struct {
		name   string
		mutate func(*types.RightsDefinition)
		valid  bool
	}{
		{"PER-N core contribution", func(d *types.RightsDefinition) { d.Classification = types.ClassificationNetwork }, true},
		{"PER-N regulated rejected", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationNetwork
			d.Profile = types.ProfileRegulated
			d.Category = types.CategoryRevenue
		}, false},
		{"PER-N financial category rejected", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationNetwork
			d.Category = types.CategoryPaymentClaim
		}, false},
		{"PER-S contract service", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationService
			d.Profile = types.ProfileContract
			d.Category = types.CategoryService
			d.Settlement = types.SettlementRequirements{ProviderClass: "mock-bank", Currency: "USD", RequiresConfirmation: true}
		}, true},
		{"PER-S core rejected", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationService
		}, false},
		{"PER-P contract lease", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationProject
			d.Profile = types.ProfileContract
			d.Category = types.CategoryService
			d.ProjectID = "proj1"
			d.Settlement = types.SettlementRequirements{ProviderClass: "mock-bank", Currency: "USD", RequiresConfirmation: true}
		}, true},
		{"PER-G governance", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationGovernance
			d.Category = types.CategoryGovernance
		}, true},
		{"PER-G wrong category", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationGovernance
		}, false},
		{"PER-M regulated restricted transfer", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationMarket
			d.Profile = types.ProfileRegulated
			d.Category = types.CategoryRevenue
			d.Transferability = types.IssuerApproved
			d.Settlement = types.SettlementRequirements{ProviderClass: "mock-bank", Currency: "USD", RequiresConfirmation: true}
		}, true},
		{"PER-M free transfer rejected", func(d *types.RightsDefinition) {
			d.Classification = types.ClassificationMarket
			d.Profile = types.ProfileRegulated
			d.Category = types.CategoryRevenue
			d.Transferability = types.FreeWithPolicy
			d.Settlement = types.SettlementRequirements{ProviderClass: "mock-bank", Currency: "USD", RequiresConfirmation: true}
		}, false},
		{"unknown classification", func(d *types.RightsDefinition) { d.Classification = "PER-X" }, false},
		{"bad schema version", func(d *types.RightsDefinition) { d.SchemaVersion = "3.0" }, false},
		{"schema 2.0 ok", func(d *types.RightsDefinition) { d.SchemaVersion = "2.0" }, true},
		{"bad payment formula len", func(d *types.RightsDefinition) { d.PaymentFormulaHash = []byte{1} }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := validDefinition()
			tc.mutate(d)
			err := d.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
