# ADR-0001: Consensus substrate and v1 scope

- **Status:** Accepted (Milestone 0)
- **Date:** 2026-12-12

## Context

POKD needs a production-proven BFT consensus and an application framework that
supports custom modules, deterministic execution, protobuf APIs and light-client
verification. Alternatives considered: Substrate, Tendermint core alone, a custom
consensus, Solana-style runtimes, EVM-first chains.

Verified current releases (2026-12-12): Cosmos SDK **v0.55.2**, CometBFT **v0.40.1**,
Go **1.26.x**.

## Decision

Use **Cosmos SDK v0.55.2** with **CometBFT v0.40.1** on Go 1.26.x for the POKD L1.
Do **not** include EVM, CosmWasm, or IBC in the first network release.

## Consequences

- CometBFT provides BFT finality, light-client verification and a mature P2P layer.
- Custom modules implement authority, PER, verification, sponsorship, economics,
  settlement and governance.
- Light clients can verify headers and inclusion proofs with well-understood
  algorithms, which mobile needs.
- No EVM means PER is implemented as native protocol modules; Solidity dApps are not
  supported in v1.
- No IBC means no cross-chain transfers in v1; interoperability comes later.
- Go 1.26.x toolchain is required.

## Alternatives rejected

- **EVM-first:** adds attack surface and toolchain complexity without being needed
  to verify PER rights; incompatible upgrade coupling.
- **Custom consensus:** unjustified risk; no independent review would exist.
- **Substrate:** viable, but the team's verification and mobile proof tooling aligns
  better with CometBFT light clients, and the SDK module model is a better fit for
  protocol-level rights semantics.
