## ADDED Requirements

### Requirement: Mandatory interoperable baseline profile
The system SHALL define a mandatory interoperable audio profile using Opus at 48 kHz with fullband audio, stereo support, and a high-bitrate operating range suitable for live program audio.

#### Scenario: Compatible listener joins a baseline station
- **WHEN** a listener supports the mandatory baseline profile
- **THEN** the broadcaster and listener can negotiate a compatible session without vendor-specific extensions

#### Scenario: Station advertises baseline capabilities
- **WHEN** a broadcaster publishes a station descriptor
- **THEN** the descriptor includes the mandatory baseline profile in its supported audio profiles

### Requirement: Pre-session audio profile negotiation
The system SHALL negotiate a single shared audio profile before media transport begins.

#### Scenario: Multiple profiles are available
- **WHEN** broadcaster and listener support more than one common profile
- **THEN** the session selects one profile according to a deterministic priority order

#### Scenario: No shared profile exists
- **WHEN** broadcaster and listener do not share any supported audio profile
- **THEN** the listener is rejected before media setup and receives a compatibility error

### Requirement: Optional PCM diagnostic profile
The system SHALL define an optional uncompressed PCM diagnostic profile for trusted local evaluation environments, and SHALL NOT require that profile for interoperability.

#### Scenario: Both sides support PCM diagnostics
- **WHEN** broadcaster and listener explicitly allow the PCM diagnostic profile
- **THEN** the session can negotiate PCM instead of the baseline profile

#### Scenario: Listener lacks PCM support
- **WHEN** a broadcaster advertises the optional PCM diagnostic profile but the listener does not support it
- **THEN** the session falls back to another common profile or rejects the join if none exists

### Requirement: Low-bandwidth compatibility profile
The system SHALL define at least one lower-bitrate compatibility profile so sessions can remain reachable on weaker networks and lower-cost devices when the mandatory baseline profile is not viable.

#### Scenario: Weak-network listener joins
- **WHEN** a listener cannot sustain the mandatory baseline profile but supports the compatibility profile
- **THEN** the session can negotiate the compatibility profile instead of failing immediately

#### Scenario: Broadcaster prefers high quality but allows fallback
- **WHEN** the broadcaster enables fallback profiles and a listener cannot maintain the baseline profile
- **THEN** negotiation prefers the highest common viable profile before rejecting the session

### Requirement: Session quality metadata
The system SHALL expose the selected audio profile, target bitrate, achieved bitrate, and transport health metrics as session metadata.

#### Scenario: Listener is connected
- **WHEN** a listener is actively receiving audio
- **THEN** the listener can inspect the selected profile and current quality metrics for the session

#### Scenario: Broadcaster changes bitrate settings
- **WHEN** the broadcaster updates bitrate settings within the negotiated profile envelope
- **THEN** the session metadata reflects the new operating target
