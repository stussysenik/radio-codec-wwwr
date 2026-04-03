# Roadmap

## Phase 0: Freeze The Product Shape

Goal:
Define the smallest product that is still worth building.

Deliverables:

- frozen v1 concept
- clear deployment profiles
- clear device capability tiers
- clear source adapter model
- clear accessibility and privacy defaults

Exit criteria:

- operator story is understandable in one page
- listener story is understandable in one page
- input sources are explicitly scoped

## Phase 0.5: Scientific Validation Lane

Goal:
Create the separate research lane before the runtime architecture hardens too far.

Deliverables:

- `RESEARCH.md`
- research directory layout
- Julia validation lane
- MATLAB reference lane
- Python orchestration lane with DSPy, LangChain, and LangSmith integration
- Lisp symbolic lane
- shared research assets area

Exit criteria:

- the boundary between research and runtime is explicit
- validation work has a home in the repo
- reference outputs can be produced independently of the runtime

## Phase 1: Station Core

Goal:
Create the smallest working `stationd` runtime in Go.

Deliverables:

- Go module and repo structure
- `stationd` entrypoint
- config loading
- structured logging
- health endpoints
- embedded static assets

Exit criteria:

- one binary starts cleanly
- one config file or local setup flow works
- basic admin page is served from the same process

## Phase 2: Source Pipeline

Goal:
Normalize different audio inputs into one program stream.

Deliverables:

- source adapter interface
- `mic` source
- `line-in` source
- source health and level reporting
- one active source selection model

Exit criteria:

- operator can select a source
- operator sees source state before going live
- all sources feed the same internal audio path

## Phase 3: Discovery And Join

Goal:
Make joining feel instant and local-first.

Deliverables:

- local station descriptor
- passive discovery where supported
- QR join tokens
- lightweight join page

Exit criteria:

- listener can join without typing an address
- QR join path works even if local discovery fails
- join page works on cheap mobile devices

## Phase 4: Live Delivery

Goal:
Ship the first real listening experience.

Deliverables:

- modern low-latency live path
- compatibility fallback path
- audio profile negotiation
- listener metrics

Exit criteria:

- modern devices can hear low-latency audio
- weaker devices can still hear a fallback stream
- operator sees quality state clearly

## Phase 5: Admin Simplicity

Goal:
Make one-person operation reliable and obvious.

Deliverables:

- local web admin UI
- `OFF AIR` / `LIVE` / `PAUSED` / `DEGRADED` indicators
- source indicator
- privacy-mode indicator
- join tools
- listener counts and transport metrics

Exit criteria:

- one operator can start and stop a station confidently
- one operator can tell when the system is degraded
- one operator can share the station in seconds

## Phase 5.5: Social And Visual Surfaces

Goal:
Add community features and visual feedback without damaging the cheap-device path.

Deliverables:

- basic station chat design
- waveform and level visualizations
- clear fallback behavior for weak devices
- reduced-motion-safe versions of all visual surfaces

Exit criteria:

- chat and visuals never block listening
- weak devices can disable or bypass enhanced visuals
- the operator can still run the station with minimal UI overhead

## Phase 6: Cheap-Device And Accessibility Hardening

Goal:
Make the product work on average hardware and stay accessible.

Deliverables:

- performance budgets for low-end devices
- low-bandwidth fallback tuning
- WCAG 2.2 AA checks
- reduced-motion-safe interactions
- privacy-by-default logging and retention policies

Exit criteria:

- listener page remains usable on low-cost phones
- accessibility regressions are tested
- no-account listener path remains first-class

## Phase 7: Deployment Profiles

Goal:
Support clear operating modes without product confusion.

Deliverables:

- `LAN Radio` preset
- `Private Radio` preset
- `Public Radio` preset
- installable Linux service path

Exit criteria:

- Pi and old-laptop deployment is documented and repeatable
- local-only use does not require third-party cloud
- public mode is explicit about relay/proxy requirements

## Phase 8: Appliance Packaging

Goal:
Turn the station into a near-appliance experience.

Deliverables:

- simple install script
- service manager integration
- bootable image or appliance packaging exploration
- backup and update story

Exit criteria:

- non-expert operator can install and recover the station
- updates are understandable and reversible

## Phase 9: Tooling And CLI

Goal:
Make the system inspectable and scriptable.

Deliverables:

- `stationctl` CLI
- diagnostics commands
- exportable metrics
- source and session inspection commands

Exit criteria:

- operator can inspect state without opening the browser
- administrator can automate common tasks

## Phase 10: Advanced Performance Path

Goal:
Create room for deeper media engineering without bloating v1.

Deliverables:

- Zig experimentation lane for DSP or codec work
- WASM module targets for shared acceleration
- optional enhanced visual tooling
- benchmark harnesses

Exit criteria:

- experiments stay isolated from the simple core
- performance work improves the product without breaking compatibility

## Phase 11: Multi-Node Reliability

Goal:
Expand beyond one local station when the core has proven itself.

Deliverables:

- relay tier evaluation
- federation or multi-station coordination model
- possible Elixir control-plane design

Exit criteria:

- the simple single-station path remains intact
- added reliability does not force complexity onto small operators

## V1 Summary

The first real release should achieve all of this:

- one Go binary
- one local web admin
- one lightweight listener page
- one primary source at a time
- one modern live path
- one compatibility fallback path
- one clear local-first operating model

That is enough to make an ordinary device become a practical radio station.
