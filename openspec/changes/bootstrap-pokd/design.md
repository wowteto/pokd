# Design: bootstrap-pokd

## Approach

1. Inspect the environment and upstream versions (done: Cosmos SDK v0.55.2,
   CometBFT v0.40.1, Go 1.26.x, OpenSpec 2.x).
2. Write the normative specifications first; they are the source of truth for
   implementation.
3. Record irreversible architectural choices as ADRs.
4. Define capability deltas in OpenSpec so each future implementation change can
   reference precise requirements and scenarios.
5. Plan Milestone 1 as a separate change (`minimal-devnet`), not here.

## Key decisions

| Decision | ADR |
| --- | --- |
| Cosmos SDK + CometBFT, no EVM/IBC in v1 | ADR-0001 |
| Custom `x/authority`, no staking | ADR-0002 |
| Mobile is auxiliary verification | ADR-0003 |
| PER definitions off-chain, commitments on-chain | ADR-0004 |
| Non-transferable `upokd` + sponsorship | ADR-0005 |
| Kotlin + Rust mobile core | ADR-0006 |

## Security considerations

Residual risks at this stage are architectural, not code-level:

- **Tokenless consensus has no economic security** (threat C2, C4). Mitigation is
  permissioned admission, power caps and governance; residual risk remains high for
  a small validator set.
- **Mobile sybil resistance is unsolved without identity anchors** (M1). PoMV is
  explicitly a work record, not personhood.
- **Randomness for committee selection is biasable in the MVP** (documented in
  MOBILE_VERIFICATION_SPEC.md §6).
- **PER cannot determine legal classification** (P10). Regulated profile stays gated.

No code exists yet, so no runtime vulnerability can be fixed or claimed fixed in this
change.

## Alternatives

- Write chain code first: rejected; the prompt and project principles require
  specification-first development and the empty environment cannot build code yet.
- One giant spec: rejected; capability deltas keep requirements testable.
