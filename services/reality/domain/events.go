package domain

import "time"

// Event kinds published by the application layer. Ecosystem components
// (indexer, graph projection, notifications, MCP gateway, analytics)
// subscribe independently — producers never call consumers directly.
const (
	EventObjectCreated       = "object.created"
	EventObjectAnchored      = "object.anchored"
	EventObjectAnchorFailed  = "object.anchor_failed"
	EventObjectPublished     = "object.published"
	EventObjectSuperseded    = "object.superseded"
	EventOfferCreated        = "offer.created"
	EventOfferWithdrawn      = "offer.withdrawn"
	EventQuoteCreated        = "quote.created"
	EventDemandCreated       = "demand.created"
	EventDemandMatched       = "demand.matched"
	EventRightCreated        = "right.created"
	EventRightAssigned       = "right.assigned"
	EventRightAuthorized     = "right.authorized"
	EventRightActivated      = "right.activated"
	EventRightExercised      = "right.exercised"
	EventRightRevoked        = "right.revoked"
	EventRightSettled        = "right.settled"
	EventAgentCreated        = "agent.created"
	EventAgentPolicyUpdated  = "agent.policy_updated"
	EventAgentRevoked        = "agent.revoked"
	EventOrderCreated        = "order.created"
	EventPaymentSettled      = "payment.settled"
	EventPaymentRefunded     = "payment.refunded"
	EventFulfillmentCreated  = "fulfillment.created"
	EventFulfillmentComplete = "fulfillment.completed"
	EventProofCreated        = "proof.created"
	EventDisputeOpened       = "dispute.opened"
	EventDisputeResolved     = "dispute.resolved"
	EventBountyCreated       = "bounty.created"
	EventBountyClaimed       = "bounty.claimed"
	EventBountySubmitted     = "bounty.submitted"
	EventBountyClosed        = "bounty.closed" // accepted->earned or rejected
)

// Event is one domain event on the ecosystem bus.
type Event struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	Actor  string    `json:"actor,omitempty"`
	Target string    `json:"target,omitempty"`
	Detail string    `json:"detail,omitempty"`
	At     time.Time `json:"at"`
}
