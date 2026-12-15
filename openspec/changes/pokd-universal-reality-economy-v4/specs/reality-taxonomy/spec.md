# Reality Taxonomy Specification Delta

## ADDED Requirements

### Requirement: Hierarchical taxonomy
Objects SHALL declare exactly one primary type from the taxonomy
(PhysicalResource, DigitalResource, DataResource, HumanCapability,
MachineCapability, ServiceResource, KnowledgeResource, ScientificResource,
SimulationResource, OutcomeResource) and MAY carry secondary classifications.

#### Scenario: Primary type required
- **WHEN** a registration omits the primary type
- **THEN** the API rejects it

### Requirement: Categories A–I
Objects SHALL carry a category (A Visual, B Human Activity, C Motion,
D Environmental/Sensor, E Skills/Knowledge, F Scientific, G Simulated,
H Physical Capability/Service, I Digital/Machine-Accessible). Categories are
extensible without breaking existing records.

#### Scenario: Category filter
- **WHEN** a client lists objects with category=C
- **THEN** only motion/physical-interaction objects are returned

### Requirement: Versioned taxonomy
Taxonomy versions SHALL be independently versioned; records SHALL store the
taxonomy version they were classified under.

#### Scenario: Taxonomy upgrade
- **WHEN** taxonomy v2 is published
- **THEN** v1 records remain valid and readable
