package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the sponsorship module name and store key.
const ModuleName = "sponsorship"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Sponsor statuses.
const (
	StatusActive  = "active"
	StatusRevoked = "revoked"
)

// BaseDenom is the internal accounting unit used for sponsorship budgets.
const BaseDenom = "upokd"

var (
	ParamsKey      = []byte{0x00}
	SponsorKeyPref = []byte{0x01}
	UsageKeyPref   = []byte{0x02}
)

// SponsorKey returns the store key for a sponsor.
func SponsorKey(id string) []byte {
	return append(append([]byte{}, SponsorKeyPref...), append([]byte(id), 0x00)...)
}

// UsageKey returns the store key for an epoch usage record.
func UsageKey(id string, epoch uint64) []byte {
	key := append(append([]byte{}, UsageKeyPref...), []byte(id)...)
	key = append(key, 0x00)
	var b [8]byte
	for i := 7; i >= 0; i-- {
		b[7-i] = byte(epoch >> (uint(i) * 8))
	}
	return append(key, b[:]...)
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

// Validate checks a sponsor record.
func (s *SponsorRecord) Validate() error {
	if s == nil || s.SponsorId == "" {
		return fmt.Errorf("sponsorship: invalid sponsor")
	}
	_, err := sdk.AccAddressFromBech32(s.AccountAddress)
	if err != nil {
		return fmt.Errorf("sponsorship: invalid sponsor account: %w", err)
	}
	if s.BudgetUpokd <= 0 {
		return fmt.Errorf("sponsorship: budget must be positive")
	}
	if s.SpentTotalUpokd < 0 || s.SpentTotalUpokd > s.BudgetUpokd {
		return fmt.Errorf("sponsorship: spent exceeds budget")
	}
	if s.Status != StatusActive && s.Status != StatusRevoked {
		return fmt.Errorf("sponsorship: invalid status %q", s.Status)
	}
	return nil
}

// Validate checks sponsorship params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("sponsorship: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("sponsorship: invalid authority: %w", err)
	}
	if p.EpochLength <= 0 {
		return fmt.Errorf("sponsorship: epoch_length must be positive")
	}
	return nil
}
