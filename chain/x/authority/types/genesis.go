package types

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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

// EquivocationEvidenceID derives the deterministic evidence id from the
// evidence fields. Genesis validation and the msg handler share it so a
// record cannot claim an id that does not match its contents.
func EquivocationEvidenceID(operatorID string, height, round int64, voteAHash, voteBHash []byte) string {
	h := sha256.New()
	h.Write([]byte("pokd/authority/equivocation/v1"))
	h.Write([]byte(operatorID))
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(height)) // #nosec G115 -- height validated positive by callers
	h.Write(b[:])
	binary.BigEndian.PutUint64(b[:], uint64(round)) // #nosec G115 -- round validated non-negative by callers
	h.Write(b[:])
	h.Write(voteAHash)
	h.Write(voteBHash)
	return fmt.Sprintf("%x", h.Sum(nil))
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

	seenEvidence := make(map[string]bool, len(gs.EquivocationEvidence))
	for i, ev := range gs.EquivocationEvidence {
		if err := ev.Validate(); err != nil {
			return fmt.Errorf("authority: equivocation_evidence[%d]: %w", i, err)
		}
		if seenEvidence[ev.EvidenceId] {
			return fmt.Errorf("authority: duplicate evidence_id %q", ev.EvidenceId)
		}
		seenEvidence[ev.EvidenceId] = true
	}
	return nil
}

// Validate checks one equivocation evidence record.
func (ev *EquivocationEvidenceRecord) Validate() error {
	if ev == nil {
		return fmt.Errorf("evidence is nil")
	}
	if ev.EvidenceId == "" {
		return fmt.Errorf("evidence_id is required")
	}
	if ev.OperatorId == "" {
		return fmt.Errorf("operator_id is required")
	}
	if ev.Height <= 0 {
		return fmt.Errorf("height must be positive")
	}
	if ev.Round < 0 {
		return fmt.Errorf("round must be non-negative")
	}
	if len(ev.VoteAHash) != 32 || len(ev.VoteBHash) != 32 {
		return fmt.Errorf("vote hashes must be 32 bytes")
	}
	if bytes.Equal(ev.VoteAHash, ev.VoteBHash) {
		return fmt.Errorf("vote hashes must differ (equivocation requires two conflicting votes)")
	}
	if ev.EvidenceId != EquivocationEvidenceID(ev.OperatorId, ev.Height, ev.Round, ev.VoteAHash, ev.VoteBHash) {
		return fmt.Errorf("evidence_id does not match deterministic derivation")
	}
	return nil
}
