package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the agent module name and store key.
const ModuleName = "agent"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Statuses.
const (
	AgentActive       = "active"
	AgentRevoked      = "revoked"
	DelegationActive  = "active"
	DelegationRevoked = "revoked"
	DelegationExpired = "expired"
	ApprovalPending   = "pending"
	ApprovalApproved  = "approved"
	ApprovalRejected  = "rejected"
	ApprovalUsed      = "used"
)

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate record")
	ErrInvalid      = errorsmod.Register(ModuleName, 4, "invalid agent request")
	ErrScope        = errorsmod.Register(ModuleName, 5, "action outside delegation scope")
	ErrLimit        = errorsmod.Register(ModuleName, 6, "spending or operation limit exceeded")
	ErrExpired      = errorsmod.Register(ModuleName, 7, "delegation expired")
	ErrApproval     = errorsmod.Register(ModuleName, 8, "approval required")
	ErrState        = errorsmod.Register(ModuleName, 9, "invalid state")
)

var (
	ParamsKey         = []byte{0x00}
	AgentKeyPref      = []byte{0x01}
	DelegationKeyPref = []byte{0x02}
	ApprovalKeyPref   = []byte{0x03}
	AuditKeyPref      = []byte{0x04}
	AuditByAgentPref  = []byte{0x05}
	ApprovalByDelPref = []byte{0x06}
	ChildDelByParPref = []byte{0x07}
)

// AgentKey returns the store key for an agent.
func AgentKey(did string) []byte { return keyWithField(AgentKeyPref, did) }

// DelegationKey returns the store key for a delegation.
func DelegationKey(id string) []byte { return keyWithField(DelegationKeyPref, id) }

// ApprovalKey returns the store key for an approval.
func ApprovalKey(id string) []byte { return keyWithField(ApprovalKeyPref, id) }

// AuditKey returns the store key for an audit record.
func AuditKey(id string) []byte { return keyWithField(AuditKeyPref, id) }

// AuditByAgentKey returns the audit index key.
func AuditByAgentKey(agentDID, actionID string) []byte {
	return keyWithField(keyWithField(AuditByAgentPref, agentDID), actionID)
}

// AuditByAgentPrefix returns the audit index prefix for an agent.
func AuditByAgentPrefix(agentDID string) []byte { return keyWithField(AuditByAgentPref, agentDID) }

// ApprovalByDelegationKey returns the approval index key.
func ApprovalByDelegationKey(delegationID, approvalID string) []byte {
	return keyWithField(keyWithField(ApprovalByDelPref, delegationID), approvalID)
}

// ApprovalByDelegationPrefix returns the approval index prefix.
func ApprovalByDelegationPrefix(delegationID string) []byte {
	return keyWithField(ApprovalByDelPref, delegationID)
}

// ChildDelegationKey indexes child delegations under a parent delegation for O(children) cascade revocation.
func ChildDelegationKey(parentID, childID string) []byte {
	return keyWithField(keyWithField(ChildDelByParPref, parentID), childID)
}

// ChildDelegationPrefix returns the child-delegation prefix for a parent delegation.
func ChildDelegationPrefix(parentID string) []byte {
	return keyWithField(ChildDelByParPref, parentID)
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

// Validate checks agent params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("agent: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("agent: invalid authority: %w", err)
	}
	if p.EpochLength <= 0 {
		return fmt.Errorf("agent: epoch_length must be positive")
	}
	return nil
}

// Validate checks a delegation record.
func (d *DelegationRecord) Validate() error {
	if d == nil || d.DelegationId == "" || d.AgentDid == "" || d.PrincipalDid == "" {
		return fmt.Errorf("agent: invalid delegation")
	}
	if len(d.AllowedOps) == 0 {
		return fmt.Errorf("agent: delegation requires allowed ops")
	}
	if d.MaxAmountPerTx < 0 || d.MaxAmountPerEpoch < 0 {
		return fmt.Errorf("agent: negative amount limits")
	}
	if d.MaxAmountPerTx > 0 && d.MaxAmountPerEpoch > 0 && d.MaxAmountPerEpoch < d.MaxAmountPerTx {
		return fmt.Errorf("agent: per-epoch limit below per-tx limit")
	}
	switch d.Status {
	case DelegationActive, DelegationRevoked, DelegationExpired:
	default:
		return fmt.Errorf("agent: invalid delegation status %q", d.Status)
	}
	return nil
}

// Validate checks agent genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seenAgent := map[string]bool{}
	for i, a := range gs.Agents {
		if a == nil || a.AgentDid == "" || a.PrincipalDid == "" {
			return fmt.Errorf("agent: agents[%d] invalid", i)
		}
		if _, err := sdk.AccAddressFromBech32(a.ControllerAddress); err != nil {
			return fmt.Errorf("agent: agents[%d]: invalid controller", i)
		}
		if seenAgent[a.AgentDid] {
			return fmt.Errorf("agent: duplicate agent %q", a.AgentDid)
		}
		seenAgent[a.AgentDid] = true
	}
	seenDel := map[string]bool{}
	for i, d := range gs.Delegations {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("agent: delegations[%d]: %w", i, err)
		}
		if seenDel[d.DelegationId] {
			return fmt.Errorf("agent: duplicate delegation %q", d.DelegationId)
		}
		seenDel[d.DelegationId] = true
		if !seenAgent[d.AgentDid] {
			return fmt.Errorf("agent: delegations[%d]: unknown agent", i)
		}
	}
	return nil
}
