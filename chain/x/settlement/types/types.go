package types

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the settlement module name and store key.
const ModuleName = "settlement"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Provider statuses.
const (
	ProviderActive    = "active"
	ProviderSuspended = "suspended"
	ProviderRevoked   = "revoked"
)

// Settlement statuses.
const (
	SettlementPending  = "pending"
	SettlementSettled  = "settled"
	SettlementFailed   = "failed"
	SettlementDisputed = "disputed"
)

var (
	ParamsKey         = []byte{0x00}
	ProviderKeyPref   = []byte{0x01}
	SettlementKeyPref = []byte{0x02}
	// ConfirmationHashKeyPref indexes settlements by confirmation evidence
	// hash (audit R3-01/R3-02: one evidence item settles one obligation).
	ConfirmationHashKeyPref = []byte{0x03}
	// ProviderRefKeyPref indexes settlements by (provider_id, provider_ref).
	ProviderRefKeyPref = []byte{0x04}
)

// ProviderKey returns the store key for a provider.
func ProviderKey(id string) []byte {
	return append(append([]byte{}, ProviderKeyPref...), append([]byte(id), 0x00)...)
}

// SettlementKey returns the store key for a settlement.
func SettlementKey(id string) []byte {
	return append(append([]byte{}, SettlementKeyPref...), append([]byte(id), 0x00)...)
}

// ConfirmationHashKey returns the evidence-uniqueness index key.
func ConfirmationHashKey(hash []byte) []byte {
	return append(append([]byte{}, ConfirmationHashKeyPref...), hash...)
}

// ProviderRefKey returns the (provider, provider_ref) uniqueness index key.
func ProviderRefKey(providerID, providerRef string) []byte {
	key := append(append([]byte{}, ProviderRefKeyPref...), []byte(providerID)...)
	key = append(key, 0x00)
	return append(key, []byte(providerRef)...)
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

// SettlementID derives a deterministic settlement id.
func SettlementID(providerID, rightsID, rewardID string, amount int64, nonce uint64) string {
	h := sha256.New()
	h.Write([]byte("pokd/settlement/v1"))
	h.Write([]byte(providerID))
	h.Write([]byte(rightsID))
	h.Write([]byte(rewardID))
	var b [8]byte
	// Two's-complement bit pattern: a deterministic encoding, not an
	// arithmetic conversion. Callers validate amount > 0 before deriving ids.
	binary.BigEndian.PutUint64(b[:], uint64(amount)) // #nosec G115 -- bit-pattern encoding of a validated amount
	h.Write(b[:])
	binary.BigEndian.PutUint64(b[:], nonce)
	h.Write(b[:])
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Validate checks settlement params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("settlement: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("settlement: invalid authority: %w", err)
	}
	if p.MaxSettlementAmount < 0 {
		return fmt.Errorf("settlement: max_settlement_amount must be non-negative")
	}
	return nil
}

// Validate checks a provider record.
func (r *ProviderRecord) Validate() error {
	if r == nil || r.ProviderId == "" {
		return fmt.Errorf("settlement: invalid provider")
	}
	if _, err := sdk.AccAddressFromBech32(r.SignerAddress); err != nil {
		return fmt.Errorf("settlement: invalid provider signer: %w", err)
	}
	switch r.Status {
	case ProviderActive, ProviderSuspended, ProviderRevoked:
	default:
		return fmt.Errorf("settlement: invalid provider status %q", r.Status)
	}
	return nil
}

// Validate checks a settlement record.
func (r *SettlementRecord) Validate() error {
	if r == nil || r.SettlementId == "" {
		return fmt.Errorf("settlement: invalid record")
	}
	if r.Amount <= 0 || r.Currency == "" || r.ProviderId == "" {
		return fmt.Errorf("settlement: amount, currency and provider are required")
	}
	switch r.Status {
	case SettlementPending, SettlementSettled, SettlementFailed, SettlementDisputed:
	default:
		return fmt.Errorf("settlement: invalid status %q", r.Status)
	}
	if r.Status == SettlementSettled && len(r.ConfirmationHash) != 32 {
		return fmt.Errorf("settlement: settled requires a confirmation hash")
	}
	return nil
}
