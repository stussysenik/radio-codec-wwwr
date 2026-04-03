## 1. Project Setup

- [ ] 1.1 Initialize version control and basic project metadata for the repository.
- [x] 1.2 Initialize the Go workspace and create the `stationd` service entrypoint.
- [ ] 1.3 Create a shared protocol package or module boundary for station, session, admin, and audio profile types.
- [x] 1.4 Scaffold an embedded static web UI for listener join and station administration.

## 2. Discovery And Join

- [ ] 2.1 Implement the station descriptor schema and serialization format.
- [ ] 2.2 Implement passive local discovery for ephemeral station announcements.
- [ ] 2.3 Implement QR join payload generation and validation with expiry handling.
- [ ] 2.4 Add listener-side join flow for passive discovery and QR fallback.

## 3. Live Audio Session

- [ ] 3.1 Implement broadcaster session lifecycle controls for start, pause, and stop.
- [ ] 3.2 Implement listener admission and session state synchronization.
- [ ] 3.3 Implement the initial WebRTC audio transport for one broadcaster and multiple listeners.
- [ ] 3.4 Add late-join handling so listeners begin at the live edge instead of waiting for a restart.

## 4. Audio Profiles

- [ ] 4.1 Define the mandatory Opus high-bitrate profile in shared protocol metadata.
- [ ] 4.2 Implement audio profile negotiation before media begins.
- [ ] 4.3 Define a low-bandwidth fallback profile for weak-network and low-cost listeners.
- [ ] 4.4 Define and gate an optional PCM diagnostic profile for trusted local evaluation.
- [ ] 4.5 Capture latency, packet loss, and achieved bitrate metrics for each session.

## 5. Quality Evaluation

- [ ] 5.1 Create conformance fixtures and golden session descriptors for protocol testing.
- [ ] 5.2 Add automated tests for discovery, join token expiry, and audio profile fallback.
- [ ] 5.3 Add an offline evaluation harness for Julia or MATLAB without coupling it to runtime builds.
- [ ] 5.4 Document acceptance targets for join time, live-edge latency, and perceived audio quality.

## 6. Administration And Deployment

- [ ] 6.1 Implement local station administration for title, privacy mode, and session controls.
- [ ] 6.2 Add `LAN Radio`, `Private Radio`, and `Public Radio` deployment presets.
- [ ] 6.3 Create a Linux service install path for Raspberry Pi and old-computer hosts.
- [ ] 6.4 Add a bootable-appliance deployment target after the installable service path works.

## 7. Inclusive Access

- [ ] 7.1 Build the listener web flow to work without account creation or mandatory app install.
- [ ] 7.2 Set performance budgets for low-end phones and keep the web bundle within them.
- [ ] 7.3 Add WCAG 2.2 AA checks for listener and admin surfaces.
- [ ] 7.4 Minimize default logging, analytics, and retention in line with privacy-by-default goals.
