# Tasks: node-capital-economy

## 1. Audit and documents

- [x] 1.1 Audit repository, modules and existing OpenSpec changes
- [x] 1.2 NODE_CAPITAL_ECONOMY.md
- [x] 1.3 NODE_REVENUE_MODEL.md
- [x] 1.4 NODE_CAPITAL_MARKETPLACE.md
- [x] 1.5 NODE_PROJECT_SCHEMA.md
- [x] 1.6 NODE_PER_RIGHTS_SPEC.md
- [x] 1.7 NODE_SETTLEMENT_SPEC.md
- [x] 1.8 NODE_ECONOMIC_SECURITY.md
- [x] 1.9 NODE_CAPITAL_THREAT_MODEL.md
- [x] 1.10 NODE_MARKETPLACE_API.md
- [x] 1.11 NODE_CAPITAL_ROADMAP.md
- [x] 1.12 Update ARCHITECTURE, PER_SPEC, NODE_ECONOMICS, SECURITY, THREAT_MODEL, GOVERNANCE_SPEC, ROADMAP, README

## 2. x/nodecapital module

- [x] 2.1 Proto: node, project, support intent, order, revenue, performance, Msg, Query
- [x] 2.2 Types: keys, statuses, validation, errors
- [x] 2.3 Keeper storage + genesis import/export
- [x] 2.4 RegisterNode / UpdateNodeStatus
- [x] 2.5 PublishProject / CloseProject (disclosure + C/D legal gate)
- [x] 2.6 RecordSupportIntent (A/B open; C/D gated)
- [x] 2.7 CreateOrder (funded budget via economics) / Accept / Complete (proof) / AcceptDelivery
- [x] 2.8 RecordRevenue (distributable math, loss floor, bps rules, backer gate)
- [x] 2.9 LinkRevenueSettlement / MarkRevenueSettled (settlement-gated)
- [x] 2.10 UpdatePerformance (authority-only, range-validated)
- [x] 2.11 Query service + AutoCLI

## 3. Settlement adapter interface

- [x] 3.1 services/settlement-adapters: SettlementAdapter interface
- [x] 3.2 MockAdapter (in-memory, deterministic) for tests/devnet
- [x] 3.3 Adapter unit tests

## 4. App wiring

- [x] 4.1 Keeper with identity/economics/settlement interfaces; module registration
- [x] 4.2 Genesis/export ordering; localnet parameters

## 5. Tests and regression

- [x] 5.1 Nodecapital keeper tests (auth, gates, order flow, revenue math, settlement gating, performance)
- [x] 5.2 Full `go test ./...` in chain, per, and settlement-adapters
- [x] 5.3 Localnet acceptance (`-Action test`, `-Action per-test`, `-Action gov-test`)
- [x] 5.4 OpenSpec validation
