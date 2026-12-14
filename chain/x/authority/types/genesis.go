package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	// DefaultMaxPowerBps caps a single operator at 30% of total power.
	DefaultMaxPowerBps uint32 = 3000
	// MaxAllowedPowerBps is the exclusive upper bound: a cap at or above one
	// third would let a single operator break liveness.
	MaxAllowedPowerBps uint32 = 3333
	// MaxValidatorPower bounds a single record's power to avoid overflow.
	MaxValidatorPower int64 = 1_000_000_000
)

// DefaultParams returns the default authority parameters. The authority
// address must be configured before the chain can start.
func DefaultParams() *Params {
	return &Params{MaxPowerBps: DefaultMaxPowerBps}
}

// DefaultGenesis returns an empty authority genesis. A chain cannot start from
// it: the localnet must populate the validator set and authority address.
func DefaultGenesis() *GenesisState {
	return &GenesisState{Validators: nil, Params: DefaultParams()}
}

// Validate checks authority params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("authority: params are required")
	}
	if p.MaxPowerBps == 0 || p.MaxPowerBps >= MaxAllowedPowerBps {
		return fmt.Errorf("authority: max_power_bps must be in (0, %d), got %d", MaxAllowedPowerBps, p.MaxPowerBps)
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("authority: invalid authority address: %w", err)
	}
	return nil
}

// Validate checks structural and power-cap invariants of the genesis state.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if len(gs.Validators) == 0 {
		return ErrValidatorSetEmpty
	}

	seenOperators := make(map[string]bool, len(gs.Validators))
	seenKeys := make(map[string]bool, len(gs.Validators))
	var total int64

	for i, v := range gs.Validators {
		if v == nil {
			return fmt.Errorf("authority: validators[%d] is nil", i)
		}
		if v.OperatorId == "" {
			return fmt.Errorf("authority: validators[%d]: operator_id is required", i)
		}
		if len(v.ConsensusPubkey) != 32 {
			return fmt.Errorf("authority: validators[%d]: consensus_pubkey must be 32 bytes, got %d", i, len(v.ConsensusPubkey))
		}
		if v.Power <= 0 || v.Power > MaxValidatorPower {
			return fmt.Errorf("authority: validators[%d]: power must be in [1, %d], got %d", i, MaxValidatorPower, v.Power)
		}
		if seenOperators[v.OperatorId] {
			return fmt.Errorf("authority: duplicate operator_id %q", v.OperatorId)
		}
		if seenKeys[string(v.ConsensusPubkey)] {
			return fmt.Errorf("authority: duplicate consensus_pubkey for operator %q", v.OperatorId)
		}
		seenOperators[v.OperatorId] = true
		seenKeys[string(v.ConsensusPubkey)] = true
		total += v.Power
	}

	for i, v := range gs.Validators {
		shareBps := v.Power * 10000 / total
		if shareBps > int64(gs.Params.MaxPowerBps) {
			return fmt.Errorf("authority: validators[%d] holds %d bps, above the %d bps cap", i, shareBps, gs.Params.MaxPowerBps)
		}
	}
	return nil
}
