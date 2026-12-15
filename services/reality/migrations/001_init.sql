-- POKD Reality MVP schema (Phase 2).
-- Executable part: the portable records schema actually used by SQLStore
-- (works on PostgreSQL and SQLite-dialect drivers with identical semantics).
-- The normalized §14 target tables are listed as comments for the production
-- migration path; the service repository interface isolates callers from both.

CREATE TABLE IF NOT EXISTS reality_records (
    kind    TEXT NOT NULL,
    id      TEXT NOT NULL,
    payload TEXT NOT NULL,
    PRIMARY KEY (kind, id)
);

CREATE TABLE IF NOT EXISTS reality_idempotency (
    k            TEXT PRIMARY KEY,
    request_hash TEXT NOT NULL,
    status       INTEGER NOT NULL,
    body         TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS reality_audit (
    id      TEXT PRIMARY KEY,
    payload TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS reality_checkpoints (
    id      INTEGER PRIMARY KEY,
    payload TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- Normalized production target (master spec §14) — reference only in MVP:
--
-- Identity:    users, user_credentials, device_credentials, agents,
--              agent_versions, agent_policies
-- Reality:     reality_objects, reality_object_versions,
--              reality_object_metadata, reality_provenance,
--              reality_relationships, reality_capabilities, reality_collections
-- Commerce:    offers, offer_versions, offer_price_history, offer_rights,
--              quotes, orders, order_items
-- Demand:      demand_objects, demand_requirements, demand_matches,
--              demand_offers, demand_bounties
-- PER:         per_rights, per_right_versions, per_right_assignments,
--              per_authorizations, per_budget_records, per_settlement_records,
--              per_audit_events
-- Payments:    payment_requests, payment_transactions, payment_receipts,
--              payment_reconciliation, refunds
-- Verification: contribution_proofs, proof_verifications,
--              verification_challenges, reviewer_assignments,
--              fulfillment_records, fulfillment_evidence, disputes
-- Marketplace: seller_profiles, seller_reputation, buyer_feedback,
--              market_statistics, listings
-- Infrastructure: chain_transactions, chain_events, contract_deployments,
--              indexer_checkpoints, webhook_events, api_keys, audit_logs
-- ---------------------------------------------------------------------------
