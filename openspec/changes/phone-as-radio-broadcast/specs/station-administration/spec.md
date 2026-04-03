## ADDED Requirements

### Requirement: Minimal local station administration
The system SHALL provide a minimal administration interface that lets an operator configure station identity, start or stop a broadcast, inspect join surfaces, and view basic listener and transport status.

#### Scenario: Operator starts a station
- **WHEN** an operator opens the administration interface on a host running the station
- **THEN** the operator can set the station name and activate a joinable live session

#### Scenario: Operator inspects join tools
- **WHEN** a station is active
- **THEN** the administration interface shows the current join URL, QR payload, and basic listener status

### Requirement: Deployment privacy modes
The system SHALL expose explicit privacy modes for local-only operation, private remote operation, and public internet operation.

#### Scenario: Operator chooses local-only mode
- **WHEN** the operator selects the local-only privacy mode
- **THEN** the station limits listener reachability to the local environment and does not require a third-party control service

#### Scenario: Operator chooses private remote mode
- **WHEN** the operator selects the private remote mode
- **THEN** the station exposes only the join surfaces required for invited private listeners

#### Scenario: Operator chooses public mode
- **WHEN** the operator selects the public mode
- **THEN** the system indicates that internet-facing proxy and relay infrastructure are required before the station is broadly reachable

### Requirement: Appliance-friendly host operation
The system SHALL be deployable as an installable service on common Linux-class hosts, including Raspberry Pi devices and older x86 computers.

#### Scenario: Host restarts
- **WHEN** a configured host reboots
- **THEN** the station service can resume according to its configured startup policy

#### Scenario: Operator uses an old laptop as a station
- **WHEN** the operator installs the station service on a supported laptop or small computer
- **THEN** the host can operate as a dedicated station without requiring custom firmware changes

### Requirement: No mandatory cloud dependency
The system SHALL support a complete local-only deployment without mandatory dependency on a third-party cloud service for discovery, control, or media transport.

#### Scenario: Local private event
- **WHEN** a station is created for listeners on the same local environment
- **THEN** the session can be created, joined, and operated without contacting an external cloud control plane

#### Scenario: External control services are unavailable
- **WHEN** internet access is unavailable during a local-only session
- **THEN** local broadcast and local listener join remain functional
