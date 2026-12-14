package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pokd/pokd/per/lifecycle"
)

func TestHappyPath(t *testing.T) {
	steps := []struct {
		action lifecycle.Action
		state  lifecycle.State
	}{
		{lifecycle.ActionAuthorize, lifecycle.Authorized},
		{lifecycle.ActionIssue, lifecycle.Issued},
		{lifecycle.ActionActivate, lifecycle.Active},
		{lifecycle.ActionExercise, lifecycle.Exercised},
		{lifecycle.ActionApprove, lifecycle.Approved},
		{lifecycle.ActionRequestSettlement, lifecycle.SettlementPending},
		{lifecycle.ActionSettle, lifecycle.Settled},
	}
	current := lifecycle.Draft
	for _, step := range steps {
		next, err := lifecycle.Transition(current, step.action, "")
		require.NoError(t, err)
		require.Equal(t, step.state, next)
		current = next
	}
	require.True(t, current.Terminal())
}

func TestInvalidTransitions(t *testing.T) {
	cases := []struct {
		current lifecycle.State
		action  lifecycle.Action
	}{
		{lifecycle.Draft, lifecycle.ActionIssue},
		{lifecycle.Authorized, lifecycle.ActionActivate},
		{lifecycle.Settled, lifecycle.ActionDispute},
		{lifecycle.Revoked, lifecycle.ActionAuthorize},
		{lifecycle.Active, lifecycle.ActionSettle},
	}
	for _, c := range cases {
		_, err := lifecycle.Transition(c.current, c.action, "")
		require.Error(t, err, "%s + %s", c.current, c.action)
	}
}

func TestSuspendResume(t *testing.T) {
	next, err := lifecycle.Transition(lifecycle.Active, lifecycle.ActionSuspend, "")
	require.NoError(t, err)
	require.Equal(t, lifecycle.Suspended, next)

	next, err = lifecycle.Transition(lifecycle.Suspended, lifecycle.ActionResume, lifecycle.Active)
	require.NoError(t, err)
	require.Equal(t, lifecycle.Active, next)

	_, err = lifecycle.Transition(lifecycle.Suspended, lifecycle.ActionResume, lifecycle.Settled)
	require.Error(t, err)
}

func TestDisputeResolve(t *testing.T) {
	next, err := lifecycle.Transition(lifecycle.Active, lifecycle.ActionDispute, "")
	require.NoError(t, err)
	require.Equal(t, lifecycle.Disputed, next)

	next, err = lifecycle.Transition(lifecycle.Disputed, lifecycle.ActionResolve, lifecycle.Approved)
	require.NoError(t, err)
	require.Equal(t, lifecycle.Approved, next)

	_, err = lifecycle.Transition(lifecycle.Disputed, lifecycle.ActionResolve, lifecycle.Active)
	require.Error(t, err)
}

func TestExpireFromAnyNonTerminal(t *testing.T) {
	for _, state := range []lifecycle.State{lifecycle.Draft, lifecycle.Issued, lifecycle.Active, lifecycle.SettlementPending} {
		next, err := lifecycle.Transition(state, lifecycle.ActionExpire, "")
		require.NoError(t, err)
		require.Equal(t, lifecycle.Expired, next)
	}
}
