package types

import (
	"encoding/binary"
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
	// GrantKeyPref tracks outstanding feegrant spend limits per
	// (sponsor, grantee) so total grants cannot exceed the sponsor budget
	// (audit F-11). Value: 8-byte big-endian outstanding limit.
	GrantKeyPref = []byte{0x03}
	// UsageTxKeyPref indexes recorded usage tx hashes for idempotency
	// (audit F-11): the same usage event may be recorded only once.
	UsageTxKeyPref = []byte{0x04}
	// AccountReservedKeyPref tracks total active unspent sponsor budget reserved
	// per sponsor AccountAddress so one balance cannot back multiple sponsors.
	AccountReservedKeyPref = []byte{0x05}
	// SyncedFeeKeyPref tracks actual spend observed from live x/feegrant
	// spend-limit decreases per sponsor (R3-09 fix).
	SyncedFeeKeyPref = []byte{0x06}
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
	binary.BigEndian.PutUint64(b[:], epoch)
	return append(key, b[:]...)
}

// GrantKey returns the outstanding-allowance key for (sponsor, grantee).
func GrantKey(sponsorID, grantee string) []byte {
	key := append(append([]byte{}, GrantKeyPref...), []byte(sponsorID)...)
	key = append(key, 0x00)
	return append(key, []byte(grantee)...)
}

// GrantsBySponsorPrefix returns the prefix of all grant keys for a sponsor.
func GrantsBySponsorPrefix(sponsorID string) []byte {
	key := append(append([]byte{}, GrantKeyPref...), []byte(sponsorID)...)
	return append(key, 0x00)
}

// UsageTxKey returns the idempotency key for a recorded usage tx hash.
func UsageTxKey(sponsorID, txHash string) []byte {
	key := append(append([]byte{}, UsageTxKeyPref...), []byte(sponsorID)...)
	key = append(key, 0x00)
	return append(key, []byte(txHash)...)
}

// AccountReservedKey returns the store key for an account's total reserved budget.
func AccountReservedKey(accountAddress string) []byte {
	return append(append([]byte{}, AccountReservedKeyPref...), []byte(accountAddress)...)
}

// SyncedFeeKey returns the store key for synced feegrant spend of a sponsor.
func SyncedFeeKey(sponsorID string) []byte {
	return append(append([]byte{}, SyncedFeeKeyPref...), []byte(sponsorID)...)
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
