# Proposal: bootstrap-pokd

## Why

The repository is empty. POKD needs a coherent, specification-first foundation
before any code is written: architecture, consensus model, PER protocol, mobile
verification, economics, governance, security assumptions, and an implementation
plan. Without this, implementation would be ad-hoc and would risk silently
introducing a token, unsafe mobile consensus, or privacy violations.

## What changes

- Establish the project documentation set (README, ARCHITECTURE, CONSENSUS_SPEC,
  PER_SPEC, MOBILE_VERIFICATION_SPEC, NODE_ECONOMICS, GOVERNANCE_SPEC, API_SPEC,
  DATA_MODEL, SECURITY, THREAT_MODEL, ROADMAP, CONTRIBUTING, CHANGELOG).
- Record six architecture decisions (ADR-0001 … ADR-0006).
- Define capability requirements for consensus, PER, mobile verification,
  sponsorship, node economics, agent authorization, and security.
- Plan Milestone 1 (minimal sovereign devnet) without implementing it yet.

## Milestone

Milestone 0. Out of scope: chain code, mobile code, devnet, PER execution, any
deployment, any token.

## Impact

- New: `openspec/`, `docs/adr/`, all root specifications.
- Affected: none (empty repository).
- Risk: over-specification. Mitigation: each capability spec is a delta that will be
  refined through further changes before implementation.
