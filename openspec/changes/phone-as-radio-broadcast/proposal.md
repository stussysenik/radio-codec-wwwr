## Why

Existing live audio tools are either cloud-first, closed, or optimized for meetings instead of "one phone becomes the station." This change creates the minimum open spec for a local-first live audio system that nearby people can join quickly while preserving high bitrate audio as the default operating mode.

## What Changes

- Define an open station discovery model so a broadcaster phone can announce a live session to nearby listeners.
- Define a live broadcast session model for one-to-many low-latency audio.
- Define a minimal audio profile negotiation layer with one mandatory interoperable profile and optional higher-fidelity diagnostic modes.
- Define a station administration surface and deployment model so people can run their own private or public radio node on common hardware.
- Define inclusive access constraints so listeners can join on low-cost devices, weak networks, and accessible web surfaces without unnecessary data collection.
- Limit the first milestone to local-first sessions and small-room fan-out so the project stays implementable.
- Keep Julia and MATLAB outside the runtime path and reserve them for offline analysis, tuning, and conformance evaluation.

## Capabilities

### New Capabilities
- `station-discovery`: Advertise a local station, expose join metadata, and provide a QR fallback when passive discovery is unavailable.
- `live-audio-broadcast`: Start, maintain, and terminate a one-to-many live audio session from a broadcaster phone to nearby listeners.
- `audio-profile-negotiation`: Agree on a shared audio profile, bitrate envelope, and compatibility fallback before media begins.
- `station-administration`: Configure station identity, privacy mode, deployment profile, and listener-facing join surfaces from a minimal admin interface.
- `inclusive-access`: Keep listener and admin flows usable on low-end devices and low-bandwidth networks while following accessibility and data-minimization defaults.

### Modified Capabilities

None.

## Impact

- A new local networking and session discovery layer
- A signaling and admission flow for listeners
- A real-time audio transport stack, initially expected to use WebRTC
- Shared codec/profile definitions and conformance fixtures
- A local or self-hosted administration layer for running a station on phones, Raspberry Pi devices, and older computers
- Accessible web surfaces and low-bandwidth fallback behavior for listeners
- Optional offline DSP evaluation tools in Julia or MATLAB for quality measurement
