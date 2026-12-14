package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "sponsor not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate sponsor")
	ErrQuota        = errorsmod.Register(ModuleName, 4, "sponsorship quota exceeded")
	ErrBudget       = errorsmod.Register(ModuleName, 5, "sponsorship budget exceeded")
	ErrExpired      = errorsmod.Register(ModuleName, 6, "sponsorship expired")
	ErrInvalid      = errorsmod.Register(ModuleName, 7, "invalid sponsorship")
)

// Validate checks sponsorship genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, s := range gs.Sponsors {
		if err := s.Validate(); err != nil {
			return fmt.Errorf("sponsorship: sponsors[%d]: %w", i, err)
		}
		if seen[s.SponsorId] {
			return fmt.Errorf("sponsorship: duplicate sponsor %q", s.SponsorId)
		}
		seen[s.SponsorId] = true
	}
	for _, u := range gs.Usages {
		if u == nil || !seen[u.SponsorId] {
			return fmt.Errorf("sponsorship: usage for unknown sponsor")
		}
	}
	return nil
}
