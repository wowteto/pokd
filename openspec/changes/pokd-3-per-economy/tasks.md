# Tasks: pokd-3-per-economy

## 1. Documents

- [x] 1.1 docs/economy/POKD_3_ECONOMIC_ARCHITECTURE.md
- [x] 1.2 docs/per/PER_PROTOCOL_SPECIFICATION.md
- [x] 1.3 docs/per/PER_RIGHTS_OBJECT_SCHEMA.md
- [x] 1.4 docs/per/PER_LIFECYCLE_STATE_MACHINE.md
- [x] 1.5 docs/economy/GENESIS_CONTRIBUTION_TO_RIGHTS.md
- [x] 1.6 docs/economy/NETWORK_REVENUE_ENGINE.md
- [x] 1.7 docs/economy/NODE_CAPITAL_MARKETPLACE.md
- [x] 1.8 docs/economy/PER_PORTFOLIO_AND_VALUE_DISCOVERY.md
- [x] 1.9 docs/economy/ECONOMIC_INTEGRITY_AND_ANTI_PONZI.md
- [x] 1.10 docs/legal/PER_LEGAL_CLASSIFICATION_MATRIX.md
- [x] 1.11 docs/architecture/POKD_3_MIGRATION_PLAN.md
- [x] 1.12 docs/testing/PER_ECONOMY_ACCEPTANCE_TESTS.md

## 2. PER schema 2.0 + classification

- [x] 2.1 Optional v2 fields in RightsDefinition (omitempty, id-stable)
- [x] 2.2 Classification validation (PER-N/S/P/G/M consistency)
- [x] 2.3 Unit tests (classification matrix, legacy validity)

## 3. Transfer/eligibility/portfolio

- [x] 3.1 PER-M transfer gate in MsgTransferRight
- [x] 3.2 RightsByHolder query (portfolio basis)
- [x] 3.3 Economics eligibility evaluations (MsgEvaluateEligibility + query)
- [x] 3.4 Unit tests

## 4. Revenue waterfall tax field

- [x] 4.1 RevenueRecord.tax_amount + MsgRecordRevenue.tax_amount
- [x] 4.2 Distributable = gross − cost − tax − reserve (floor 0)
- [x] 4.3 Unit test

## 5. Verification

- [x] 5.1 go test ./... (chain, per, settlement-adapters)
- [ ] 5.2 Live-network acceptance (blocked on B-02 regression fix + Android loop)
- [x] 5.3 openspec validate pokd-3-per-economy
