# Contributing to POKD

## Specification first

1. Every significant change starts as an OpenSpec change under `openspec/changes/`.
2. Approved changes are implemented task by task from `tasks.md`.
3. Main specs under `openspec/specs/` are updated only when a change is archived.
4. Architecture decisions that constrain multiple modules require an ADR in `docs/adr/`.

## Non-negotiable constraints

Contributions must not silently introduce:

- a transferable native token, mining token or staking token;
- consensus weight derived from stake, referrals, Goodness Points, account count,
  app usage or device count;
- permanent background execution as a mobile security assumption;
- personal identity, banking or health data on-chain;
- an external payment marked as settled without authenticated provider confirmation;
- a claim of decentralization, audit or formal verification that has not happened.

If a task seems to require one of these, stop and open a design discussion.

## Code standards (once code exists)

- Go: `gofmt`, `go vet`, `golangci-lint`; every module has unit and integration tests.
- Rust (mobile verification core): `cargo fmt`, `cargo clippy -- -D warnings`, `cargo test`.
- Kotlin: ktlint, Android instrumentation tests where a device/emulator is available.
- No secrets or private keys in the repository or tests fixtures that look like real keys.
- Dependency lockfiles are committed (`go.sum`, `Cargo.lock`, Gradle lockfiles).
- Never report a test as passing unless it was executed.

## Commits and PRs

- Conventional commit prefixes (`feat:`, `fix:`, `docs:`, `spec:`, `test:`, `chore:`).
- A PR references its OpenSpec change id.
- Security-sensitive changes need a reviewer who did not write the change.

## Security disclosure

Do not open public issues with exploit details. Contact the maintainers privately;
a disclosure channel will be published with the first public repository hosting.

## License

The project is licensed under the Apache License 2.0 (see [LICENSE](LICENSE)).
By submitting a contribution you agree to license it under those terms.
