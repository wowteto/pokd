package types

import (
	"encoding/binary"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	perlifecycle "github.com/pokd/pokd/per/lifecycle"
)

// ModuleName is the rights module name and store key.
const ModuleName = "rights"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

var (
	ParamsKey                  = []byte{0x00}
	RightKeyPrefix             = []byte{0x01}
	CompositionKeyPrefix       = []byte{0x02}
	ApprovalKeyPrefix          = []byte{0x03}
	DelegationKeyPrefix        = []byte{0x04}
	RightByHolderKeyPrefix     = []byte{0x05}
	DelegationByRightKeyPrefix = []byte{0x06}
)

// RightByHolderPrefix returns the secondary index prefix for rights held by holderRef.
func RightByHolderPrefix(holderRef string) []byte {
	key := append(append([]byte{}, RightByHolderKeyPrefix...), []byte(holderRef)...)
	return append(key, 0x00)
}

// RightByHolderKey returns the secondary index key for (holderRef, rightsID).
func RightByHolderKey(holderRef, rightsID string) []byte {
	return append(RightByHolderPrefix(holderRef), []byte(rightsID)...)
}

// DelegationByRightPrefix returns the secondary index prefix for delegations on a right.
func DelegationByRightPrefix(rightsID string) []byte {
	key := append(append([]byte{}, DelegationByRightKeyPrefix...), []byte(rightsID)...)
	return append(key, 0x00)
}

// DelegationByRightKey returns the secondary index key for (rightsID, delegationID).
func DelegationByRightKey(rightsID, delegationID string) []byte {
	return append(DelegationByRightPrefix(rightsID), []byte(delegationID)...)
}

// DelegationKey returns the store key for a delegation record.
func DelegationKey(delegationID string) []byte {
	return append(append([]byte{}, DelegationKeyPrefix...), append([]byte(delegationID), 0x00)...)
}

// Delegation statuses.
const (
	DelegationActive  = "active"
	DelegationRevoked = "revoked"
)

// RightKey returns the store key for a rights record.
func RightKey(rightsID string) []byte {
	return append(append([]byte{}, RightKeyPrefix...), []byte(rightsID)...)
}

// CompositionKey returns the store key for a composition record.
func CompositionKey(aggregateID string) []byte {
	return append(append([]byte{}, CompositionKeyPrefix...), []byte(aggregateID)...)
}

// ApprovalKey returns the store key for one approval.
func ApprovalKey(rightsID string, ruleIndex uint32, approver string) []byte {
	key := append(append([]byte{}, ApprovalKeyPrefix...), []byte(rightsID)...)
	key = append(key, 0x00)
	var idx [4]byte
	binary.BigEndian.PutUint32(idx[:], ruleIndex)
	key = append(key, idx[:]...)
	key = append(key, 0x00)
	return append(key, []byte(approver)...)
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

// Validate checks rights params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("rights: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("rights: invalid authority address: %w", err)
	}
	return nil
}

// Validate checks a rights record.
func (r *RightsRecord) Validate() error {
	if r == nil {
		return fmt.Errorf("rights: record is nil")
	}
	if r.RightsId == "" {
		return fmt.Errorf("rights: rights_id is required")
	}
	if len(r.Issuer) < 8 || r.Issuer[:4] != "did:" {
		return fmt.Errorf("rights: issuer must be a DID")
	}
	if r.HolderRef == "" {
		return fmt.Errorf("rights: holder_ref is required")
	}
	if r.Category == "" || r.Profile == "" {
		return fmt.Errorf("rights: category and profile are required")
	}
	if len(r.JurisdictionCountry) != 2 {
		return fmt.Errorf("rights: jurisdiction country must be 2 letters")
	}
	if !perlifecycle.State(r.State).Known() {
		return fmt.Errorf("rights: unknown state %q", r.State)
	}
	if r.Version == 0 {
		return fmt.Errorf("rights: version must be positive")
	}
	if r.IssuedAt <= 0 || r.EffectiveFrom <= 0 {
		return fmt.Errorf("rights: timestamps are required")
	}
	if r.ExpiresAt != 0 && r.ExpiresAt <= r.EffectiveFrom {
		return fmt.Errorf("rights: expires_at must be after effective_from")
	}
	return nil
}

// Validate checks the rights genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seenRights := map[string]bool{}
	for i, r := range gs.Rights {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("rights: rights[%d]: %w", i, err)
		}
		if seenRights[r.RightsId] {
			return fmt.Errorf("rights: duplicate right %q", r.RightsId)
		}
		seenRights[r.RightsId] = true
	}
	seenComp := map[string]bool{}
	for i, c := range gs.Compositions {
		if c == nil || c.AggregateId == "" {
			return fmt.Errorf("rights: compositions[%d] is invalid", i)
		}
		if seenComp[c.AggregateId] {
			return fmt.Errorf("rights: duplicate composition %q", c.AggregateId)
		}
		seenComp[c.AggregateId] = true
	}
	seenApproval := map[string]bool{}
	for i, a := range gs.Approvals {
		if a == nil || a.RightsId == "" || a.Approver == "" {
			return fmt.Errorf("rights: approvals[%d] is invalid", i)
		}
		if !seenRights[a.RightsId] {
			return fmt.Errorf("rights: approvals[%d]: unknown rights_id %q", i, a.RightsId)
		}
		key := fmt.Sprintf("%s\x00%d\x00%s", a.RightsId, a.RuleIndex, a.Approver)
		if seenApproval[key] {
			return fmt.Errorf("rights: approvals[%d]: duplicate approval", i)
		}
		seenApproval[key] = true
	}
	return nil
}
