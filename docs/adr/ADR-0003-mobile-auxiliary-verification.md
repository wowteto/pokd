# ADR-0003: Mobile devices are auxiliary verifiers, not BFT validators

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

POKD wants genuine mobile participation. Mobile devices are frequently offline,
battery-limited, background-restricted, and easy to emulate at scale. CometBFT
requires stable, high-availability validators with accountable keys.

## Decision

Mobile devices participate in **verification and attestation** (headers, proofs,
state commitments, credentials), not in CometBFT consensus. Mobile roles are
capability-based: participation node, mobile verification node, mobile verification
committee. No mobile signal grants voting power. Committee results are auxiliary and
may only affect application-level state after a separate, reviewed design.

## Consequences

- The consensus security argument stays within CometBFT's BFT model.
- Mobile can operate offline with task deadlines; no liveness assumption.
- PoMV rewards are contribution-based, never consensus-based.
- A future change could give mobile a role in consensus only with a formal spec,
  adversarial model, safety and liveness proofs, sybil analysis, churn analysis, key
  compromise analysis, and independent review.
