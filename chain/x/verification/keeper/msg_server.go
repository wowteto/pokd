package keeper

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"sort"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/pokd/pokd/chain/x/verification/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the verification message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) RegisterVerifier(ctx context.Context, msg *types.MsgRegisterVerifier) (*types.MsgRegisterVerifierResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	// Audit F-15: apply the same DID format rule as genesis validation.
	if len(msg.Did) < 8 || len(msg.Did) > 128 || msg.Did[:4] != "did:" {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, "did must be a did:... identifier (8-128 chars)")
	}
	if len(msg.Ed25519Pubkey) != ed25519.PublicKeySize {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "pubkey must be 32 bytes")
	}
	if len(msg.PopSignature) != ed25519.SignatureSize {
		return nil, errorsmod.Wrap(types.ErrInvalidSignature, "signature must be 64 bytes")
	}
	if _, found, err := m.GetVerifier(ctxSDK, msg.Did); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "verifier did %s", msg.Did)
	}
	if _, found, err := m.GetVerifierByPubkey(ctxSDK, msg.Ed25519Pubkey); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "verifier key already registered")
	}
	pop := types.RegistrationBytes(msg.Did, msg.Ed25519Pubkey, msg.Signer)
	if !ed25519.Verify(msg.Ed25519Pubkey, pop, msg.PopSignature) {
		return nil, errorsmod.Wrap(types.ErrInvalidSignature, "proof of possession failed")
	}

	height := ctxSDK.BlockHeight()
	if height < 0 {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, "negative block height")
	}
	record := &types.VerifierRecord{
		Did:              msg.Did,
		Ed25519Pubkey:    msg.Ed25519Pubkey,
		OwnerAddress:     msg.Signer,
		Status:           types.StatusActive,
		RegisteredHeight: uint64(height), // #nosec G115 -- checked non-negative above
	}
	if err := m.setVerifier(ctxSDK, record); err != nil {
		return nil, err
	}
	if err := m.storeService.OpenKVStore(ctxSDK).Set(types.VerifierPubkeyKey(record.Ed25519Pubkey), []byte(record.Did)); err != nil {
		return nil, err
	}
	return &types.MsgRegisterVerifierResponse{}, nil
}

func (m msgServer) UpdateVerifierStatus(ctx context.Context, msg *types.MsgUpdateVerifierStatus) (*types.MsgUpdateVerifierStatusResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if msg.Status != types.StatusActive && msg.Status != types.StatusSuspended {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, "status must be active or suspended")
	}
	verifier, found, err := m.GetVerifier(ctxSDK, msg.Did)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "verifier %s", msg.Did)
	}
	verifier.Status = msg.Status
	if err := m.setVerifier(ctxSDK, verifier); err != nil {
		return nil, err
	}
	return &types.MsgUpdateVerifierStatusResponse{}, nil
}

func (m msgServer) CreateTask(ctx context.Context, msg *types.MsgCreateTask) (*types.MsgCreateTaskResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if msg.TaskType == "" || len(msg.InputHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "task_type and 32-byte input_hash required")
	}
	if msg.RequiredAttestations == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "required_attestations must be positive")
	}
	if msg.DeadlineHeight <= ctxSDK.BlockHeight() {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "deadline must be in the future")
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	createdInBlock, err := m.getBlockTaskCount(ctxSDK, ctxSDK.BlockHeight())
	if err != nil {
		return nil, err
	}
	if params.MaxTasksPerBlock > 0 && createdInBlock >= params.MaxTasksPerBlock {
		return nil, errorsmod.Wrapf(types.ErrInvalidTask, "max tasks per block (%d) reached", params.MaxTasksPerBlock)
	}

	taskID := types.TaskID(msg.TaskType, msg.InputHash, msg.Epoch, msg.DeadlineHeight)
	if _, found, err := m.GetTask(ctxSDK, taskID); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "task %s", taskID)
	}

	assigned := msg.AssignedVerifiers
	if len(assigned) == 0 {
		pool, err := m.GetActiveVerifiers(ctxSDK)
		if err != nil {
			return nil, err
		}
		if int64(len(pool)) < int64(params.MinVerifiers) {
			return nil, errorsmod.Wrapf(types.ErrInsufficientPool, "need %d, have %d", params.MinVerifiers, len(pool))
		}
		assigned = selectVerifiers(epochSeed(ctxSDK, msg.Epoch, taskID), pool, msg.RequiredAttestations)
	} else {
		if int64(len(assigned)) < int64(msg.RequiredAttestations) {
			return nil, errorsmod.Wrap(types.ErrInvalidTask, "assignments below quorum")
		}
		seen := map[string]bool{}
		for _, key := range assigned {
			if seen[string(key)] {
				return nil, errorsmod.Wrap(types.ErrDuplicate, "assigned verifier repeated")
			}
			seen[string(key)] = true
			v, found, err := m.GetVerifierByPubkey(ctxSDK, key)
			if err != nil {
				return nil, err
			}
			if !found || v.Status != types.StatusActive {
				return nil, errorsmod.Wrap(types.ErrUnauthorized, "assigned verifier is not active")
			}
		}
	}

	task := &types.TaskRecord{
		TaskId:               taskID,
		TaskType:             msg.TaskType,
		Epoch:                msg.Epoch,
		InputHash:            msg.InputHash,
		AssignedVerifiers:    assigned,
		RequiredAttestations: msg.RequiredAttestations,
		DeadlineHeight:       msg.DeadlineHeight,
		Status:               types.TaskOpen,
	}
	if err := m.setTask(ctxSDK, task); err != nil {
		return nil, err
	}
	if err := m.indexTaskDeadline(ctxSDK, task); err != nil {
		return nil, err
	}
	if err := m.setBlockTaskCount(ctxSDK, ctxSDK.BlockHeight(), createdInBlock+1); err != nil {
		return nil, err
	}
	// Emit the task id as an event attribute: relays (mobilegw) discover
	// created tasks from tx events; without this they cannot cache the task.
	ctxSDK.EventManager().EmitEvent(sdk.NewEvent("task_created",
		sdk.NewAttribute("task_id", taskID),
		sdk.NewAttribute("task_type", task.TaskType),
	))
	return &types.MsgCreateTaskResponse{TaskId: taskID, AssignedVerifiers: assigned}, nil
}

func (m msgServer) SubmitAttestation(ctx context.Context, msg *types.MsgSubmitAttestation) (*types.MsgSubmitAttestationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, found, err := m.GetTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "task %s", msg.TaskId)
	}
	if task.Status != types.TaskOpen {
		return nil, errorsmod.Wrapf(types.ErrTaskClosed, "task is %s", task.Status)
	}
	if ctxSDK.BlockHeight() > task.DeadlineHeight {
		task.Status = types.TaskExpired
		_ = m.setTask(ctxSDK, task)
		_ = m.unindexTaskDeadline(ctxSDK, task.DeadlineHeight, task.TaskId)
		return nil, errorsmod.Wrap(types.ErrDeadline, "task deadline passed")
	}
	if msg.Nonce == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "attestation nonce must be positive")
	}
	if msg.Height <= 0 || msg.Height > task.DeadlineHeight || msg.Height > ctxSDK.BlockHeight() {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "attestation height out of range")
	}
	if !types.ValidResult(msg.Result) || len(msg.ResultHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "invalid result or result hash")
	}
	verifier, found, err := m.GetVerifierByPubkey(ctxSDK, msg.VerifierPubkey)
	if err != nil {
		return nil, err
	}
	if !found || verifier.Status != types.StatusActive {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "unknown or inactive verifier")
	}
	assigned := false
	for _, key := range task.AssignedVerifiers {
		if bytes.Equal(key, msg.VerifierPubkey) {
			assigned = true
			break
		}
	}
	if !assigned {
		return nil, errorsmod.Wrap(types.ErrNotAssigned, "verifier is not assigned to this task")
	}
	if len(msg.Signature) != ed25519.SignatureSize {
		return nil, errorsmod.Wrap(types.ErrInvalidSignature, "signature must be 64 bytes")
	}
	signed := types.AttestationBytes(ctxSDK.ChainID(), task.TaskId, task.InputHash, msg.VerifierPubkey,
		msg.Result, msg.ResultHash, msg.Height, msg.Nonce)
	if !ed25519.Verify(msg.VerifierPubkey, signed, msg.Signature) {
		return nil, errorsmod.Wrap(types.ErrInvalidSignature, "attestation signature failed")
	}
	lastNonce, err := m.GetVerifierNonce(ctxSDK, msg.VerifierPubkey)
	if err != nil {
		return nil, err
	}
	if msg.Nonce <= lastNonce {
		return nil, errorsmod.Wrapf(types.ErrInvalidTask, "stale attestation nonce %d (last %d)", msg.Nonce, lastNonce)
	}
	if task.TaskType == "block_header" && msg.Result == types.ResultValid {
		if expectedHash, hashFound, err := m.GetBlockHash(ctxSDK, msg.Height); err != nil {
			return nil, err
		} else if hashFound && !bytes.Equal(msg.ResultHash, expectedHash) {
			return nil, errorsmod.Wrap(types.ErrInvalidTask, "block_header result_hash mismatches on-chain block hash")
		}
	}
	if _, found, err := m.GetAttestation(ctxSDK, task.TaskId, msg.VerifierPubkey); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "attestation already submitted")
	}
	if err := m.setVerifierNonce(ctxSDK, msg.VerifierPubkey, msg.Nonce); err != nil {
		return nil, err
	}

	attestation := &types.AttestationRecord{
		TaskId:         msg.TaskId,
		VerifierPubkey: msg.VerifierPubkey,
		Result:         msg.Result,
		ResultHash:     msg.ResultHash,
		Height:         msg.Height,
		Nonce:          msg.Nonce,
		Signature:      msg.Signature,
		SubmittedAt:    ctxSDK.BlockTime().Unix(),
	}
	if err := m.setAttestation(ctxSDK, attestation); err != nil {
		return nil, err
	}
	finalized, err := m.updateTally(ctxSDK, task)
	if err != nil {
		return nil, err
	}
	return &types.MsgSubmitAttestationResponse{TaskFinalized: finalized, TaskStatus: task.Status}, nil
}

func (m msgServer) OpenDispute(ctx context.Context, msg *types.MsgOpenDispute) (*types.MsgOpenDisputeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	task, found, err := m.GetTask(ctxSDK, msg.TaskId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "task %s", msg.TaskId)
	}
	// Audit F-04: only the authority or an assigned verifier's owner may open
	// a dispute, and only against an open task — previously anyone could
	// downgrade any task (including verified ones) to disputed for free.
	if task.Status != types.TaskOpen {
		return nil, errorsmod.Wrapf(types.ErrTaskClosed, "task is %s", task.Status)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != params.Authority {
		isAssignedOwner := false
		for _, key := range task.AssignedVerifiers {
			v, vFound, vErr := m.GetVerifierByPubkey(ctxSDK, key)
			if vErr != nil {
				return nil, vErr
			}
			if vFound && v.OwnerAddress == msg.Signer {
				isAssignedOwner = true
				break
			}
		}
		if !isAssignedOwner {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the authority or an assigned verifier owner may open a dispute")
		}
	}
	reason, err := hex.DecodeString(msg.ReasonHash)
	if err != nil || len(reason) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "reason_hash must be 32-byte hex")
	}
	if msg.EvidenceHash != nil && len(msg.EvidenceHash) != 32 {
		return nil, errorsmod.Wrap(types.ErrInvalidTask, "evidence_hash must be 32 bytes")
	}
	disputeID := types.DisputeID(msg.TaskId, msg.Signer, msg.ReasonHash)
	if _, found, err := m.GetDispute(ctxSDK, disputeID); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrap(types.ErrDuplicate, "dispute already open")
	}
	dispute := &types.DisputeRecord{
		DisputeId:    disputeID,
		TaskId:       msg.TaskId,
		OpenedBy:     msg.Signer,
		ReasonHash:   msg.ReasonHash,
		Status:       types.DisputeOpen,
		EvidenceHash: msg.EvidenceHash,
		OpenedAt:     ctxSDK.BlockTime().Unix(),
	}
	if err := m.setDispute(ctxSDK, dispute); err != nil {
		return nil, err
	}
	task.Status = types.TaskDisputed
	if err := m.setTask(ctxSDK, task); err != nil {
		return nil, err
	}
	if err := m.unindexTaskDeadline(ctxSDK, task.DeadlineHeight, task.TaskId); err != nil {
		return nil, err
	}
	return &types.MsgOpenDisputeResponse{DisputeId: disputeID}, nil
}

func (m msgServer) ResolveDispute(ctx context.Context, msg *types.MsgResolveDispute) (*types.MsgResolveDisputeResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	dispute, found, err := m.GetDispute(ctxSDK, msg.DisputeId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "dispute %s", msg.DisputeId)
	}
	if dispute.Status != types.DisputeOpen {
		return nil, errorsmod.Wrap(types.ErrTaskClosed, "dispute already resolved")
	}
	task, found, err := m.GetTask(ctxSDK, dispute.TaskId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "task %s", dispute.TaskId)
	}

	if msg.Valid {
		dispute.Status = types.DisputeResolvedValid
		atts, err := m.GetAttestations(ctxSDK, task.TaskId)
		if err != nil {
			return nil, err
		}
		counts := map[string]int{}
		for _, a := range atts {
			counts[types.ResultKey(a.Result, a.ResultHash)]++
		}
		leading := ""
		best := 0
		tied := false
		for key, count := range counts {
			if count > best {
				leading, best, tied = key, count, false
			} else if count == best && best > 0 && key != leading {
				tied = true
			}
		}
		if leading == "" || tied {
			return nil, errorsmod.Wrap(types.ErrInvalidTask, "cannot resolve valid without a unique majority attestation (resolve invalid instead)")
		}
		parts := strings.SplitN(leading, "|", 2)
		hashBytes, _ := hex.DecodeString(parts[1])
		task.AcceptedResult = parts[0]
		task.AcceptedResultHash = hashBytes
		for _, a := range atts {
			if types.ResultKey(a.Result, a.ResultHash) == leading {
				if err := m.setPomv(ctxSDK, &types.PomvRecord{TaskId: task.TaskId, VerifierPubkey: a.VerifierPubkey, Epoch: task.Epoch, AcceptedAt: ctxSDK.BlockTime().Unix()}); err != nil {
					return nil, err
				}
			}
		}
		task.Status = types.TaskVerified
	} else {
		dispute.Status = types.DisputeResolvedInvalid
		task.Status = types.TaskRejected
		// Withdraw PoMV records for rejected work.
		pomv, err := m.GetPomv(ctxSDK, task.TaskId)
		if err != nil {
			return nil, err
		}
		for _, p := range pomv {
			if err := m.storeService.OpenKVStore(ctxSDK).Delete(types.PomvKey(p.TaskId, p.VerifierPubkey)); err != nil {
				return nil, err
			}
		}
	}
	if err := m.setTask(ctxSDK, task); err != nil {
		return nil, err
	}
	if err := m.unindexTaskDeadline(ctxSDK, task.DeadlineHeight, task.TaskId); err != nil {
		return nil, err
	}
	if err := m.setDispute(ctxSDK, dispute); err != nil {
		return nil, err
	}
	return &types.MsgResolveDisputeResponse{}, nil
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if msg.Params == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, "params are required")
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Params.Authority != "" && msg.Params.Authority != params.Authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "authority must be changed via MsgRotateAuthority")
	}
	updated := *msg.Params
	updated.Authority = params.Authority
	if err := updated.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	if err := m.setParams(ctxSDK, &updated); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	if err := m.checkAuthority(ctxSDK, msg.Signer); err != nil {
		return nil, err
	}
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, "new_authority and confirm_new_authority must match")
	}
	if _, err := sdk.AccAddressFromBech32(msg.NewAuthority); err != nil {
		return nil, errorsmod.Wrapf(types.ErrInvalidParams, "invalid new_authority: %s", err)
	}
	params, err := m.GetParams(ctxSDK)
	if err != nil {
		return nil, err
	}
	params.Authority = msg.NewAuthority
	if err := params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidParams, err.Error())
	}
	if err := m.setParams(ctxSDK, params); err != nil {
		return nil, err
	}
	return &types.MsgRotateAuthorityResponse{}, nil
}

// --- helpers ---

func (m msgServer) checkAuthority(ctx sdk.Context, signer string) error {
	params, err := m.GetParams(ctx)
	if err != nil {
		return err
	}
	if signer != params.Authority {
		return errorsmod.Wrapf(types.ErrUnauthorized, "expected %s", params.Authority)
	}
	return nil
}

// updateTally recomputes quorum and returns true when the task is finalized.
func (m msgServer) updateTally(ctx sdk.Context, task *types.TaskRecord) (bool, error) {
	atts, err := m.GetAttestations(ctx, task.TaskId)
	if err != nil {
		return false, err
	}
	if len(atts) > math.MaxUint32 {
		return false, errorsmod.Wrap(types.ErrInvalidTask, "attestation count overflow")
	}
	counts := map[string]int{}
	for _, a := range atts {
		counts[types.ResultKey(a.Result, a.ResultHash)]++
	}
	task.AttestationCount = uint32(len(atts)) // #nosec G115 -- bounded by the MaxUint32 check above
	bestKey := ""
	best := 0
	for key, count := range counts {
		if count > best || (count == best && key < bestKey) {
			bestKey, best = key, count
		}
	}
	task.MatchingCount = uint32(best) // #nosec G115 -- best <= len(atts), bounded above

	if best >= int(task.RequiredAttestations) {
		task.Status = types.TaskVerified
		parts := strings.SplitN(bestKey, "|", 2)
		task.AcceptedResult = parts[0]
		hashBytes, err := hex.DecodeString(parts[1])
		if err != nil {
			return false, err
		}
		task.AcceptedResultHash = hashBytes
		for _, a := range atts {
			if types.ResultKey(a.Result, a.ResultHash) == bestKey {
				if err := m.setPomv(ctx, &types.PomvRecord{
					TaskId:         task.TaskId,
					VerifierPubkey: a.VerifierPubkey,
					Epoch:          task.Epoch,
					AcceptedAt:     ctx.BlockTime().Unix(),
				}); err != nil {
					return false, err
				}
			}
		}
		return true, m.unindexAndSetTask(ctx, task)
	}
	if len(atts) >= int(task.RequiredAttestations) {
		task.Status = types.TaskDisputed
		reason := hex.EncodeToString(types.AppendField(nil, []byte("conflicting-results")))
		dispute := &types.DisputeRecord{
			DisputeId:  types.DisputeID(task.TaskId, "protocol", reason),
			TaskId:     task.TaskId,
			OpenedBy:   "protocol",
			ReasonHash: reason,
			Status:     types.DisputeOpen,
			OpenedAt:   ctx.BlockTime().Unix(),
		}
		if _, found, err := m.GetDispute(ctx, dispute.DisputeId); err != nil {
			return false, err
		} else if !found {
			if err := m.setDispute(ctx, dispute); err != nil {
				return false, err
			}
		}
		return true, m.unindexAndSetTask(ctx, task)
	}
	return false, m.setTask(ctx, task)
}

func (m msgServer) unindexAndSetTask(ctx sdk.Context, task *types.TaskRecord) error {
	if err := m.setTask(ctx, task); err != nil {
		return err
	}
	return m.unindexTaskDeadline(ctx, task.DeadlineHeight, task.TaskId)
}

func epochSeed(ctx sdk.Context, epoch uint64, taskID string) []byte {
	h := sha256.New()
	h.Write(ctx.BlockHeader().LastBlockId.Hash)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], epoch)
	h.Write(b[:])
	h.Write([]byte(taskID))
	return h.Sum(nil)
}

// selectVerifiers deterministically ranks the pool by H(seed || pubkey) and
// takes count. The seed is influenceable by validators; this is documented and
// acceptable only because committees are advisory.
func selectVerifiers(seed []byte, pool []*types.VerifierRecord, count uint32) [][]byte {
	type scored struct {
		score []byte
		key   []byte
	}
	items := make([]scored, 0, len(pool))
	for _, v := range pool {
		h := sha256.New()
		h.Write(seed)
		h.Write(v.Ed25519Pubkey)
		items = append(items, scored{score: h.Sum(nil), key: v.Ed25519Pubkey})
	}
	sort.Slice(items, func(i, j int) bool {
		if c := bytes.Compare(items[i].score, items[j].score); c != 0 {
			return c < 0
		}
		return bytes.Compare(items[i].key, items[j].key) < 0
	})
	n := int64(count)
	if n > int64(len(items)) {
		n = int64(len(items))
	}
	count = uint32(n) // #nosec G115 -- n is clamped to len(items) above
	out := make([][]byte, 0, count)
	for _, item := range items[:count] {
		out = append(out, item.key)
	}
	return out
}
