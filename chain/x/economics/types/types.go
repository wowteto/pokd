package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the economics module name and store key.
const ModuleName = "economics"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Budget statuses.
const (
	BudgetActive  = "active"
	BudgetRevoked = "revoked"
)

// Service task states.
const (
	TaskDefined   = "defined"
	TaskAccepted  = "accepted"
	TaskCompleted = "completed"
	TaskApproved  = "approved"
	TaskRejected  = "rejected"
	TaskRewarded  = "reward_issued"
	TaskCancelled = "cancelled"
)

// Reward states.
const (
	RewardIssued  = "issued"
	RewardPending = "settlement_pending"
	RewardSettled = "settled"
	RewardFailed  = "failed"
)

// Funding sources (external money; the chain never custodies it).
var FundingSources = map[string]bool{
	"enterprise_subscription": true,
	"infrastructure_contract": true,
	"foundation_grant":        true,
	"research_grant":          true,
	"application_fee":         true,
	"sponsorship":             true,
}

// Module errors.
var (
	ErrUnauthorized = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound     = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate    = errorsmod.Register(ModuleName, 3, "duplicate record")
	ErrInvalid      = errorsmod.Register(ModuleName, 4, "invalid economics request")
	ErrBudget       = errorsmod.Register(ModuleName, 5, "insufficient budget")
	ErrState        = errorsmod.Register(ModuleName, 6, "invalid state")
	ErrUnsettled    = errorsmod.Register(ModuleName, 7, "settlement not confirmed")
)

var (
	ParamsKey          = []byte{0x00}
	BudgetKeyPref      = []byte{0x01}
	GoodnessKeyPref    = []byte{0x02}
	ProofKeyPref       = []byte{0x03}
	TaskKeyPref        = []byte{0x04}
	RewardKeyPref      = []byte{0x05}
	ProofByDidPref     = []byte{0x06}
	BadgeKeyPref       = []byte{0x07}
	BadgeByDidPref     = []byte{0x08}
	ReputationKeyPref  = []byte{0x09}
	EligibilityKeyPref = []byte{0x0A}
	// ConsumedProofKeyPref marks contribution proofs already spent completing
	// a service task (audit F-07: proofs are single-use).
	ConsumedProofKeyPref = []byte{0x0B}
	// ProofSourceKeyPref indexes PoMV-sourced proofs by their source
	// (did|task|verifier pubkey) so one PoMV attestation mints at most one
	// proof (audit R3-07).
	ProofSourceKeyPref = []byte{0x0C}
)

// BadgeTypes are the recognized non-financial badge types.
var BadgeTypes = map[string]bool{
	"genesis_pioneer":   true,
	"mobile_verifier":   true,
	"per_explorer":      true,
	"agent_operator":    true,
	"security_guardian": true,
	"network_builder":   true,
}

// Badge statuses.
const (
	BadgeActive  = "active"
	BadgeRevoked = "revoked"
)

// BadgeKey returns the store key for a badge.
func BadgeKey(id string) []byte { return keyWithField(BadgeKeyPref, id) }

// BadgeByDidKey returns the badge index key for a DID.
func BadgeByDidKey(did, badgeID string) []byte {
	return keyWithField(keyWithField(BadgeByDidPref, did), badgeID)
}

// BadgeByDidPrefix returns the badge index prefix for a DID.
func BadgeByDidPrefix(did string) []byte { return keyWithField(BadgeByDidPref, did) }

// ReputationKey returns the store key for a DID's reputation.
func ReputationKey(did string) []byte { return keyWithField(ReputationKeyPref, did) }

// EligibilityKey returns the store key for a DID+criteria evaluation.
func EligibilityKey(did string, criteriaHash []byte) []byte {
	key := keyWithField(EligibilityKeyPref, did)
	return append(key, criteriaHash...)
}

// BudgetKey returns the store key for a budget.
func BudgetKey(id string) []byte { return keyWithField(BudgetKeyPref, id) }

// GoodnessKey returns the store key for a DID's points.
func GoodnessKey(did string) []byte { return keyWithField(GoodnessKeyPref, did) }

// ProofKey returns the store key for a contribution proof.
func ProofKey(id string) []byte { return keyWithField(ProofKeyPref, id) }

// ConsumedProofKey returns the store key marking a spent proof.
func ConsumedProofKey(proofID string) []byte { return keyWithField(ConsumedProofKeyPref, proofID) }

// ProofSourceKey returns the store key for a proof's PoMV source identity
// (claimant DID, task id, verifier pubkey).
func ProofSourceKey(did, taskID string, verifierPubkey []byte) []byte {
	key := keyWithField(ProofSourceKeyPref, did)
	key = keyWithField(key, taskID)
	return append(key, verifierPubkey...)
}

// ProofByDidKey returns the store key for a did's proof index entry.
func ProofByDidKey(did, proofID string) []byte {
	key := keyWithField(ProofByDidPref, did)
	return keyWithField(key, proofID)
}

// ProofByDidPrefix returns the iterator prefix for a DID's proofs.
func ProofByDidPrefix(did string) []byte { return keyWithField(ProofByDidPref, did) }

// TaskKey returns the store key for a service task.
func TaskKey(id string) []byte { return keyWithField(TaskKeyPref, id) }

// RewardKey returns the store key for a reward.
func RewardKey(id string) []byte { return keyWithField(RewardKeyPref, id) }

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

// Validate checks economics params.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("economics: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("economics: invalid authority: %w", err)
	}
	return nil
}

// Validate checks a budget record.
func (b *BudgetRecord) Validate() error {
	if b == nil || b.BudgetId == "" || b.HolderDid == "" {
		return fmt.Errorf("economics: invalid budget")
	}
	if len(b.FundingEvidenceHash) != 32 {
		return fmt.Errorf("economics: funding evidence hash must be 32 bytes")
	}
	if !FundingSources[b.FundingSource] {
		return fmt.Errorf("economics: unknown funding source %q", b.FundingSource)
	}
	if b.TotalAmount <= 0 || b.SpentAmount < 0 || b.SpentAmount > b.TotalAmount {
		return fmt.Errorf("economics: invalid amounts")
	}
	if b.Currency == "" {
		return fmt.Errorf("economics: currency is required")
	}
	switch b.Status {
	case BudgetActive, BudgetRevoked:
	default:
		return fmt.Errorf("economics: invalid budget status %q", b.Status)
	}
	return nil
}

// Validate checks a service task record.
func (t *ServiceTaskRecord) Validate() error {
	if t == nil || t.TaskId == "" || t.BudgetId == "" {
		return fmt.Errorf("economics: invalid task")
	}
	if t.RewardAmount <= 0 {
		return fmt.Errorf("economics: reward amount must be positive")
	}
	switch t.State {
	case TaskDefined, TaskAccepted, TaskCompleted, TaskApproved, TaskRejected, TaskRewarded, TaskCancelled:
	default:
		return fmt.Errorf("economics: invalid task state %q", t.State)
	}
	return nil
}

// Validate checks a reward record.
func (r *RewardRecord) Validate() error {
	if r == nil || r.RewardId == "" || r.TaskId == "" || r.BudgetId == "" {
		return fmt.Errorf("economics: invalid reward")
	}
	if r.Amount <= 0 {
		return fmt.Errorf("economics: reward amount must be positive")
	}
	switch r.State {
	case RewardIssued, RewardPending, RewardSettled, RewardFailed:
	default:
		return fmt.Errorf("economics: invalid reward state %q", r.State)
	}
	if r.State == RewardSettled && r.SettlementId == "" {
		return fmt.Errorf("economics: settled reward requires a settlement id")
	}
	return nil
}

// Validate checks economics genesis.
func (gs *GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, b := range gs.Budgets {
		if err := b.Validate(); err != nil {
			return fmt.Errorf("economics: budgets[%d]: %w", i, err)
		}
		if seen[b.BudgetId] {
			return fmt.Errorf("economics: duplicate budget %q", b.BudgetId)
		}
		seen[b.BudgetId] = true
	}
	seenTask := map[string]bool{}
	taskBudget := map[string]string{}
	for i, t := range gs.Tasks {
		if err := t.Validate(); err != nil {
			return fmt.Errorf("economics: tasks[%d]: %w", i, err)
		}
		if seenTask[t.TaskId] {
			return fmt.Errorf("economics: duplicate task %q", t.TaskId)
		}
		seenTask[t.TaskId] = true
		taskBudget[t.TaskId] = t.BudgetId
	}
	for i, r := range gs.Rewards {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("economics: rewards[%d]: %w", i, err)
		}
		if taskBudget[r.TaskId] != r.BudgetId {
			return fmt.Errorf("economics: rewards[%d]: task/budget mismatch", i)
		}
	}
	return nil
}
