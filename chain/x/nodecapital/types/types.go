package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the nodecapital module name and store key.
const ModuleName = "nodecapital"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Node types.
const (
	NodeMobile    = "mobile"
	NodeHome      = "home"
	NodeValidator = "validator"
	NodeEdge      = "edge"
)

// Node statuses.
const (
	NodeActive    = "active"
	NodeSuspended = "suspended"
	NodeExited    = "exited"
)

// Project statuses.
const (
	ProjectPublished = "published"
	ProjectSuspended = "suspended"
	ProjectClosed    = "closed"
)

// Support types.
const (
	SupportDonation  = "A"
	SupportLease     = "B"
	SupportRevenue   = "C"
	SupportFinancing = "D"
)

// Order states.
const (
	OrderOpen             = "open"
	OrderAccepted         = "accepted"
	OrderCompleted        = "completed"
	OrderCustomerAccepted = "customer_accepted"
	OrderRevenueRecorded  = "revenue_recorded"
	OrderCancelled        = "cancelled"
)

// Revenue states.
const (
	RevenueRecorded = "recorded"
	RevenueSettled  = "settled"
)

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate record")
	ErrInvalid      = errorsmod.Register(ModuleName, 4, "invalid node-capital request")
	ErrState        = errorsmod.Register(ModuleName, 5, "invalid state")
	ErrBudget       = errorsmod.Register(ModuleName, 6, "budget not funded")
	ErrLegalGate    = errorsmod.Register(ModuleName, 7, "legal review required")
	ErrUnsettled    = errorsmod.Register(ModuleName, 8, "settlement not confirmed")
	ErrProof        = errorsmod.Register(ModuleName, 9, "contribution proof missing")
)

var (
	ParamsKey           = []byte{0x00}
	NodeKeyPref         = []byte{0x01}
	ProjectKeyPref      = []byte{0x02}
	IntentKeyPref       = []byte{0x03}
	IntentByProjectPref = []byte{0x04}
	OrderKeyPref        = []byte{0x05}
	RevenueKeyPref      = []byte{0x06}
	PerformanceKeyPref  = []byte{0x07}
	// SettlementUseKeyPref marks settlements already linked to a revenue
	// (audit F-13d: one settlement settles at most one revenue).
	SettlementUseKeyPref = []byte{0x08}
)

// NodeKey returns the store key for a node.
func NodeKey(id string) []byte { return keyWithField(NodeKeyPref, id) }

// ProjectKey returns the store key for a project.
func ProjectKey(id string) []byte { return keyWithField(ProjectKeyPref, id) }

// IntentKey returns the store key for a support intent.
func IntentKey(id string) []byte { return keyWithField(IntentKeyPref, id) }

// IntentByProjectKey returns the project intent index key.
func IntentByProjectKey(projectID, intentID string) []byte {
	return keyWithField(keyWithField(IntentByProjectPref, projectID), intentID)
}

// IntentByProjectPrefix returns the index prefix for a project.
func IntentByProjectPrefix(projectID string) []byte {
	return keyWithField(IntentByProjectPref, projectID)
}

// OrderKey returns the store key for an order.
func OrderKey(id string) []byte { return keyWithField(OrderKeyPref, id) }

// RevenueKey returns the store key for a revenue record.
func RevenueKey(id string) []byte { return keyWithField(RevenueKeyPref, id) }

// PerformanceKey returns the store key for performance metrics.
func PerformanceKey(nodeID string) []byte { return keyWithField(PerformanceKeyPref, nodeID) }

// SettlementUseKey returns the store key marking a consumed settlement.
func SettlementUseKey(settlementID string) []byte {
	return keyWithField(SettlementUseKeyPref, settlementID)
}

func keyWithField(prefix []byte, field string) []byte {
	key := append(append([]byte{}, prefix...), []byte(field)...)
	return append(key, 0x00)
}

// PrefixEndBytes returns the end key for a prefix.
func PrefixEndBytes(prefix []byte) []byte {
	if len(prefix) == 0 {
		return nil
	}
	end := make([]byte, len(prefix))
	copy(end, prefix)
	for i := len(end) - 1; i >= 0; i-- {
		if end[i] < 0xff {
			end[i]++
			return end[:i+1]
		}
	}
	return nil
}

// ValidNodeType reports whether t is a known node type.
func ValidNodeType(t string) bool {
	switch t {
	case NodeMobile, NodeHome, NodeValidator, NodeEdge:
		return true
	}
	return false
}

// ValidSupportType reports whether t is A/B/C/D.
func ValidSupportType(t string) bool {
	return t == SupportDonation || t == SupportLease || t == SupportRevenue || t == SupportFinancing
}

// IsGatedSupport reports whether a type requires legal review (C/D).
func IsGatedSupport(t string) bool {
	return t == SupportRevenue || t == SupportFinancing
}

// Validate checks params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("nodecapital: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("nodecapital: invalid authority: %w", err)
	}
	return nil
}

func disclosureHashes(p *ProjectRecord) [][]byte {
	return [][]byte{
		p.TitleHash, p.EquipmentHash, p.UseOfFundsHash, p.OperationsPlanHash,
		p.ServiceCapacityHash, p.CustomerProofHash, p.OperatingCostHash,
		p.RiskDisclosureHash, p.ExitTermsHash,
	}
}

// Validate checks a project record including the C/D legal gate.
func (p *ProjectRecord) Validate() error {
	if p == nil || p.ProjectId == "" || p.OperatorDid == "" {
		return fmt.Errorf("nodecapital: invalid project")
	}
	if !ValidNodeType(p.NodeType) {
		return fmt.Errorf("nodecapital: invalid node type %q", p.NodeType)
	}
	if p.BudgetAmount <= 0 || p.Currency == "" {
		return fmt.Errorf("nodecapital: budget and currency are required")
	}
	for i, h := range disclosureHashes(p) {
		if len(h) != 32 {
			return fmt.Errorf("nodecapital: disclosure hash %d must be 32 bytes", i)
		}
	}
	if len(p.SupportTypes) == 0 {
		return fmt.Errorf("nodecapital: at least one support type is required")
	}
	gated := false
	for _, t := range p.SupportTypes {
		if !ValidSupportType(t) {
			return fmt.Errorf("nodecapital: unknown support type %q", t)
		}
		if IsGatedSupport(t) {
			gated = true
		}
	}
	if gated && len(p.LegalReviewHash) != 32 {
		return fmt.Errorf("nodecapital: support types C/D require a legal review hash")
	}
	if len(p.LegalReviewHash) != 0 && len(p.LegalReviewHash) != 32 {
		return fmt.Errorf("nodecapital: legal review hash must be 32 bytes when present")
	}
	switch p.Status {
	case ProjectPublished, ProjectSuspended, ProjectClosed:
	default:
		return fmt.Errorf("nodecapital: invalid project status %q", p.Status)
	}
	return nil
}

// Validate checks a revenue record's arithmetic.
func (r *RevenueRecord) Validate() error {
	if r == nil || r.RevenueId == "" || r.OrderId == "" {
		return fmt.Errorf("nodecapital: invalid revenue record")
	}
	if r.GrossAmount < 0 || r.OperatingCost < 0 || r.Reserve < 0 || r.TaxAmount < 0 {
		return fmt.Errorf("nodecapital: negative revenue amounts")
	}
	// Stepwise clamped deduction + overflow-safe shares, mirroring the msg
	// path exactly (audit residual: direct multiplication overflowed in
	// Validate for very large distributable amounts).
	distributable := r.GrossAmount
	for _, cost := range []int64{r.OperatingCost, r.TaxAmount, r.Reserve} {
		distributable -= cost
		if distributable < 0 {
			distributable = 0
		}
	}
	if r.DistributableProfit != distributable {
		return fmt.Errorf("nodecapital: distributable profit mismatch")
	}
	if uint64(r.OperatorBps)+uint64(r.BackerBps) > 10000 {
		return fmt.Errorf("nodecapital: share bps exceed 10000")
	}
	shareOf := func(bps uint32) int64 {
		b := int64(bps)
		return (distributable/10000)*b + (distributable%10000)*b/10000
	}
	if r.OperatorShare != shareOf(r.OperatorBps) {
		return fmt.Errorf("nodecapital: operator share mismatch")
	}
	if r.BackerShare != shareOf(r.BackerBps) {
		return fmt.Errorf("nodecapital: backer share mismatch")
	}
	switch r.State {
	case RevenueRecorded, RevenueSettled:
	default:
		return fmt.Errorf("nodecapital: invalid revenue state %q", r.State)
	}
	if r.State == RevenueSettled && r.SettlementId == "" {
		return fmt.Errorf("nodecapital: settled revenue requires a settlement id")
	}
	return nil
}

// Validate checks a performance record.
func (r *PerformanceRecord) Validate() error {
	if r == nil || r.NodeId == "" {
		return fmt.Errorf("nodecapital: invalid performance record")
	}
	for _, v := range []uint32{r.UptimeBps, r.AccuracyBps, r.TaskCompletionBps, r.SecurityBps, r.ReliabilityBps, r.CostEfficiencyBps} {
		if v > 10000 {
			return fmt.Errorf("nodecapital: bps metric out of range")
		}
	}
	if r.LatencyMs < 0 {
		return fmt.Errorf("nodecapital: negative latency")
	}
	return nil
}

// Validate checks nodecapital genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	nodes := map[string]bool{}
	for i, n := range gs.Nodes {
		if n == nil || n.NodeId == "" || !ValidNodeType(n.NodeType) {
			return fmt.Errorf("nodecapital: nodes[%d] invalid", i)
		}
		switch n.Status {
		case NodeActive, NodeSuspended, NodeExited:
		default:
			return fmt.Errorf("nodecapital: nodes[%d] invalid status", i)
		}
		if nodes[n.NodeId] {
			return fmt.Errorf("nodecapital: duplicate node %q", n.NodeId)
		}
		nodes[n.NodeId] = true
	}
	projects := map[string]*ProjectRecord{}
	for i, p := range gs.Projects {
		if err := p.Validate(); err != nil {
			return fmt.Errorf("nodecapital: projects[%d]: %w", i, err)
		}
		if projects[p.ProjectId] != nil {
			return fmt.Errorf("nodecapital: duplicate project %q", p.ProjectId)
		}
		projects[p.ProjectId] = p
	}
	for i, intent := range gs.Intents {
		if intent == nil || projects[intent.ProjectId] == nil {
			return fmt.Errorf("nodecapital: intents[%d]: unknown project", i)
		}
	}
	orders := map[string]bool{}
	for i, o := range gs.Orders {
		if o == nil || o.OrderId == "" || !nodes[o.NodeId] {
			return fmt.Errorf("nodecapital: orders[%d]: unknown node", i)
		}
		if orders[o.OrderId] {
			return fmt.Errorf("nodecapital: duplicate order %q", o.OrderId)
		}
		orders[o.OrderId] = true
	}
	for i, r := range gs.Revenues {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("nodecapital: revenues[%d]: %w", i, err)
		}
		if !orders[r.OrderId] {
			return fmt.Errorf("nodecapital: revenues[%d]: unknown order", i)
		}
	}
	for i, perf := range gs.Performances {
		if err := perf.Validate(); err != nil {
			return fmt.Errorf("nodecapital: performances[%d]: %w", i, err)
		}
		if !nodes[perf.NodeId] {
			return fmt.Errorf("nodecapital: performances[%d]: unknown node", i)
		}
	}
	return nil
}
