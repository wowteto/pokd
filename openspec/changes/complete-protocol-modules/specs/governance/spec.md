# Governance Specification Delta

## ADDED Requirements

### Requirement: Bodies and disclosed members
Governance SHALL define bodies with quorum and threshold basis points, and members with controller accounts and conflict-of-interest disclosure hashes.

#### Scenario: Member management
- **WHEN** the authority adds a member without a disclosure hash
- **THEN** it fails

### Requirement: Member-only proposals and votes
Only active members of the proposal's body SHALL submit proposals or vote, exactly once per proposal.

#### Scenario: Stranger vote
- **WHEN** a non-member votes
- **THEN** it fails

### Requirement: Quorum and threshold tally
At the end of the voting period the module SHALL mark a proposal passed only when participation meets quorum and yes votes meet the threshold of decided votes.

#### Scenario: Quorum missed
- **WHEN** participation is below quorum
- **THEN** the proposal is rejected

### Requirement: Timelocked execution
A passed proposal SHALL be executable only after its timelock height, and execution SHALL apply the typed action.

#### Scenario: Early execution
- **WHEN** execution is attempted during the timelock
- **THEN** it fails

### Requirement: Emergency powers with sunset
Only security-committee members SHALL invoke emergency actions; they SHALL execute immediately, expire after the configured duration, and be reviewable by the oversight body.

#### Scenario: Expiry
- **WHEN** the emergency duration elapses without ratification
- **THEN** the emergency proposal is marked expired in EndBlock

#### Scenario: Oversight ratification
- **WHEN** an oversight member ratifies
- **THEN** the emergency is marked ratified
