package types

// ModuleName is the authority module name and store key.
const ModuleName = "authority"

// StoreKey is the module's KV store key.
const StoreKey = ModuleName

// Event attribute keys.
const (
	EventValidatorAdded   = "validator_added"
	EventValidatorRemoved = "validator_removed"
	EventPowerUpdated     = "validator_power_updated"
	EventKeyRotated       = "validator_key_rotated"
	EventEquivocation     = "equivocation_evidence_recorded"
	AttributeOperatorID   = "operator_id"
	AttributePubkey       = "consensus_pubkey"
	AttributePower        = "power"
	AttributeEvidenceID   = "evidence_id"
)

var (
	// ParamsKey stores the module parameters.
	ParamsKey = []byte{0x00}
	// ValidatorKeyPrefix stores validator records keyed by operator id.
	ValidatorKeyPrefix = []byte{0x01}
	// PubkeyIndexKeyPrefix indexes operator id by consensus pubkey.
	PubkeyIndexKeyPrefix = []byte{0x02}
	// AppliedPowerKeyPrefix stores the last validator powers sent to CometBFT.
	AppliedPowerKeyPrefix = []byte{0x03}
	// EquivocationKeyPrefix stores equivocation evidence records by evidence id.
	EquivocationKeyPrefix = []byte{0x04}
)

// ValidatorKey returns the store key for an operator's validator record.
func ValidatorKey(operatorID string) []byte {
	return append(append([]byte{}, ValidatorKeyPrefix...), []byte(operatorID)...)
}

// PubkeyIndexKey returns the store key for the consensus pubkey index.
func PubkeyIndexKey(pubkey []byte) []byte {
	return append(append([]byte{}, PubkeyIndexKeyPrefix...), pubkey...)
}

// AppliedPowerKey returns the store key for an applied consensus power.
func AppliedPowerKey(pubkey []byte) []byte {
	return append(append([]byte{}, AppliedPowerKeyPrefix...), pubkey...)
}

// EquivocationKey returns the store key for an evidence record.
func EquivocationKey(evidenceID string) []byte {
	return append(append([]byte{}, EquivocationKeyPrefix...), []byte(evidenceID)...)
}

// PrefixEndBytes returns the end key for iterating a prefix.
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
