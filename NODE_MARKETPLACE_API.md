# Node Marketplace API

Version: draft 1.0. Chain services are under `pokd.nodecapital.v1`; reads are
height-scoped and verifiable (see [API_SPEC.md](API_SPEC.md)).

## 1. Queries (gRPC)

```text
pokd.nodecapital.v1.Query/Node(node_id)
pokd.nodecapital.v1.Query/Project(project_id)
pokd.nodecapital.v1.Query/SupportIntents(project_id)
pokd.nodecapital.v1.Query/Order(order_id)
pokd.nodecapital.v1.Query/Revenue(revenue_id)
pokd.nodecapital.v1.Query/Performance(node_id)
```

## 2. Messages

```text
RegisterNode          operator controls operator_did
UpdateNodeStatus      operator or authority (active/suspended/exited)
PublishProject        operator; full disclosure hashes; C/D gated by legal review
CloseProject          operator or authority
RecordSupportIntent   supporter controls supporter_did; type A/B open, C/D gated
CreateOrder           customer controls customer_did; node active; budget funded
AcceptOrder           node operator accepts
CompleteOrder         node operator + economics contribution proof id
AcceptDelivery        customer accepts completed order
RecordRevenue         customer or authority; computes distributable + shares
LinkRevenueSettlement authority links a settlement id
MarkRevenueSettled    authority; requires provider-confirmed settlement
UpdatePerformance     authority only (metrics in bps/ms)
```

## 3. Performance fields

`uptime_bps`, `latency_ms`, `accuracy_bps`, `task_completion_bps`,
`security_bps`, `reliability_bps`, `cost_efficiency_bps`, `disputes_count`,
`updated_at`. All bps fields ∈ [0, 10000]. Scores inform order matching only;
they never change CometBFT voting power.

## 4. Errors

Unified envelope per API_SPEC.md; module codes: `NC_UNAUTHORIZED`,
`NC_NOT_FOUND`, `NC_INVALID`, `NC_BUDGET`, `NC_STATE`, `NC_LEGAL_GATE`,
`NC_UNSETTLED`.

## 5. Off-chain services

- Indexer projects node/project/order/revenue/performance records for discovery.
- Verification coordinator supplies contribution proofs for mobile tasks.
- Settlement adapters execute payments with providers (interface in
  `services/settlement-adapters`).
