// Package composition implements PER rights composition safety.
package composition

import (
	"bytes"
	"fmt"

	"github.com/pokd/pokd/per/hash"
	"github.com/pokd/pokd/per/types"
)

// EdgeKind is a composition relationship.
type EdgeKind string

const (
	EdgeRequires  EdgeKind = "requires"
	EdgeBundles   EdgeKind = "bundles"
	EdgeDelegates EdgeKind = "delegates"
	EdgeExcludes  EdgeKind = "excludes"
)

// Limits.
const (
	MaxComponents = 256
	MaxDepth      = 16
)

// Edge is a directed relationship between components.
type Edge struct {
	From string   `cbor:"from"`
	To   string   `cbor:"to"`
	Kind EdgeKind `cbor:"kind"`
}

// Component is one right participating in a composition.
type Component struct {
	RightsID       string             `cbor:"rights_id"`
	Profile        types.Profile      `cbor:"profile"`
	Permissions    []types.Permission `cbor:"permissions"`
	ObligationHash []byte             `cbor:"obligation_hash,omitempty"`
	SettlementRef  string             `cbor:"settlement_ref,omitempty"`
}

// Composition is a DAG of rights plus rules.
type Composition struct {
	Components []Component `cbor:"components"`
	Edges      []Edge      `cbor:"edges"`
	Rules      []string    `cbor:"rules,omitempty"`
}

// Validate enforces acyclicity, depth and size caps, no privilege escalation,
// no duplicate claims, no conflicting settlement and no contradictory
// exclusions.
func Validate(c *Composition) error {
	if c == nil {
		return fmt.Errorf("composition: nil")
	}
	if len(c.Components) == 0 {
		return fmt.Errorf("composition: at least one component is required")
	}
	if len(c.Components) > MaxComponents {
		return fmt.Errorf("composition: at most %d components are allowed", MaxComponents)
	}

	byID := make(map[string]Component, len(c.Components))
	for i, comp := range c.Components {
		if comp.RightsID == "" {
			return fmt.Errorf("composition: components[%d]: rights_id is required", i)
		}
		if _, exists := byID[comp.RightsID]; exists {
			return fmt.Errorf("composition: duplicate component %q", comp.RightsID)
		}
		if comp.Profile.Rank() < 0 {
			return fmt.Errorf("composition: components[%d]: unknown profile", i)
		}
		if len(comp.Permissions) == 0 {
			return fmt.Errorf("composition: components[%d]: permissions required", i)
		}
		byID[comp.RightsID] = comp
	}

	adj := make(map[string][]string, len(byID))
	for i, e := range c.Edges {
		if e.From == e.To {
			return fmt.Errorf("composition: edges[%d]: self edge", i)
		}
		if _, ok := byID[e.From]; !ok {
			return fmt.Errorf("composition: edges[%d]: unknown from %q", i, e.From)
		}
		if _, ok := byID[e.To]; !ok {
			return fmt.Errorf("composition: edges[%d]: unknown to %q", i, e.To)
		}
		switch e.Kind {
		case EdgeRequires, EdgeBundles, EdgeDelegates, EdgeExcludes:
		default:
			return fmt.Errorf("composition: edges[%d]: unknown kind %q", i, e.Kind)
		}
		if e.Kind != EdgeExcludes {
			adj[e.From] = append(adj[e.From], e.To)
		}
	}

	// Cycle detection and longest-path depth (dependency edges only).
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(byID))
	depth := make(map[string]int, len(byID))
	var visit func(id string) (int, error)
	visit = func(id string) (int, error) {
		switch color[id] {
		case gray:
			return 0, fmt.Errorf("composition: cycle involving %q", id)
		case black:
			return depth[id], nil
		}
		color[id] = gray
		maxChild := 0
		for _, next := range adj[id] {
			d, err := visit(next)
			if err != nil {
				return 0, err
			}
			if d > maxChild {
				maxChild = d
			}
		}
		color[id] = black
		depth[id] = maxChild + 1
		return depth[id], nil
	}
	for id := range byID {
		d, err := visit(id)
		if err != nil {
			return err
		}
		if d > MaxDepth {
			return fmt.Errorf("composition: depth %d exceeds maximum %d", d, MaxDepth)
		}
	}

	// No privilege escalation: effective permissions are the intersection.
	effective := EffectivePermissions(c)
	if len(effective) == 0 {
		return fmt.Errorf("composition: components share no permissions")
	}

	// Delegation never widens scope.
	for _, e := range c.Edges {
		if e.Kind != EdgeDelegates {
			continue
		}
		from := permissionSet(byID[e.From].Permissions)
		for _, p := range byID[e.To].Permissions {
			if !from[p] {
				return fmt.Errorf("composition: delegation from %q to %q widens scope with %q", e.From, e.To, p)
			}
		}
	}

	// No duplicate claims with conflicting settlement.
	obligations := make(map[string]string)
	for _, comp := range c.Components {
		if len(comp.ObligationHash) == 0 {
			continue
		}
		key := string(comp.ObligationHash)
		if ref, seen := obligations[key]; seen {
			if ref != comp.SettlementRef {
				return fmt.Errorf("composition: conflicting settlement instructions for one obligation")
			}
			return fmt.Errorf("composition: duplicate claim on one obligation")
		}
		obligations[key] = comp.SettlementRef
	}

	// Excluded components must not represent the same obligation.
	for _, e := range c.Edges {
		if e.Kind != EdgeExcludes {
			continue
		}
		a, b := byID[e.From], byID[e.To]
		if len(a.ObligationHash) > 0 && bytes.Equal(a.ObligationHash, b.ObligationHash) {
			return fmt.Errorf("composition: excluded components share an obligation")
		}
	}

	return nil
}

// EffectivePermissions returns the intersection of all component permissions.
func EffectivePermissions(c *Composition) []types.Permission {
	if c == nil || len(c.Components) == 0 {
		return nil
	}
	effective := permissionSet(c.Components[0].Permissions)
	for _, comp := range c.Components[1:] {
		set := permissionSet(comp.Permissions)
		for p := range effective {
			if !set[p] {
				delete(effective, p)
			}
		}
	}
	out := make([]types.Permission, 0, len(effective))
	for p := range effective {
		out = append(out, p)
	}
	// Deterministic order.
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// AggregateProfile returns the most restrictive component profile.
func AggregateProfile(c *Composition) types.Profile {
	profile := types.ProfileCore
	if c == nil {
		return profile
	}
	for _, comp := range c.Components {
		profile = types.MostRestrictive(profile, comp.Profile)
	}
	return profile
}

// AggregateID returns a content id for the normalized composition.
func AggregateID(c *Composition) (string, error) {
	if err := Validate(c); err != nil {
		return "", err
	}
	normalized := &Composition{
		Components: append([]Component{}, c.Components...),
		Edges:      append([]Edge{}, c.Edges...),
		Rules:      append([]string{}, c.Rules...),
	}
	sortStrings(normalized.Rules)
	sortEdges(normalized.Edges)
	sortComponents(normalized.Components)

	raw, err := hash.Digest(hash.DomainCompositionV1, normalized)
	if err != nil {
		return "", err
	}
	return "per:composition:" + hash.MultibaseBase32(raw), nil
}

func permissionSet(perms []types.Permission) map[types.Permission]bool {
	set := make(map[types.Permission]bool, len(perms))
	for _, p := range perms {
		set[p] = true
	}
	return set
}

func sortStrings(s []string) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}

func sortEdges(e []Edge) {
	for i := 0; i < len(e); i++ {
		for j := i + 1; j < len(e); j++ {
			if edgeLess(e[j], e[i]) {
				e[i], e[j] = e[j], e[i]
			}
		}
	}
}

func edgeLess(a, b Edge) bool {
	if a.From != b.From {
		return a.From < b.From
	}
	if a.To != b.To {
		return a.To < b.To
	}
	return a.Kind < b.Kind
}

func sortComponents(c []Component) {
	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			if c[j].RightsID < c[i].RightsID {
				c[i], c[j] = c[j], c[i]
			}
		}
	}
}
