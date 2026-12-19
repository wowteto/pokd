package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the identity module name and store key.
const ModuleName = "identity"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Issuer statuses.
const (
	IssuerActive    = "active"
	IssuerInactive  = "inactive"
	IssuerSuspended = "suspended"
)

// Rights profiles.
const (
	ProfileCore      = "core"
	ProfileContract  = "contract"
	ProfileRegulated = "regulated"
)

var (
	ParamsKey       = []byte{0x00}
	IssuerKeyPrefix = []byte{0x01}
	PartyKeyPrefix  = []byte{0x02}
)

// IssuerKey returns the store key for an issuer.
func IssuerKey(did string) []byte {
	return append(append([]byte{}, IssuerKeyPrefix...), []byte(did)...)
}

// PartyKey returns the store key for a non-issuer party.
func PartyKey(did string) []byte {
	return append(append([]byte{}, PartyKeyPrefix...), []byte(did)...)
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

// Validate checks identity params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("identity: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("identity: invalid authority address: %w", err)
	}
	return nil
}

// Validate checks structural invariants of the issuer registry.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, issuer := range gs.Issuers {
		if issuer == nil {
			return fmt.Errorf("identity: issuers[%d] is nil", i)
		}
		if len(issuer.Did) < 8 || issuer.Did[:4] != "did:" {
			return fmt.Errorf("identity: issuers[%d]: did is invalid", i)
		}
		if seen[issuer.Did] {
			return fmt.Errorf("identity: duplicate issuer %q", issuer.Did)
		}
		seen[issuer.Did] = true
		if len(issuer.ControllerAddresses) == 0 {
			return fmt.Errorf("identity: issuer %q has no controllers", issuer.Did)
		}
		for _, addr := range issuer.ControllerAddresses {
			if _, err := sdk.AccAddressFromBech32(addr); err != nil {
				return fmt.Errorf("identity: issuer %q controller invalid: %w", issuer.Did, err)
			}
		}
		for _, profile := range issuer.Profiles {
			switch profile {
			case ProfileCore, ProfileContract, ProfileRegulated:
			default:
				return fmt.Errorf("identity: issuer %q has unknown profile %q", issuer.Did, profile)
			}
		}
		switch issuer.Status {
		case IssuerActive, IssuerInactive, IssuerSuspended:
		default:
			return fmt.Errorf("identity: issuer %q has unknown status %q", issuer.Did, issuer.Status)
		}
		for _, pa := range issuer.PaymentAddresses {
			if pa == nil {
				return fmt.Errorf("identity: issuer %q nil payment address", issuer.Did)
			}
			if _, _, err := NormalizePaymentAddress(pa.Rail, pa.Address); err != nil {
				return fmt.Errorf("identity: issuer %q: %w", issuer.Did, err)
			}
		}
	}
	seenParty := map[string]bool{}
	seenPayAddr := map[string]string{}
	for _, issuer := range gs.Issuers {
		for _, pa := range issuer.PaymentAddresses {
			r, a, _ := NormalizePaymentAddress(pa.Rail, pa.Address)
			k := r + "\x00" + a
			if owner, ok := seenPayAddr[k]; ok && owner != issuer.Did {
				return fmt.Errorf("identity: duplicate payment address (%s, %s)", r, a)
			}
			seenPayAddr[k] = issuer.Did
		}
	}
	for i, party := range gs.Parties {
		if party == nil {
			return fmt.Errorf("identity: parties[%d] is nil", i)
		}
		if len(party.Did) < 8 || party.Did[:4] != "did:" {
			return fmt.Errorf("identity: parties[%d]: did is invalid", i)
		}
		if seen[party.Did] || seenParty[party.Did] {
			return fmt.Errorf("identity: duplicate did %q", party.Did)
		}
		seenParty[party.Did] = true
		if len(party.ControllerAddresses) == 0 {
			return fmt.Errorf("identity: party %q has no controllers", party.Did)
		}
		for _, addr := range party.ControllerAddresses {
			if _, err := sdk.AccAddressFromBech32(addr); err != nil {
				return fmt.Errorf("identity: party %q controller invalid: %w", party.Did, err)
			}
		}
		for _, pa := range party.PaymentAddresses {
			if pa == nil {
				return fmt.Errorf("identity: party %q nil payment address", party.Did)
			}
			r, a, err := NormalizePaymentAddress(pa.Rail, pa.Address)
			if err != nil {
				return fmt.Errorf("identity: party %q: %w", party.Did, err)
			}
			k := r + "\x00" + a
			if owner, ok := seenPayAddr[k]; ok && owner != party.Did {
				return fmt.Errorf("identity: duplicate payment address (%s, %s)", r, a)
			}
			seenPayAddr[k] = party.Did
		}
	}
	return nil
}
