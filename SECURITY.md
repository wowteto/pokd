# Security Policy

## Status

POKD is pre-alpha. An internal AI security audit was performed on 2026-12-14
(`docs/security/AI_SECURITY_AUDIT_2026-12-14.md`, including an independent
read-only reviewer-agent session whose findings F-01–F-17 were remediated).
**No independent third-party audit has been performed**, and nothing has been
formally verified or deployed to a public network. Do not use it to protect
real economic rights or real funds.

## Reporting a vulnerability

- Do **not** open a public issue containing exploit details.
- Report privately via GitHub Private Vulnerability Reporting:
  https://github.com/wowteto/pokd/security/advisories/new (enabled 2026-12-14).
  Reports there are visible only to repository maintainers until disclosure.
- Include: affected component, version/commit, reproduction steps or proof of
  concept, impact assessment, and whether you intend to disclose publicly.
- We aim to acknowledge within 7 days, provide a remediation plan within 30 days,
  and credit reporters who wish to be credited.

## Scope

In scope: chain modules, PER protocol libraries, mobile client, services, build and
release pipeline, key management, and the specifications in this repository.

Out of scope: third-party dependencies (report upstream), social engineering, and
issues that require a compromised operating system or root access without crossing a
documented trust boundary.

## Security assumptions (summary)

1. CometBFT safety holds only with less than 1/3 Byzantine voting power; liveness
   with less than 2/3. See CONSENSUS_SPEC.md.
2. Tokenless consensus has **no economic slashing**; security relies on permissioned
   admission, power caps, transparency, and organizational accountability.
3. Mobile devices are untrusted, often offline, and may be rooted, emulated, or
   cloned. Mobile verification is auxiliary and cross-checked.
4. Issuers may be malicious; the chain enforces authorization, signatures, lifecycle
   guards, and auditability, not honesty.
5. Settlement providers may be compromised; payments require authenticated
   confirmation and reconciliation.
6. Governance may be captured; mitigations are structural (multiple bodies,
   timelocks, oversight), not cryptographic.

## Key management

- No private keys, mnemonics, or API tokens in the repository, tests, fixtures, logs,
  or CI variables that are exposed to forks.
- Validator consensus keys: HSM or equivalent, documented per operator.
- Mobile keys: Android Keystore / Secure Enclave where available, with rotation,
  revocation and recovery.
- Test keys are clearly labeled and never usable on a public network.

## Dependency policy

- Pin versions and commit lockfiles (`go.sum`, `Cargo.lock`, Gradle verification).
- Verified baseline: Cosmos SDK v0.55.2, CometBFT v0.40.1.
- Review advisories before upgrades; coordinated upgrades for state-breaking releases.
- Prefer well-maintained cryptographic libraries; never implement bespoke primitives.

## Release process (target)

- Reproducible builds, signed release artifacts, published checksums.
- Coordinated upgrade heights with Cosmovisor.
- Every release notes state-breaking changes and migration tests.
- No release is described as audited unless an audit report exists.

## Disclosure and incident response

Incidents are handled by the Security Committee (GOVERNANCE_SPEC.md) with an
incident log, user notice where appropriate, and a post-mortem. Emergency powers are
time-limited and reviewed.

## Node-capital security

Node-capital threats (fake projects, fabricated revenue, double settlement,
provider forgery, yield marketing, sybil performance inflation) are tracked in
[NODE_CAPITAL_THREAT_MODEL.md](NODE_CAPITAL_THREAT_MODEL.md) with binding
anti-Ponzi rules in [NODE_ECONOMIC_SECURITY.md](NODE_ECONOMIC_SECURITY.md).
Revenue-share support (types C/D) is legal-review gated; the protocol never
custodies supporter funds.
