package keeper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	percanonical "github.com/pokd/pokd/per/canonical"
	percomposition "github.com/pokd/pokd/per/composition"
	perhash "github.com/pokd/pokd/per/hash"
	perlifecycle "github.com/pokd/pokd/per/lifecycle"
	pertypes "github.com/pokd/pokd/per/types"

	"github.com/pokd/pokd/chain/x/rights/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the rights message server.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (m msgServer) IssueRight(ctx context.Context, msg *types.MsgIssueRight) (*types.MsgIssueRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)

	def := &pertypes.RightsDefinition{}
	if err := percanonical.Decode(msg.Definition, def); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := def.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	_, rightsID, err := perhash.RightsID(def)
	if err != nil {
		return nil, err
	}

	ok, err := m.identity.IsController(ctxSDK, def.Issuer, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "%s does not control issuer %s", msg.Signer, def.Issuer)
	}
	ok, err = m.identity.IsActiveIssuer(ctxSDK, def.Issuer, string(def.Profile))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "issuer %s is not active for profile %s", def.Issuer, def.Profile)
	}

	if _, found, err := m.GetRight(ctxSDK, rightsID); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", rightsID)
	}

	now := ctxSDK.BlockTime().Unix()
	record := &types.RightsRecord{
		RightsId:            rightsID,
		Issuer:              def.Issuer,
		HolderKind:          string(def.Holder.Kind),
		HolderRef:           def.Holder.Value,
		Category:            string(def.Category),
		Profile:             string(def.Profile),
		JurisdictionCountry: def.Jurisdiction.Country,
		State:               string(perlifecycle.Issued),
		ActionSeq:           0,
		Version:             1,
		IssuedAt:            now,
		UpdatedAt:           now,
		EffectiveFrom:       def.EffectiveFrom,
		ExpiresAt:           0,
		EvidenceHashes:      evidenceHashes(def),
	}
	if def.ExpiresAt != nil {
		record.ExpiresAt = *def.ExpiresAt
	}
	if err := m.setRight(ctxSDK, record); err != nil {
		return nil, err
	}

	emit(ctxSDK, "right_issued",
		sdk.NewAttribute("rights_id", rightsID),
		sdk.NewAttribute("issuer", def.Issuer),
		sdk.NewAttribute("category", string(def.Category)),
		sdk.NewAttribute("profile", string(def.Profile)),
	)
	return &types.MsgIssueRightResponse{RightsId: rightsID}, nil
}

func (m msgServer) ActivateRight(ctx context.Context, msg *types.MsgActivateRight) (*types.MsgActivateRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	// Audit F-08: activation requires the holder's or issuer's controller —
	// previously any signer could force-activate and consume the sequence.
	isHolder, err := m.identity.IsController(ctxSDK, record.HolderRef, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !isHolder {
		isIssuer, err := m.identity.IsController(ctxSDK, def.Issuer, msg.Signer)
		if err != nil {
			return nil, err
		}
		if !isIssuer {
			return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the holder or issuer controller may activate")
		}
	}
	if perlifecycle.State(record.State) != perlifecycle.Issued {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "activate from %s", record.State)
	}
	if ctxSDK.BlockTime().Unix() < record.EffectiveFrom {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "not effective before %d", record.EffectiveFrom)
	}
	next, err := perlifecycle.Transition(perlifecycle.Issued, perlifecycle.ActionActivate, "")
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
	}
	if err := m.applyState(ctxSDK, record, next); err != nil {
		return nil, err
	}
	return &types.MsgActivateRightResponse{}, nil
}

func (m msgServer) ExerciseRight(ctx context.Context, msg *types.MsgExerciseRight) (*types.MsgExerciseRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	if perlifecycle.State(record.State) != perlifecycle.Active {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "exercise from %s", record.State)
	}
	if !hasPermission(def.Permissions, pertypes.PermissionExercise) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "definition does not grant exercise")
	}
	if record.HolderKind != string(pertypes.HolderDID) {
		return nil, errorsmod.Wrap(types.ErrUnsupported, "exercise by commitment holders requires a presentation scheme (later milestone)")
	}
	// The current holder (which may differ from the origin definition holder
	// after a transfer) or an active delegate may exercise.
	ok, err := m.identity.IsController(ctxSDK, record.HolderRef, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		delegations, err := m.GetDelegationsForRight(ctxSDK, record.RightsId)
		if err != nil {
			return nil, err
		}
		for _, d := range delegations {
			// Audit R3-11: a delegation only authorizes exercise while its
			// grantor is still the current holder.
			if d.HolderDid != record.HolderRef {
				continue
			}
			if d.Status != types.DelegationActive || ctxSDK.BlockHeight() >= d.ExpiresAtHeight {
				continue
			}
			if controlled, err := m.identity.IsController(ctxSDK, d.DelegateDid, msg.Signer); err == nil && controlled {
				ok = true
				break
			}
		}
	}
	if !ok {
		return nil, errorsmod.Wrapf(types.ErrUnauthorized, "%s does not control holder %s or an active delegate", msg.Signer, record.HolderRef)
	}

	next, err := perlifecycle.Transition(perlifecycle.Active, perlifecycle.ActionExercise, "")
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
	}
	exerciseID := record.RightsId + ":" + strconv.FormatUint(record.ActionSeq+1, 10)
	record.ExerciseId = exerciseID

	// Without approval rules, exercise is the final substantive step.
	if len(def.Approvals) == 0 {
		next, err = perlifecycle.Transition(next, perlifecycle.ActionApprove, "")
		if err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
		}
	}
	if err := m.applyState(ctxSDK, record, next); err != nil {
		return nil, err
	}
	return &types.MsgExerciseRightResponse{}, nil
}

func (m msgServer) ApproveRight(ctx context.Context, msg *types.MsgApproveRight) (*types.MsgApproveRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	if perlifecycle.State(record.State) != perlifecycle.Exercised {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "approve from %s", record.State)
	}
	if len(def.Approvals) == 0 {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "no approval rules")
	}

	matched := false
	// Audit F-17i: one controller address must not count as multiple
	// approvers. Record at most one approval per signer per rule, and skip
	// if this signer already approved via another DID in the same rule.
	recordedRules := map[uint32]bool{}
	for ruleIndex, rule := range def.Approvals {
		for _, approver := range rule.Approvers {
			ok, err := m.identity.IsController(ctxSDK, approver, msg.Signer)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			matched = true
			ri := uint32(ruleIndex)
			if recordedRules[ri] {
				continue
			}
			alreadyCounted := false
			for _, other := range rule.Approvers {
				if other == approver {
					continue
				}
				otherOK, err := m.identity.IsController(ctxSDK, other, msg.Signer)
				if err != nil {
					return nil, err
				}
				if !otherOK {
					continue
				}
				has, err := m.hasApproval(ctxSDK, record.RightsId, ri, other)
				if err != nil {
					return nil, err
				}
				if has {
					alreadyCounted = true
					break
				}
			}
			if alreadyCounted {
				continue
			}
			if err := m.recordApproval(ctxSDK, record.RightsId, ri, approver); err != nil {
				return nil, err
			}
			recordedRules[ri] = true
		}
	}
	if !matched {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer is not an approver")
	}

	satisfied, err := m.approvalsSatisfied(ctxSDK, record.RightsId, def.Approvals)
	if err != nil {
		return nil, err
	}
	if satisfied {
		next, err := perlifecycle.Transition(perlifecycle.Exercised, perlifecycle.ActionApprove, "")
		if err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
		}
		if err := m.applyState(ctxSDK, record, next); err != nil {
			return nil, err
		}
	} else {
		if err := m.touch(ctxSDK, record); err != nil {
			return nil, err
		}
	}
	return &types.MsgApproveRightResponse{}, nil
}

func (m msgServer) RevokeRight(ctx context.Context, msg *types.MsgRevokeRight) (*types.MsgRevokeRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	if perlifecycle.State(record.State).Terminal() {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "already terminal")
	}
	if msg.ReasonHash != "" {
		bz, err := hex.DecodeString(msg.ReasonHash)
		if err != nil || len(bz) != 32 {
			return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "reason_hash must be 32-byte hex")
		}
	}

	authorized := false
	for _, revoker := range def.Revocation.Revokers {
		switch revoker {
		case "issuer":
			if ok, err := m.identity.IsController(ctxSDK, def.Issuer, msg.Signer); err != nil {
				return nil, err
			} else if ok {
				authorized = true
			}
		case "holder":
			if record.HolderKind == string(pertypes.HolderDID) {
				if ok, err := m.identity.IsController(ctxSDK, record.HolderRef, msg.Signer); err != nil {
					return nil, err
				} else if ok {
					authorized = true
				}
			}
		case "governance":
			authority, err := m.GetAuthority(ctxSDK)
			if err != nil {
				return nil, err
			}
			if msg.Signer == authority {
				authorized = true
			}
		case "court":
			authority, err := m.GetAuthority(ctxSDK)
			if err != nil {
				return nil, err
			}
			if msg.Signer == authority {
				authorized = true
			}
		}
	}
	if !authorized {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer is not an authorized revoker")
	}

	if err := m.applyState(ctxSDK, record, perlifecycle.Revoked); err != nil {
		return nil, err
	}
	return &types.MsgRevokeRightResponse{}, nil
}

func (m msgServer) ComposeRights(ctx context.Context, msg *types.MsgComposeRights) (*types.MsgComposeRightsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)

	comp := &percomposition.Composition{}
	authorized := false
	for _, c := range msg.Components {
		def := &pertypes.RightsDefinition{}
		if err := percanonical.Decode(c.Definition, def); err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
		}
		if err := def.Validate(); err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
		}
		_, derivedID, err := perhash.RightsID(def)
		if err != nil {
			return nil, err
		}
		if derivedID != c.RightsId {
			return nil, errorsmod.Wrapf(types.ErrInvalidDefinition, "definition does not match rights_id %s", c.RightsId)
		}
		right, found, err := m.GetRight(ctxSDK, c.RightsId)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", c.RightsId)
		}
		// Audit F-09a: EVERY component must be authorized — the signer must
		// control that component's issuer or its current holder. Controlling
		// one component's issuer no longer legitimizes bundling others.
		// Audit R3-13: components must be live (Issued/Active, unexpired) and
		// the composer must control each component's CURRENT holder. Issuer
		// control alone is not enough to bundle other holders' rights.
		compState := perlifecycle.State(right.State)
		if compState != perlifecycle.Issued && compState != perlifecycle.Active {
			return nil, errorsmod.Wrapf(types.ErrInvalidState, "component %s is %s, not composable", c.RightsId, right.State)
		}
		if right.ExpiresAt != 0 && ctxSDK.BlockTime().Unix() > right.ExpiresAt {
			return nil, errorsmod.Wrapf(types.ErrInvalidState, "component %s is expired", c.RightsId)
		}
		isHolder, err := m.identity.IsController(ctxSDK, right.HolderRef, msg.Signer)
		if err != nil {
			return nil, err
		}
		if !isHolder {
			return nil, errorsmod.Wrapf(types.ErrUnauthorized, "signer does not control current holder of component %s", c.RightsId)
		}
		authorized = true
		comp.Components = append(comp.Components, percomposition.Component{
			RightsID:       c.RightsId,
			Profile:        def.Profile,
			Permissions:    def.Permissions,
			ObligationHash: c.ObligationHash,
			SettlementRef:  c.SettlementRef,
		})
	}
	if !authorized {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer does not control any component holder")
	}
	for _, e := range msg.Edges {
		comp.Edges = append(comp.Edges, percomposition.Edge{From: e.From, To: e.To, Kind: percomposition.EdgeKind(e.Kind)})
	}
	comp.Rules = msg.Rules

	if err := percomposition.Validate(comp); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidComposition, err.Error())
	}
	aggregateID, err := percomposition.AggregateID(comp)
	if err != nil {
		return nil, err
	}
	if _, found, err := m.GetComposition(ctxSDK, aggregateID); err != nil {
		return nil, err
	} else if found {
		return nil, errorsmod.Wrapf(types.ErrDuplicate, "%s", aggregateID)
	}

	effective := percomposition.EffectivePermissions(comp)
	permissions := make([]string, 0, len(effective))
	for _, p := range effective {
		permissions = append(permissions, string(p))
	}
	componentIDs := make([]string, 0, len(comp.Components))
	for _, c := range comp.Components {
		componentIDs = append(componentIDs, c.RightsID)
	}
	record := &types.CompositionRecord{
		AggregateId:  aggregateID,
		Profile:      string(percomposition.AggregateProfile(comp)),
		Permissions:  permissions,
		ComponentIds: componentIDs,
		CreatedBy:    msg.Signer,
		CreatedAt:    ctxSDK.BlockTime().Unix(),
	}
	if err := m.setComposition(ctxSDK, record); err != nil {
		return nil, err
	}
	emit(ctxSDK, "rights_composed",
		sdk.NewAttribute("aggregate_id", aggregateID),
		sdk.NewAttribute("profile", record.Profile),
	)
	return &types.MsgComposeRightsResponse{AggregateId: aggregateID}, nil
}

func (m msgServer) TransferRight(ctx context.Context, msg *types.MsgTransferRight) (*types.MsgTransferRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	state := perlifecycle.State(record.State)
	if state != perlifecycle.Issued && state != perlifecycle.Active {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "transfer from %s", record.State)
	}
	if def.Transferability == pertypes.NonTransferable {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "right is non-transferable")
	}
	// Audit F-09b: the permissions list must also grant transfer (definition
	// validation enforces consistency; re-checked here defense-in-depth).
	if !hasPermission(def.Permissions, pertypes.PermissionTransfer) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "definition does not grant transfer")
	}
	ok, err := m.identity.IsController(ctxSDK, record.HolderRef, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer does not control current holder")
	}
	if def.Transferability == pertypes.IssuerApproved {
		issuerOK, err := m.identity.IsController(ctxSDK, def.Issuer, msg.Signer)
		if err != nil {
			return nil, err
		}
		if !issuerOK {
			if record.PendingTransferTo != "" {
				return nil, errorsmod.Wrap(types.ErrInvalidState, "transfer approval already pending")
			}
			exists, err := m.identity.HasDid(ctxSDK, msg.NewHolderDid)
			if err != nil {
				return nil, err
			}
			if !exists {
				return nil, errorsmod.Wrapf(types.ErrNotFound, "new holder %s is not registered", msg.NewHolderDid)
			}
			record.PendingTransferTo = msg.NewHolderDid
			record.PendingTransferMode = string(pertypes.IssuerApproved)
			if err := m.touch(ctxSDK, record); err != nil {
				return nil, err
			}
			emit(ctxSDK, "right_transfer_requested",
				sdk.NewAttribute("rights_id", record.RightsId),
				sdk.NewAttribute("new_holder", msg.NewHolderDid),
			)
			return &types.MsgTransferRightResponse{}, nil
		}
	}
	exists, err := m.identity.HasDid(ctxSDK, msg.NewHolderDid)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "new holder %s is not registered", msg.NewHolderDid)
	}
	record.PendingTransferTo = ""
	record.PendingTransferMode = ""
	record.HolderKind = string(pertypes.HolderDID)
	record.HolderRef = msg.NewHolderDid
	// Audit R3-11: transfer revokes all outstanding delegations — the former
	// holder's delegates must not retain exercise rights over the sold right.
	delegations, err := m.GetDelegationsForRight(ctxSDK, record.RightsId)
	if err != nil {
		return nil, err
	}
	for _, d := range delegations {
		if d.Status == types.DelegationActive {
			d.Status = types.DelegationRevoked
			if err := m.setDelegation(ctxSDK, d); err != nil {
				return nil, err
			}
		}
	}
	if err := m.applyState(ctxSDK, record, state); err != nil {
		return nil, err
	}
	emit(ctxSDK, "right_transferred",
		sdk.NewAttribute("rights_id", record.RightsId),
		sdk.NewAttribute("new_holder", msg.NewHolderDid),
	)
	return &types.MsgTransferRightResponse{}, nil
}

func (m msgServer) ApproveTransfer(ctx context.Context, msg *types.MsgApproveTransfer) (*types.MsgApproveTransferResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, found, err := m.GetRight(ctxSDK, msg.RightsId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.RightsId)
	}
	if perlifecycle.State(record.State).Terminal() {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "right is in terminal state")
	}
	if record.PendingTransferTo == "" {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "no pending transfer")
	}
	ok, err := m.identity.IsController(ctxSDK, record.Issuer, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer does not control right issuer")
	}
	if !msg.Approve {
		record.PendingTransferTo = ""
		record.PendingTransferMode = ""
		if err := m.touch(ctxSDK, record); err != nil {
			return nil, err
		}
		emit(ctxSDK, "right_transfer_rejected", sdk.NewAttribute("rights_id", record.RightsId))
		return &types.MsgApproveTransferResponse{}, nil
	}
	newHolder := record.PendingTransferTo
	exists, err := m.identity.HasDid(ctxSDK, newHolder)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "new holder %s is not registered", newHolder)
	}
	delegations, err := m.GetDelegationsForRight(ctxSDK, record.RightsId)
	if err != nil {
		return nil, err
	}
	for _, d := range delegations {
		if d.Status == types.DelegationActive {
			d.Status = types.DelegationRevoked
			if err := m.setDelegation(ctxSDK, d); err != nil {
				return nil, err
			}
		}
	}
	record.PendingTransferTo = ""
	record.PendingTransferMode = ""
	record.HolderKind = string(pertypes.HolderDID)
	record.HolderRef = newHolder
	if err := m.applyState(ctxSDK, record, perlifecycle.State(record.State)); err != nil {
		return nil, err
	}
	emit(ctxSDK, "right_transferred",
		sdk.NewAttribute("rights_id", record.RightsId),
		sdk.NewAttribute("new_holder", newHolder),
	)
	return &types.MsgApproveTransferResponse{}, nil
}

func (m msgServer) DelegateRight(ctx context.Context, msg *types.MsgDelegateRight) (*types.MsgDelegateRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	state := perlifecycle.State(record.State)
	if state != perlifecycle.Issued && state != perlifecycle.Active {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "delegate from %s", record.State)
	}
	if def.Delegation == pertypes.DelegationNone {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "right does not allow delegation")
	}
	// Audit F-09b: delegation also requires the delegate permission.
	if !hasPermission(def.Permissions, pertypes.PermissionDelegate) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "definition does not grant delegation")
	}
	ok, err := m.identity.IsController(ctxSDK, record.HolderRef, msg.Signer)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer does not control current holder")
	}
	exists, err := m.identity.HasDid(ctxSDK, msg.DelegateDid)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "delegate %s is not registered", msg.DelegateDid)
	}
	if msg.ExpiresAtHeight <= ctxSDK.BlockHeight() {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "delegation expiry must be in the future")
	}
	delegationID := fmt.Sprintf("%x", sha256.Sum256([]byte(record.RightsId+"|"+msg.DelegateDid+"|"+strconv.FormatInt(msg.ExpiresAtHeight, 10)+"|"+strconv.FormatUint(msg.ActionSeq, 10))))
	delegation := &types.DelegationRecord{
		DelegationId:    delegationID,
		RightsId:        record.RightsId,
		HolderDid:       record.HolderRef,
		DelegateDid:     msg.DelegateDid,
		ExpiresAtHeight: msg.ExpiresAtHeight,
		Status:          types.DelegationActive,
		CreatedHeight:   ctxSDK.BlockHeight(),
	}
	if err := m.setDelegation(ctxSDK, delegation); err != nil {
		return nil, err
	}
	if err := m.applyState(ctxSDK, record, state); err != nil {
		return nil, err
	}
	return &types.MsgDelegateRightResponse{DelegationId: delegationID}, nil
}

func (m msgServer) RevokeDelegation(ctx context.Context, msg *types.MsgRevokeDelegation) (*types.MsgRevokeDelegationResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	delegation, found, err := m.GetDelegation(ctxSDK, msg.DelegationId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "%s", msg.DelegationId)
	}
	record, found, err := m.GetRight(ctxSDK, delegation.RightsId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrap(types.ErrNotFound, "right not found")
	}
	authority, err := m.GetAuthority(ctxSDK)
	if err != nil {
		return nil, err
	}
	authorized := msg.Signer == authority
	if !authorized {
		if ok, err := m.identity.IsController(ctxSDK, delegation.HolderDid, msg.Signer); err != nil {
			return nil, err
		} else if ok {
			authorized = true
		}
	}
	if !authorized {
		if ok, err := m.identity.IsController(ctxSDK, record.Issuer, msg.Signer); err != nil {
			return nil, err
		} else if ok {
			authorized = true
		}
	}
	if !authorized {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "signer cannot revoke this delegation")
	}
	delegation.Status = types.DelegationRevoked
	if err := m.setDelegation(ctxSDK, delegation); err != nil {
		return nil, err
	}
	return &types.MsgRevokeDelegationResponse{}, nil
}

func (m msgServer) SuspendRight(ctx context.Context, msg *types.MsgSuspendRight) (*types.MsgSuspendRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	if err := m.requireIssuerOrAuthority(ctxSDK, def.Issuer, msg.Signer); err != nil {
		return nil, err
	}
	next, err := perlifecycle.Transition(perlifecycle.State(record.State), perlifecycle.ActionSuspend, "")
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
	}
	record.SuspendedFrom = record.State
	if err := m.applyState(ctxSDK, record, next); err != nil {
		return nil, err
	}
	return &types.MsgSuspendRightResponse{}, nil
}

func (m msgServer) ResumeRight(ctx context.Context, msg *types.MsgResumeRight) (*types.MsgResumeRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	if err := m.requireIssuerOrAuthority(ctxSDK, def.Issuer, msg.Signer); err != nil {
		return nil, err
	}
	target := perlifecycle.State(record.SuspendedFrom)
	next, err := perlifecycle.Transition(perlifecycle.Suspended, perlifecycle.ActionResume, target)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidState, err.Error())
	}
	record.SuspendedFrom = ""
	if err := m.applyState(ctxSDK, record, next); err != nil {
		return nil, err
	}
	return &types.MsgResumeRightResponse{}, nil
}

func (m msgServer) SettleRight(ctx context.Context, msg *types.MsgSettleRight) (*types.MsgSettleRightResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	authority, err := m.GetAuthority(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only the rights authority may settle")
	}
	if paused, err := m.settlement.IsPaused(ctxSDK); err != nil {
		return nil, err
	} else if paused {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement module is paused by authority")
	}
	record, def, err := m.loadAction(ctxSDK, msg.Definition, msg.ActionSeq)
	if err != nil {
		return nil, err
	}
	state := perlifecycle.State(record.State)
	if state != perlifecycle.Approved && state != perlifecycle.SettlementPending {
		return nil, errorsmod.Wrapf(types.ErrInvalidState, "settle from %s", record.State)
	}
	settlement, found, err := m.settlement.GetSettlement(ctxSDK, msg.SettlementId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errorsmod.Wrapf(types.ErrNotFound, "settlement %s", msg.SettlementId)
	}
	if settlement.RightsId != record.RightsId {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement does not reference this right")
	}
	if settlement.Status != "settled" {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement is not confirmed by the provider")
	}
	// Audit R3-05: bind currency/provider-class/payee from the definition.
	// (PER definitions commit monetary terms by hash; there is no numeric
	// obligation amount on-chain to compare — residual documented in the
	// Round-3 addendum.)
	if def.Settlement.Currency != "" && settlement.Currency != def.Settlement.Currency {
		return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement currency does not match definition")
	}
	if def.Settlement.ProviderClass != "" {
		provider, pFound, err := m.settlement.GetProvider(ctxSDK, settlement.ProviderId)
		if err != nil {
			return nil, err
		}
		if !pFound {
			return nil, errorsmod.Wrapf(types.ErrNotFound, "provider %s", settlement.ProviderId)
		}
		if provider.ProviderId != def.Settlement.ProviderClass && provider.AdapterKind != def.Settlement.ProviderClass {
			return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement provider does not match definition provider_class")
		}
	}
	if record.HolderKind == string(pertypes.HolderDID) {
		ok, err := m.identity.MatchesPartyRef(ctxSDK, record.HolderRef, settlement.PayeeRef)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errorsmod.Wrap(types.ErrInvalidState, "settlement payee does not match current holder")
		}
	}
	// Global single-consumption (audit R3-04).
	if err := m.settlement.ConsumeSettlement(ctxSDK, msg.SettlementId, "rights:"+record.RightsId); err != nil {
		return nil, err
	}
	if err := m.applyState(ctxSDK, record, perlifecycle.Settled); err != nil {
		return nil, err
	}
	emit(ctxSDK, "right_settled",
		sdk.NewAttribute("rights_id", record.RightsId),
		sdk.NewAttribute("settlement_id", msg.SettlementId),
	)
	return &types.MsgSettleRightResponse{}, nil
}

func (m msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	authority, err := m.GetAuthority(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only rights authority may update params")
	}
	if msg.Params == nil || msg.Params.Authority != authority {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "params.authority must equal current authority; use RotateAuthority")
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := m.setParams(ctxSDK, msg.Params); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}

func (m msgServer) RotateAuthority(ctx context.Context, msg *types.MsgRotateAuthority) (*types.MsgRotateAuthorityResponse, error) {
	ctxSDK := sdk.UnwrapSDKContext(ctx)
	authority, err := m.GetAuthority(ctxSDK)
	if err != nil {
		return nil, err
	}
	if msg.Signer != authority {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "only rights authority may rotate authority")
	}
	if msg.NewAuthority == "" || msg.NewAuthority != msg.ConfirmNewAuthority || msg.NewAuthority == msg.Signer {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, "invalid new_authority confirmation")
	}
	next := &types.Params{Authority: msg.NewAuthority}
	if err := next.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := m.setParams(ctxSDK, next); err != nil {
		return nil, err
	}
	emit(ctxSDK, "rights_authority_rotated",
		sdk.NewAttribute("old_authority", msg.Signer),
		sdk.NewAttribute("new_authority", msg.NewAuthority),
	)
	return &types.MsgRotateAuthorityResponse{}, nil
}

func (m msgServer) requireIssuerOrAuthority(ctx sdk.Context, issuerDID, signer string) error {
	authority, err := m.GetAuthority(ctx)
	if err != nil {
		return err
	}
	if signer == authority {
		return nil
	}
	ok, err := m.identity.IsController(ctx, issuerDID, signer)
	if err != nil {
		return err
	}
	if !ok {
		return errorsmod.Wrap(types.ErrUnauthorized, "signer is neither issuer nor authority")
	}
	return nil
}

// --- helpers ---

func (m msgServer) loadAction(ctx sdk.Context, defBytes []byte, actionSeq uint64) (*types.RightsRecord, *pertypes.RightsDefinition, error) {
	def := &pertypes.RightsDefinition{}
	if err := percanonical.Decode(defBytes, def); err != nil {
		return nil, nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	if err := def.Validate(); err != nil {
		return nil, nil, errorsmod.Wrap(types.ErrInvalidDefinition, err.Error())
	}
	_, rightsID, err := perhash.RightsID(def)
	if err != nil {
		return nil, nil, err
	}
	record, found, err := m.GetRight(ctx, rightsID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, errorsmod.Wrapf(types.ErrNotFound, "%s", rightsID)
	}
	if actionSeq != record.ActionSeq+1 {
		return nil, nil, errorsmod.Wrapf(types.ErrReplay, "expected %d, got %d", record.ActionSeq+1, actionSeq)
	}
	if record.ExpiresAt != 0 && ctx.BlockTime().Unix() > record.ExpiresAt {
		record.State = string(perlifecycle.Expired)
		record.Version++
		record.UpdatedAt = ctx.BlockTime().Unix()
		_ = m.setRight(ctx, record)
		return nil, nil, errorsmod.Wrap(types.ErrExpired, record.RightsId)
	}
	return record, def, nil
}

func (m msgServer) applyState(ctx sdk.Context, record *types.RightsRecord, next perlifecycle.State) error {
	record.State = string(next)
	record.ActionSeq++
	record.Version++
	record.UpdatedAt = ctx.BlockTime().Unix()
	if err := m.setRight(ctx, record); err != nil {
		return err
	}
	emit(ctx, "right_state_changed",
		sdk.NewAttribute("rights_id", record.RightsId),
		sdk.NewAttribute("state", record.State),
		sdk.NewAttribute("action_seq", strconv.FormatUint(record.ActionSeq, 10)),
	)
	return nil
}

func (m msgServer) touch(ctx sdk.Context, record *types.RightsRecord) error {
	record.ActionSeq++
	record.Version++
	record.UpdatedAt = ctx.BlockTime().Unix()
	return m.setRight(ctx, record)
}

func (m msgServer) recordApproval(ctx sdk.Context, rightsID string, ruleIndex uint32, approver string) error {
	return m.storeService.OpenKVStore(ctx).Set(types.ApprovalKey(rightsID, ruleIndex, approver), []byte{1})
}

func (m msgServer) hasApproval(ctx sdk.Context, rightsID string, ruleIndex uint32, approver string) (bool, error) {
	bz, err := m.storeService.OpenKVStore(ctx).Get(types.ApprovalKey(rightsID, ruleIndex, approver))
	if err != nil {
		return false, err
	}
	return bz != nil, nil
}

func (m msgServer) approvalsSatisfied(ctx sdk.Context, rightsID string, rules []pertypes.ApprovalRule) (bool, error) {
	for ruleIndex, rule := range rules {
		approved := uint32(0)
		for _, approver := range rule.Approvers {
			ok, err := m.hasApproval(ctx, rightsID, uint32(ruleIndex), approver)
			if err != nil {
				return false, err
			}
			if ok {
				approved++
			}
		}
		if approved < rule.Threshold {
			return false, nil
		}
	}
	return true, nil
}

func evidenceHashes(def *pertypes.RightsDefinition) [][]byte {
	hashes := make([][]byte, 0, len(def.Evidence))
	for _, e := range def.Evidence {
		hashes = append(hashes, e.Hash)
	}
	return hashes
}

func hasPermission(perms []pertypes.Permission, want pertypes.Permission) bool {
	for _, p := range perms {
		if p == want {
			return true
		}
	}
	return false
}

func emit(ctx sdk.Context, eventType string, attrs ...sdk.Attribute) {
	ctx.EventManager().EmitEvent(sdk.NewEvent(eventType, attrs...))
}
