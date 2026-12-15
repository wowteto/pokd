package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate settlement")
	ErrInvalid      = errorsmod.Register(ModuleName, 4, "invalid settlement")
	ErrState        = errorsmod.Register(ModuleName, 5, "invalid settlement state")
)

// Validate checks settlement genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seenP := map[string]bool{}
	for i, p := range gs.Providers {
		if err := p.Validate(); err != nil {
			return fmt.Errorf("settlement: providers[%d]: %w", i, err)
		}
		if seenP[p.ProviderId] {
			return fmt.Errorf("settlement: duplicate provider %q", p.ProviderId)
		}
		seenP[p.ProviderId] = true
	}
	seenS := map[string]bool{}
	seenHash := map[string]bool{}
	seenRef := map[string]bool{}
	for i, s := range gs.Settlements {
		if err := s.Validate(); err != nil {
			return fmt.Errorf("settlement: settlements[%d]: %w", i, err)
		}
		if seenS[s.SettlementId] {
			return fmt.Errorf("settlement: duplicate settlement %q", s.SettlementId)
		}
		seenS[s.SettlementId] = true
		if !seenP[s.ProviderId] {
			return fmt.Errorf("settlement: settlements[%d]: unknown provider", i)
		}
		// Evidence uniqueness must survive export/import (audit R3-01/R3-10).
		if len(s.ConfirmationHash) > 0 {
			hk := string(s.ConfirmationHash)
			if seenHash[hk] {
				return fmt.Errorf("settlement: settlements[%d]: duplicate confirmation_hash", i)
			}
			seenHash[hk] = true
		}
		if s.ProviderRef != "" {
			rk := s.ProviderId + "\x00" + s.ProviderRef
			if seenRef[rk] {
				return fmt.Errorf("settlement: settlements[%d]: duplicate provider_ref for provider", i)
			}
			seenRef[rk] = true
		}
	}
	return nil
}
