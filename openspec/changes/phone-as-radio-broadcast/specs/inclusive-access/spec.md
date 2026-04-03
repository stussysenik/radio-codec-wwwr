## ADDED Requirements

### Requirement: Low-friction listener access
The system SHALL let a listener join a broadcast without mandatory account creation, mandatory application installation, or unnecessary personal data submission.

#### Scenario: First-time listener joins from a phone
- **WHEN** a listener scans a station QR code on a phone with a supported browser
- **THEN** the listener can reach a playable join surface without being forced to create an account

#### Scenario: Listener uses a low-storage device
- **WHEN** a listener uses a device that cannot justify installing another application
- **THEN** the web listener path remains available as a first-class join option

### Requirement: Low-end device compatibility
The system SHALL keep listener-facing web surfaces lightweight enough to remain usable on low-cost smartphones and older browsers that support the required media features.

#### Scenario: Listener uses an older low-cost phone
- **WHEN** a listener opens the join surface on a lower-memory phone
- **THEN** the interface remains usable without requiring a desktop-class device

#### Scenario: Network and device conditions are constrained
- **WHEN** a listener has limited device resources or inconsistent connectivity
- **THEN** the system can still present a reduced-complexity join and playback path if media compatibility exists

### Requirement: Accessible web surfaces
The system SHALL target WCAG 2.2 AA for listener and administration web surfaces.

#### Scenario: Keyboard and focus navigation
- **WHEN** an operator or listener uses keyboard or assistive navigation
- **THEN** critical controls remain operable with visible focus and semantic labeling

#### Scenario: Small-screen interaction
- **WHEN** a listener uses the system on a small touch device
- **THEN** controls remain readable and operable with touch targets suitable for mobile interaction

### Requirement: Privacy-by-default session data handling
The system SHALL minimize personal data collection for core listening and administration flows and SHALL support local operation without mandatory third-party analytics.

#### Scenario: Local session without analytics
- **WHEN** an operator runs a local station with default settings
- **THEN** listener access works without mandatory third-party analytics or account-linked tracking

#### Scenario: Session data is logged
- **WHEN** the system stores session-related records
- **THEN** the stored data is limited to what is necessary for operation, debugging, or explicit administrative policy
