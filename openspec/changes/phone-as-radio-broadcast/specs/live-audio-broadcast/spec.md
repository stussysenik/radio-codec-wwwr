## ADDED Requirements

### Requirement: One-to-many live audio session
The system SHALL allow one broadcaster to originate a live audio session for multiple listeners on a nearby network.

#### Scenario: Broadcaster starts a session
- **WHEN** the broadcaster activates a station and begins audio capture
- **THEN** the system creates a joinable live session for compatible listeners

#### Scenario: Multiple listeners attach
- **WHEN** more than one compatible listener joins the same active station
- **THEN** each admitted listener receives the live program audio from the same broadcaster session

### Requirement: Live-edge join behavior
The system SHALL let a listener join an already-running session and begin playback from the current live edge without requiring the broadcaster to restart.

#### Scenario: Listener joins after broadcast has started
- **WHEN** a listener is admitted to a session that is already in progress
- **THEN** playback begins from the current live edge after transport negotiation completes

#### Scenario: Listener rejoins after a temporary disconnect
- **WHEN** a previously connected listener reconnects while the station is still active
- **THEN** the system attempts to restore playback at the current live edge

### Requirement: Session state signaling
The system SHALL signal session lifecycle state changes, including start, pause, resume, and stop, to connected listeners.

#### Scenario: Broadcaster pauses transmission
- **WHEN** the broadcaster pauses the live session
- **THEN** connected listeners receive a paused state instead of continuing stale playback

#### Scenario: Broadcaster stops transmission
- **WHEN** the broadcaster stops the live session
- **THEN** connected listeners are notified that the station is no longer active

### Requirement: Local-network latency target
The system SHALL be designed to target sub-250-millisecond end-to-end latency on a healthy local network while using the mandatory baseline profile.

#### Scenario: Healthy local session
- **WHEN** broadcaster and listener are on a healthy nearby network using the mandatory profile
- **THEN** the implementation reports a latency target consistent with near-live monitoring

#### Scenario: Network degrades
- **WHEN** the network can no longer sustain the target latency
- **THEN** the session remains live and surfaces degraded transport metrics to the application
