package types

import (
	"fmt"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the governance module name and store key.
const ModuleName = "governance"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Statuses.
const (
	BodyActive    = "active"
	BodySuspended = "suspended"

	MemberActive    = "active"
	MemberSuspended = "suspended"
	MemberRemoved   = "removed"

	ProposalVoting            = "voting"
	ProposalPassed            = "passed"
	ProposalRejected          = "rejected"
	ProposalExecuted          = "executed"
	ProposalExpired           = "expired"
	ProposalEmergencyActive   = "emergency_active"
	ProposalEmergencyExpired  = "emergency_expired"
	ProposalEmergencyRatified = "emergency_ratified"

	VoteYes     = "yes"
	VoteNo      = "no"
	VoteAbstain = "abstain"
)

// Executable action types.
const (
	ActionNone                     = "none"
	ActionAuthorityAddValidator    = "authority_add_validator"
	ActionAuthorityRemoveValidator = "authority_remove_validator"
	ActionAuthorityUpdatePower     = "authority_update_power"
	ActionAuthorityRotateKey       = "authority_rotate_key"
	ActionAuthorityUpdateParams    = "authority_update_params"
	ActionSettlementPause          = "settlement_pause"
	ActionSoftwareUpgrade          = "software_upgrade"
	ActionCancelUpgrade            = "cancel_upgrade"
)

// Security and oversight body ids used for emergency powers.
const (
	SecurityBodyID  = "security"
	OversightBodyID = "oversight"
)

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate record")
	ErrInvalid      = errorsmod.Register(ModuleName, 4, "invalid governance request")
	ErrState        = errorsmod.Register(ModuleName, 5, "invalid proposal state")
	ErrTimelock     = errorsmod.Register(ModuleName, 6, "timelock not elapsed")
	ErrQuorum       = errorsmod.Register(ModuleName, 7, "quorum or threshold not met")
)

var (
	ParamsKey        = []byte{0x00}
	BodyKeyPref      = []byte{0x01}
	MemberKeyPref    = []byte{0x02}
	MemberByBodyPref = []byte{0x03}
	ProposalKeyPref  = []byte{0x04}
	VoteKeyPref      = []byte{0x05}
	VoteByPropPref   = []byte{0x06}
	// EligibleKeyPref snapshots a proposal's eligible voter set at creation
	// (audit F-12): later roster changes must not swing quorum retroactively.
	EligibleKeyPref = []byte{0x07}
	// ActiveProposalKeyPref indexes proposals EndBlock must process
	// (Voting/EmergencyActive), so EndBlock never scans finalized history.
	ActiveProposalKeyPref = []byte{0x08}
	// EmergencySnapshotKeyPref stores pre-emergency state for deterministic
	// rollback upon expiration or oversight rejection.
	EmergencySnapshotKeyPref = []byte{0x09}
)

// BodyKey returns the store key for a body.
func BodyKey(id string) []byte { return keyWithField(BodyKeyPref, id) }

// MemberKey returns the store key for a body member.
func MemberKey(bodyID, did string) []byte {
	return keyWithField(keyWithField(MemberKeyPref, bodyID), did)
}

// MemberByBodyPrefix returns the member prefix for a body.
func MemberByBodyPrefix(bodyID string) []byte {
	return keyWithField(MemberKeyPref, bodyID)
}

// ProposalKey returns the store key for a proposal.
func ProposalKey(id string) []byte { return keyWithField(ProposalKeyPref, id) }

// VoteKey returns the store key for a vote.
func VoteKey(proposalID, did string) []byte {
	return keyWithField(keyWithField(VoteKeyPref, proposalID), did)
}

// VoteByProposalPrefix returns the vote prefix for a proposal.
func VoteByProposalPrefix(proposalID string) []byte {
	return keyWithField(VoteKeyPref, proposalID)
}

// EligibleKey returns the snapshot key for (proposal, member DID).
func EligibleKey(proposalID, did string) []byte {
	return keyWithField(keyWithField(EligibleKeyPref, proposalID), did)
}

// EligibleByProposalPrefix returns the snapshot prefix for a proposal.
func EligibleByProposalPrefix(proposalID string) []byte {
	return keyWithField(EligibleKeyPref, proposalID)
}

// ActiveProposalKey returns the EndBlock index key for a proposal.
func ActiveProposalKey(proposalID string) []byte {
	return keyWithField(ActiveProposalKeyPref, proposalID)
}

// EmergencySnapshotKey returns the rollback snapshot key for an emergency proposal.
func EmergencySnapshotKey(proposalID string) []byte {
	return keyWithField(EmergencySnapshotKeyPref, proposalID)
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

// Validate checks governance params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("governance: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("governance: invalid authority: %w", err)
	}
	if p.VotingPeriodBlocks <= 0 || p.TimelockBlocks < 0 || p.EmergencyDurationBlocks <= 0 {
		return fmt.Errorf("governance: invalid periods")
	}
	return nil
}

// Validate checks a body record.
func (b *BodyRecord) Validate() error {
	if b == nil || b.BodyId == "" {
		return fmt.Errorf("governance: invalid body")
	}
	if b.QuorumBps == 0 || b.QuorumBps > 10000 || b.ThresholdBps == 0 || b.ThresholdBps > 10000 {
		return fmt.Errorf("governance: quorum/threshold bps out of range")
	}
	switch b.Status {
	case BodyActive, BodySuspended:
	default:
		return fmt.Errorf("governance: invalid body status %q", b.Status)
	}
	return nil
}

// Validate checks governance genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	bodies := map[string]bool{}
	for i, b := range gs.Bodies {
		if err := b.Validate(); err != nil {
			return fmt.Errorf("governance: bodies[%d]: %w", i, err)
		}
		if bodies[b.BodyId] {
			return fmt.Errorf("governance: duplicate body %q", b.BodyId)
		}
		bodies[b.BodyId] = true
	}
	for i, m := range gs.Members {
		if m == nil || !bodies[m.BodyId] || m.Did == "" {
			return fmt.Errorf("governance: members[%d]: unknown body", i)
		}
		if _, err := sdk.AccAddressFromBech32(m.ControllerAddress); err != nil {
			return fmt.Errorf("governance: members[%d]: invalid controller", i)
		}
		switch m.Status {
		case MemberActive, MemberSuspended, MemberRemoved:
		default:
			return fmt.Errorf("governance: members[%d]: invalid status", i)
		}
	}
	proposals := map[string]bool{}
	for i, p := range gs.Proposals {
		if p == nil || p.ProposalId == "" || !bodies[p.BodyId] {
			return fmt.Errorf("governance: proposals[%d]: invalid", i)
		}
		if proposals[p.ProposalId] {
			return fmt.Errorf("governance: duplicate proposal %q", p.ProposalId)
		}
		proposals[p.ProposalId] = true
	}
	for i, s := range gs.EmergencySnapshots {
		if s == nil || s.ProposalId == "" || !proposals[s.ProposalId] {
			return fmt.Errorf("governance: emergency_snapshots[%d]: invalid", i)
		}
	}
	for i, ev := range gs.EligibleVoters {
		if ev == nil || ev.ProposalId == "" || !proposals[ev.ProposalId] {
			return fmt.Errorf("governance: eligible_voters[%d]: invalid", i)
		}
	}
	return nil
}

// ValidActionType reports whether an action type is executable.
func ValidActionType(a string) bool {
	switch a {
	case ActionNone, ActionAuthorityAddValidator, ActionAuthorityRemoveValidator,
		ActionAuthorityUpdatePower, ActionAuthorityRotateKey, ActionAuthorityUpdateParams,
		ActionSettlementPause, ActionSoftwareUpgrade, ActionCancelUpgrade:
		return true
	}
	return false
}

// BodyAllowsAction enforces body-level mandate separation so unrelated bodies
// cannot submit consensus validator or binary upgrade proposals.
func BodyAllowsAction(body *BodyRecord, actionType string) bool {
	if body == nil {
		return false
	}
	if actionType == ActionNone {
		return true
	}
	mandate := strings.ToLower(strings.TrimSpace(body.Mandate))
	id := strings.ToLower(strings.TrimSpace(body.BodyId))
	switch actionType {
	case ActionAuthorityAddValidator, ActionAuthorityRemoveValidator,
		ActionAuthorityUpdatePower, ActionAuthorityRotateKey,
		ActionAuthorityUpdateParams, ActionSoftwareUpgrade, ActionCancelUpgrade:
		return id == "protocol" || strings.Contains(mandate, "protocol") || strings.Contains(mandate, "consensus")
	case ActionSettlementPause:
		return id == "protocol" || id == SecurityBodyID || id == OversightBodyID ||
			strings.Contains(mandate, "protocol") || strings.Contains(mandate, "security") || strings.Contains(mandate, "oversight")
	default:
		return false
	}
}
