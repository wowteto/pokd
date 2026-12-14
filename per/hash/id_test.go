package hash_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/per/hash"
	"github.com/pokd/pokd/per/types"
)

func definition() *types.RightsDefinition {
	return &types.RightsDefinition{
		Protocol:        types.ProtocolVersion,
		Issuer:          "did:pokd:issuer1",
		Holder:          types.HolderRef{Kind: types.HolderDID, Value: "did:pokd:holder1"},
		Category:        types.CategoryContribution,
		Profile:         types.ProfileCore,
		Permissions:     []types.Permission{types.PermissionView},
		EffectiveFrom:   1700000000,
		Transferability: types.NonTransferable,
		Delegation:      types.DelegationNone,
		Revocation:      types.RevocationPolicy{Revokers: []string{"issuer"}},
		Jurisdiction:    types.Jurisdiction{Country: "CH"},
		LegalDocument:   types.LegalDocumentRef{Hash: bytes.Repeat([]byte{1}, 32), MediaType: "application/pdf"},
	}
}

func TestRightsIDIsDeterministic(t *testing.T) {
	_, id1, err := hash.RightsID(definition())
	require.NoError(t, err)
	_, id2, err := hash.RightsID(definition())
	require.NoError(t, err)
	require.Equal(t, id1, id2)
	require.Contains(t, id1, "per:right:b")
}

func TestRightsIDChangesOnMutation(t *testing.T) {
	_, base, err := hash.RightsID(definition())
	require.NoError(t, err)

	mutations := []func(*types.RightsDefinition){
		func(d *types.RightsDefinition) { d.Holder.Value = "did:pokd:holder2" },
		func(d *types.RightsDefinition) { d.Permissions = append(d.Permissions, types.PermissionExercise) },
		func(d *types.RightsDefinition) { d.EffectiveFrom++ },
		func(d *types.RightsDefinition) { d.Extensions = map[string]string{"pokd.example/field": "x"} },
	}
	for i, mutate := range mutations {
		d := definition()
		mutate(d)
		_, id, err := hash.RightsID(d)
		require.NoError(t, err)
		require.NotEqual(t, base, id, "mutation %d", i)
	}
}

func TestCanonicalMapOrder(t *testing.T) {
	a := definition()
	a.Extensions = map[string]string{"b": "2", "a": "1"}
	b := definition()
	b.Extensions = map[string]string{"a": "1", "b": "2"}

	_, idA, err := hash.RightsID(a)
	require.NoError(t, err)
	_, idB, err := hash.RightsID(b)
	require.NoError(t, err)
	require.Equal(t, idA, idB)
}
