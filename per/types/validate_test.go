package types_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/per/types"
)

func validDefinition() *types.RightsDefinition {
	return &types.RightsDefinition{
		Protocol:        types.ProtocolVersion,
		Issuer:          "did:pokd:issuer1",
		Holder:          types.HolderRef{Kind: types.HolderDID, Value: "did:pokd:holder1"},
		Category:        types.CategoryContribution,
		Profile:         types.ProfileCore,
		Permissions:     []types.Permission{types.PermissionView, types.PermissionExercise, types.PermissionTransfer, types.PermissionDelegate},
		EffectiveFrom:   1700000000,
		Transferability: types.NonTransferable,
		Delegation:      types.DelegationNone,
		Revocation:      types.RevocationPolicy{Revokers: []string{"issuer"}, Unilateral: true},
		Jurisdiction:    types.Jurisdiction{Country: "CH"},
		LegalDocument:   types.LegalDocumentRef{Hash: bytes.Repeat([]byte{1}, 32), MediaType: "application/pdf"},
	}
}

func TestValidateAccepts(t *testing.T) {
	require.NoError(t, validDefinition().Validate())
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]func(*types.RightsDefinition){
		"nil":                func(d *types.RightsDefinition) {},
		"bad protocol":       func(d *types.RightsDefinition) { d.Protocol = "per/0" },
		"bad issuer":         func(d *types.RightsDefinition) { d.Issuer = "issuer" },
		"bad holder":         func(d *types.RightsDefinition) { d.Holder.Value = "" },
		"bad profile":        func(d *types.RightsDefinition) { d.Profile = "unknown" },
		"category/profile":   func(d *types.RightsDefinition) { d.Category = types.CategoryFundInterest },
		"no permissions":     func(d *types.RightsDefinition) { d.Permissions = nil },
		"unknown permission": func(d *types.RightsDefinition) { d.Permissions = []types.Permission{"hack"} },
		"duplicate permission": func(d *types.RightsDefinition) {
			d.Permissions = []types.Permission{types.PermissionView, types.PermissionView}
		},
		"bad effective time": func(d *types.RightsDefinition) { d.EffectiveFrom = 0 },
		"bad expiry": func(d *types.RightsDefinition) {
			exp := int64(1)
			d.ExpiresAt = &exp
		},
		"no revokers":     func(d *types.RightsDefinition) { d.Revocation.Revokers = nil },
		"unknown revoker": func(d *types.RightsDefinition) { d.Revocation.Revokers = []string{"anyone"} },
		"bad country":     func(d *types.RightsDefinition) { d.Jurisdiction.Country = "Switzerland" },
		"bad legal hash":  func(d *types.RightsDefinition) { d.LegalDocument.Hash = []byte{1} },
		"bad approval": func(d *types.RightsDefinition) {
			d.Approvals = []types.ApprovalRule{{Threshold: 3, Approvers: []string{"did:pokd:a", "did:pokd:b"}}}
		},
		"contract without settlement": func(d *types.RightsDefinition) {
			d.Profile = types.ProfileContract
			d.Category = types.CategoryPaymentClaim
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			var d *types.RightsDefinition
			if name != "nil" {
				d = validDefinition()
			}
			mutate(d)
			require.Error(t, d.Validate())
		})
	}
}

func TestMostRestrictive(t *testing.T) {
	require.Equal(t, types.ProfileRegulated, types.MostRestrictive(types.ProfileCore, types.ProfileRegulated))
	require.Equal(t, types.ProfileContract, types.MostRestrictive(types.ProfileContract, types.ProfileCore))
	require.Equal(t, types.ProfileCore, types.MostRestrictive(types.ProfileCore, types.ProfileCore))
}
