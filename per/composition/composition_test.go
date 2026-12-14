package composition_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/per/composition"
	"github.com/pokd/pokd/per/types"
)

func component(id string, profile types.Profile, perms []types.Permission, obligation []byte, settlement string) composition.Component {
	return composition.Component{
		RightsID:       id,
		Profile:        profile,
		Permissions:    perms,
		ObligationHash: obligation,
		SettlementRef:  settlement,
	}
}

func perms(ps ...types.Permission) []types.Permission { return ps }

func base() *composition.Composition {
	return &composition.Composition{
		Components: []composition.Component{
			component("per:right:a", types.ProfileCore, perms(types.PermissionView, types.PermissionExercise), []byte{1}, "bank-a"),
			component("per:right:b", types.ProfileContract, perms(types.PermissionView, types.PermissionExercise), []byte{2}, "bank-b"),
			component("per:right:c", types.ProfileCore, perms(types.PermissionView), []byte{3}, "bank-c"),
		},
		Edges: []composition.Edge{{From: "per:right:a", To: "per:right:b", Kind: composition.EdgeRequires}},
	}
}

func TestValidateAccepts(t *testing.T) {
	require.NoError(t, composition.Validate(base()))
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]func(*composition.Composition){
		"nil components": func(c *composition.Composition) { c.Components = nil },
		"duplicate component": func(c *composition.Composition) {
			c.Components[1].RightsID = c.Components[0].RightsID
		},
		"self edge": func(c *composition.Composition) {
			c.Edges = append(c.Edges, composition.Edge{From: "per:right:a", To: "per:right:a", Kind: composition.EdgeBundles})
		},
		"unknown edge end": func(c *composition.Composition) {
			c.Edges = append(c.Edges, composition.Edge{From: "per:right:a", To: "per:right:zzz", Kind: composition.EdgeBundles})
		},
		"cycle": func(c *composition.Composition) {
			c.Edges = append(c.Edges, composition.Edge{From: "per:right:b", To: "per:right:a", Kind: composition.EdgeRequires})
		},
		"delegation widens scope": func(c *composition.Composition) {
			c.Components[0].Permissions = perms(types.PermissionView)
			c.Edges = []composition.Edge{{From: "per:right:a", To: "per:right:b", Kind: composition.EdgeDelegates}}
		},
		"empty permission intersection": func(c *composition.Composition) {
			c.Components[2].Permissions = perms(types.PermissionDelegate)
		},
		"conflicting settlement": func(c *composition.Composition) {
			c.Components[1].ObligationHash = c.Components[0].ObligationHash
			c.Components[1].SettlementRef = "bank-other"
		},
		"duplicate claim": func(c *composition.Composition) {
			c.Components[1].ObligationHash = c.Components[0].ObligationHash
			c.Components[1].SettlementRef = c.Components[0].SettlementRef
		},
		"excluded same obligation": func(c *composition.Composition) {
			c.Components[1].ObligationHash = c.Components[0].ObligationHash
			c.Components[1].SettlementRef = c.Components[0].SettlementRef
			c.Edges = []composition.Edge{{From: "per:right:a", To: "per:right:b", Kind: composition.EdgeExcludes}}
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := base()
			mutate(c)
			require.Error(t, composition.Validate(c))
		})
	}
}

func TestEffectivePermissionsIntersection(t *testing.T) {
	c := base()
	require.Equal(t, []types.Permission{types.PermissionView}, composition.EffectivePermissions(c))

	c.Components[2].Permissions = perms(types.PermissionExercise)
	require.Equal(t, []types.Permission{types.PermissionExercise}, composition.EffectivePermissions(c))
}

func TestAggregateProfile(t *testing.T) {
	c := base()
	require.Equal(t, types.ProfileContract, composition.AggregateProfile(c))

	c.Components[1].Profile = types.ProfileRegulated
	require.Equal(t, types.ProfileRegulated, composition.AggregateProfile(c))
}

func TestAggregateIDDeterministicAndOrderIndependent(t *testing.T) {
	a := base()
	idA, err := composition.AggregateID(a)
	require.NoError(t, err)

	b := base()
	// Reverse component and edge order.
	for i, j := 0, len(b.Components)-1; i < j; i, j = i+1, j-1 {
		b.Components[i], b.Components[j] = b.Components[j], b.Components[i]
	}
	idB, err := composition.AggregateID(b)
	require.NoError(t, err)
	require.Equal(t, idA, idB)
	require.Contains(t, idA, "per:composition:b")

	// A real change produces a different id.
	c := base()
	c.Components[2].Permissions = perms(types.PermissionExercise)
	idC, err := composition.AggregateID(c)
	require.NoError(t, err)
	require.NotEqual(t, idA, idC)
}

func TestAggregateIDRejectsInvalid(t *testing.T) {
	c := base()
	c.Components = nil
	_, err := composition.AggregateID(c)
	require.Error(t, err)
}
