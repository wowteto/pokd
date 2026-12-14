// Package lifecycle defines the PER rights state machine.
package lifecycle

import "fmt"

// State is a rights lifecycle state.
type State string

const (
	Draft             State = "draft"
	Authorized        State = "authorized"
	Issued            State = "issued"
	Active            State = "active"
	Exercised         State = "exercised"
	Approved          State = "approved"
	SettlementPending State = "settlement_pending"
	Settled           State = "settled"
	Expired           State = "expired"
	Revoked           State = "revoked"
	Disputed          State = "disputed"
	Suspended         State = "suspended"
	Rejected          State = "rejected"
)

// Action is a lifecycle action.
type Action string

const (
	ActionAuthorize         Action = "authorize"
	ActionIssue             Action = "issue"
	ActionActivate          Action = "activate"
	ActionExercise          Action = "exercise"
	ActionApprove           Action = "approve"
	ActionRequestSettlement Action = "request_settlement"
	ActionSettle            Action = "settle"
	ActionExpire            Action = "expire"
	ActionRevoke            Action = "revoke"
	ActionSuspend           Action = "suspend"
	ActionResume            Action = "resume"
	ActionDispute           Action = "dispute"
	ActionResolve           Action = "resolve"
	ActionReject            Action = "reject"
)

// Terminal reports whether no action can leave the state.
func (s State) Terminal() bool {
	switch s {
	case Settled, Expired, Revoked, Rejected:
		return true
	}
	return false
}

// Known reports whether s is a defined state.
func (s State) Known() bool {
	switch s {
	case Draft, Authorized, Issued, Active, Exercised, Approved, SettlementPending,
		Settled, Expired, Revoked, Disputed, Suspended, Rejected:
		return true
	}
	return false
}

var transitions = map[State]map[Action]State{
	Draft: {
		ActionAuthorize: Authorized,
		ActionRevoke:    Revoked,
	},
	Authorized: {
		ActionIssue:  Issued,
		ActionRevoke: Revoked,
		ActionReject: Rejected,
	},
	Issued: {
		ActionActivate: Active,
		ActionRevoke:   Revoked,
		ActionSuspend:  Suspended,
		ActionExpire:   Expired,
	},
	Active: {
		ActionExercise: Exercised,
		ActionRevoke:   Revoked,
		ActionSuspend:  Suspended,
		ActionExpire:   Expired,
		ActionDispute:  Disputed,
	},
	Exercised: {
		ActionApprove: Approved,
		ActionReject:  Rejected,
		ActionDispute: Disputed,
		ActionSuspend: Suspended,
		ActionRevoke:  Revoked,
	},
	Approved: {
		ActionRequestSettlement: SettlementPending,
		ActionDispute:           Disputed,
		ActionSuspend:           Suspended,
		ActionRevoke:            Revoked,
	},
	SettlementPending: {
		ActionSettle:  Settled,
		ActionDispute: Disputed,
		ActionSuspend: Suspended,
	},
	Disputed: {
		ActionResolve: Approved, // target validated by caller
	},
	Suspended: {
		ActionResume: Active, // target validated by caller
	},
}

// Transition computes the next state. resumeTarget is required for Resume and
// Resolve and must be an allowed destination.
func Transition(current State, action Action, target State) (State, error) {
	if !current.Known() {
		return "", fmt.Errorf("lifecycle: unknown state %q", current)
	}
	if current.Terminal() {
		return "", fmt.Errorf("lifecycle: state %q is terminal", current)
	}

	if action == ActionExpire {
		return Expired, nil
	}

	next, ok := transitions[current][action]
	if !ok {
		return "", fmt.Errorf("lifecycle: action %q not allowed from %q", action, current)
	}

	switch action {
	case ActionResume:
		if !resumable(target) {
			return "", fmt.Errorf("lifecycle: cannot resume into %q", target)
		}
		return target, nil
	case ActionResolve:
		if target != Approved && target != Rejected && target != Revoked {
			return "", fmt.Errorf("lifecycle: cannot resolve into %q", target)
		}
		return target, nil
	default:
		return next, nil
	}
}

func resumable(s State) bool {
	switch s {
	case Authorized, Issued, Active, Exercised, Approved, SettlementPending:
		return true
	}
	return false
}
