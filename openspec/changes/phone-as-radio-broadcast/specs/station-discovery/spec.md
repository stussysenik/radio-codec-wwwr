## ADDED Requirements

### Requirement: Ephemeral station announcement
The system SHALL let a broadcaster publish an ephemeral station descriptor that includes a station identifier, display name, reachability data, supported audio profiles, and expiration metadata.

#### Scenario: Listener discovers a nearby station
- **WHEN** a broadcaster starts a local session on a network that allows passive discovery
- **THEN** nearby listeners can enumerate the station descriptor without manual address entry

#### Scenario: Station expires or stops
- **WHEN** the broadcaster stops the session or the announcement lifetime elapses
- **THEN** listeners stop presenting the station as joinable

### Requirement: QR join payload fallback
The system SHALL generate a short-lived QR join payload that encodes the station identifier, rendezvous endpoint, admission token, and expiration time.

#### Scenario: Passive discovery is unavailable
- **WHEN** a listener cannot receive passive station announcements
- **THEN** scanning the QR payload opens a join flow using the encoded station metadata

#### Scenario: Join payload is expired
- **WHEN** a listener attempts to join with an expired QR payload
- **THEN** the system rejects the join request and indicates that a new payload is required

### Requirement: Join payload integrity
The system SHALL reject station descriptors or join payloads that are missing required fields or fail integrity validation.

#### Scenario: Descriptor is malformed
- **WHEN** a listener receives a station descriptor without a station identifier or reachability data
- **THEN** the listener ignores the descriptor and does not present it as joinable

#### Scenario: Token integrity fails
- **WHEN** a listener submits a join payload whose integrity check fails
- **THEN** the broadcaster rejects admission before media setup begins
