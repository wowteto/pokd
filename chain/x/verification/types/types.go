package types

import (
	"encoding/binary"
	"fmt"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the verification module name and store key.
const ModuleName = "verification"

// StoreKey is the module KV store key.
const StoreKey = ModuleName

// Attestation and task domain tags (shared with mobile implementations).
const (
	DomainAttestation  = "pokd/mov/attestation/v1"
	DomainRegistration = "pokd/mov/register/v1"
	DomainTask         = "pokd/mov/task/v1"
	DomainDispute      = "pokd/mov/dispute/v1"
)

// Statuses and results.
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"

	TaskOpen     = "open"
	TaskVerified = "verified"
	TaskDisputed = "disputed"
	TaskExpired  = "expired"
	TaskRejected = "rejected"

	ResultValid       = "valid"
	ResultInvalid     = "invalid"
	ResultMalformed   = "malformed"
	ResultUnavailable = "unavailable"

	DisputeOpen            = "open"
	DisputeResolvedValid   = "resolved_valid"
	DisputeResolvedInvalid = "resolved_invalid"
)

var (
	ParamsKey               = []byte{0x00}
	VerifierKeyPrefix       = []byte{0x01}
	VerifierPubkeyKeyPrefix = []byte{0x02}
	TaskKeyPrefix           = []byte{0x03}
	AttestationKeyPrefix    = []byte{0x04}
	PomvKeyPrefix           = []byte{0x05}
	DisputeKeyPrefix        = []byte{0x06}
	VerifierNonceKeyPrefix  = []byte{0x07}
	BlockHashKeyPrefix      = []byte{0x08}
	DeadlineTaskKeyPrefix   = []byte{0x09}
	BlockTaskCountKeyPrefix = []byte{0x0A}
)

// RollingBlockHashWindow bounds the on-chain block header hash ring buffer.
const RollingBlockHashWindow int64 = 256

// VerifierNonceKey returns the monotonic nonce store key for a verifier pubkey.
func VerifierNonceKey(pubkey []byte) []byte {
	return appendFieldKey(VerifierNonceKeyPrefix, pubkey)
}

// BlockHashKey returns the store key for a recent committed block hash at height.
func BlockHashKey(height int64) []byte {
	var b [8]byte
	if height >= 0 {
		binary.BigEndian.PutUint64(b[:], uint64(height)) // #nosec G115 -- guarded non-negative
	}
	return append(append([]byte{}, BlockHashKeyPrefix...), b[:]...)
}

// DeadlineTaskKey indexes open tasks by (deadline_height, task_id) for O(expired) EndBlock cleanup.
func DeadlineTaskKey(deadline int64, taskID string) []byte {
	var b [8]byte
	if deadline >= 0 {
		binary.BigEndian.PutUint64(b[:], uint64(deadline)) // #nosec G115 -- guarded non-negative
	}
	key := append(append([]byte{}, DeadlineTaskKeyPrefix...), b[:]...)
	return append(key, []byte(taskID)...)
}

// DeadlineTaskEndBefore returns the exclusive upper bound for deadlines strictly less than height.
func DeadlineTaskEndBefore(height int64) []byte {
	if height <= 0 {
		return append([]byte{}, DeadlineTaskKeyPrefix...)
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(height)) // #nosec G115 -- guarded positive
	return append(append([]byte{}, DeadlineTaskKeyPrefix...), b[:]...)
}

// BlockTaskCountKey returns the store key tracking tasks created at height.
func BlockTaskCountKey(height int64) []byte {
	return append(append([]byte{}, BlockTaskCountKeyPrefix...), BlockHashKey(height)[1:]...)
}

// VerifierKey returns the store key for a verifier DID.
func VerifierKey(did string) []byte {
	return appendFieldKey(VerifierKeyPrefix, []byte(did))
}

// VerifierPubkeyKey returns the store key for the ed25519 key index.
func VerifierPubkeyKey(pubkey []byte) []byte {
	return appendFieldKey(VerifierPubkeyKeyPrefix, pubkey)
}

// TaskKey returns the store key for a task.
func TaskKey(taskID string) []byte {
	return appendFieldKey(TaskKeyPrefix, []byte(taskID))
}

// AttestationKey returns the store key for a task attestation by verifier.
func AttestationKey(taskID string, pubkey []byte) []byte {
	key := appendFieldKey(AttestationKeyPrefix, []byte(taskID))
	return appendFieldKey(key, pubkey)
}

// AttestationPrefix returns the iterator prefix for all attestations of a task.
func AttestationPrefix(taskID string) []byte {
	return appendFieldKey(AttestationKeyPrefix, []byte(taskID))
}

// PomvKey returns the store key for a PoMV record.
func PomvKey(taskID string, pubkey []byte) []byte {
	key := appendFieldKey(PomvKeyPrefix, []byte(taskID))
	return appendFieldKey(key, pubkey)
}

// PomvPrefix returns the iterator prefix for PoMV records of a task.
func PomvPrefix(taskID string) []byte {
	return appendFieldKey(PomvKeyPrefix, []byte(taskID))
}

// DisputeKey returns the store key for a dispute.
func DisputeKey(disputeID string) []byte {
	return appendFieldKey(DisputeKeyPrefix, []byte(disputeID))
}

func appendFieldKey(prefix, field []byte) []byte {
	key := append(append([]byte{}, prefix...), field...)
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

// AppendField appends a length-prefixed field (uint32 big endian length).
// It panics if the field cannot be length-prefixed: callers pass bounded
// protocol fields (ids, hashes, pubkeys), and silently truncating a signed
// payload would be worse than failing closed.
func AppendField(dst, field []byte) []byte {
	if len(field) > math.MaxUint32 {
		panic("verification: field too large to length-prefix")
	}
	var l [4]byte
	binary.BigEndian.PutUint32(l[:], uint32(len(field))) // #nosec G115 -- guarded by the MaxUint32 check above
	dst = append(dst, l[:]...)
	return append(dst, field...)
}

// AppendUint64 appends an 8-byte big-endian integer.
func AppendUint64(dst []byte, v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return append(dst, b[:]...)
}

// RegistrationBytes is the exact message signed to prove ed25519 key possession.
func RegistrationBytes(did string, pubkey []byte, owner string) []byte {
	msg := []byte(DomainRegistration)
	msg = AppendField(msg, []byte(did))
	msg = AppendField(msg, pubkey)
	msg = AppendField(msg, []byte(owner))
	return msg
}

// AttestationBytes is the exact message signed by a mobile verifier. It must be
// reproduced byte-for-byte by every client (see mobile/protocol test vectors).
func AttestationBytes(chainID, taskID string, inputHash, verifierPubkey []byte, result string, resultHash []byte, height int64, nonce uint64) []byte {
	msg := []byte(DomainAttestation)
	msg = AppendField(msg, []byte(chainID))
	msg = AppendField(msg, []byte(taskID))
	msg = AppendField(msg, inputHash)
	msg = AppendField(msg, verifierPubkey)
	msg = AppendField(msg, []byte(result))
	msg = AppendField(msg, resultHash)
	// Precondition enforced by callers: height > 0 (msg_server rejects
	// non-positive heights before verifying any signature). The conversion
	// is the protocol's fixed big-endian signed-height encoding shared with
	// mobile clients.
	msg = AppendUint64(msg, uint64(height)) // #nosec G115 -- callers validate height > 0 before signing
	msg = AppendUint64(msg, nonce)
	return msg
}

// TaskID computes the deterministic id of a task creation.
func TaskID(taskType string, inputHash []byte, epoch uint64, deadline int64) string {
	msg := []byte(DomainTask)
	msg = AppendField(msg, []byte(taskType))
	msg = AppendField(msg, inputHash)
	msg = AppendUint64(msg, epoch)
	// Precondition enforced by callers: deadline is in the future relative
	// to the current block height, hence positive (see CreateTask).
	msg = AppendUint64(msg, uint64(deadline)) // #nosec G115 -- callers validate deadline > current height >= 0
	return fmt.Sprintf("%x", sum256(msg))
}

// DisputeID computes the deterministic id of a dispute.
func DisputeID(taskID, opener, reasonHash string) string {
	msg := []byte(DomainDispute)
	msg = AppendField(msg, []byte(taskID))
	msg = AppendField(msg, []byte(opener))
	msg = AppendField(msg, []byte(reasonHash))
	return fmt.Sprintf("%x", sum256(msg))
}

// Params.Validate checks verification parameters.
func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("verification: params are required")
	}
	if _, err := sdk.AccAddressFromBech32(p.Authority); err != nil {
		return fmt.Errorf("verification: invalid authority address: %w", err)
	}
	if p.EpochLength <= 0 {
		return fmt.Errorf("verification: epoch_length must be positive")
	}
	if p.MinVerifiers == 0 {
		return fmt.Errorf("verification: min_verifiers must be positive")
	}
	if p.MaxTasksPerBlock == 0 {
		return fmt.Errorf("verification: max_tasks_per_block must be positive")
	}
	return nil
}

// ValidResult reports whether r is a known attestation result.
func ValidResult(r string) bool {
	switch r {
	case ResultValid, ResultInvalid, ResultMalformed, ResultUnavailable:
		return true
	}
	return false
}

// ResultKey groups attestations by result and result hash.
func ResultKey(result string, resultHash []byte) string {
	return fmt.Sprintf("%s|%x", result, resultHash)
}
