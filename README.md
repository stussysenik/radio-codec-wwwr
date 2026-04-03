# radio-codec-wwwr

Spec-first exploration of an open "phone becomes the radio" system.

## Table Of Contents

- [What We Are Building](#what-we-are-building)
- [Core Constraints](#core-constraints)
- [How It Works](#how-it-works)
- [Audio Sources](#audio-sources)
- [Operational Simplicity](#operational-simplicity)
- [Deployment Profiles](#deployment-profiles)
- [Host Targets](#host-targets)
- [Stack Direction](#stack-direction)
- [Project Docs](#project-docs)
- [Provenance](#provenance)
- [Research Lane](#research-lane)
- [OpenSpec Change](#openspec-change)

## What We Are Building

We are building a self-hosted radio station runtime called `stationd`.

Any ordinary device should be able to become a station:

- Raspberry Pi
- old laptop
- mini PC
- newer phone for portable sessions

Listeners should be able to join instantly:

- local discovery when available
- QR code when discovery is not available
- browser first, no mandatory account, no mandatory install

The product is not a new codec first. It is a minimal, fault-tolerant, accessible radio system with open transport and codec profiles.

## Core Constraints

- It must run on cheap hardware and weak networks.
- It must degrade gracefully instead of failing hard.
- It must work local-first without mandatory cloud services.
- It must keep the listener path accessible on low-end phones.
- It must keep the web surfaces accessible and lightweight.
- It must minimize accounts, analytics, and stored personal data.
- It must stay simple enough to operate by one person.

## How It Works

1. A host runs `stationd`.
2. The operator selects an audio source and goes live.
3. The station advertises locally and generates a QR join surface.
4. Listeners open a tiny web page.
5. The system chooses the best stream the device can handle:
   `WebRTC + Opus` for modern low-latency playback, fallback streaming for older or weaker devices.
6. The operator sees clear status indicators for live state, quality, privacy mode, and listener count.

## Audio Sources

The source model stays intentionally simple.

Every input is normalized into one shared audio pipeline, so the station can treat very different capture methods as the same kind of program source.

Planned source types:

- `mic`: built-in microphone on phone, laptop, or Pi-attached device
- `line-in`: USB audio interface, mixer output, sound card input
- `browser-push`: broadcaster opens a web UI and pushes audio into the station
- `app-push`: a future native app sends audio to the station
- `relay`: a future mode that re-broadcasts another station or remote source

Simplicity rules:

- one primary live source in v1
- no mandatory multi-bus studio mixer in v1
- optional source switching, not complex live routing
- one shared level/health model for all sources

## Operational Simplicity

The admin story should stay brutally small:

- one main binary: `stationd`
- one optional CLI later: `stationctl`
- one local web admin surface
- one config file or web-based setup flow

The operator should always see:

- `OFF AIR`, `LIVE`, `PAUSED`, or `DEGRADED`
- `LAN`, `PRIVATE`, or `PUBLIC`
- active source
- selected audio profile
- listener count
- latency, packet loss, and bitrate
- join URL and QR code

## Deployment Profiles

- `LAN Radio`: no cloud dependency, station advertises locally, listeners join by discovery or QR
- `Private Radio`: self-hosted private overlay for invited remote listeners
- `Public Radio`: optional internet-facing mode with self-hosted reverse proxy and relay infrastructure

## Host Targets

- Raspberry Pi or small ARM box for an always-on dedicated station
- old laptop or mini PC for stronger uplink and easier peripherals
- newer phone as broadcaster/controller for portable sessions
- low-end Android phones as first-class listener devices

Do not treat BIOS or firmware as the product boundary. The right abstraction is an installable service first, then a bootable appliance image if that becomes useful later.

## Stack Direction

- `Go`: core runtime, discovery, signaling, admin API, embedded web UI, streaming control
- `TypeScript`: thin browser UI and optional app surfaces
- `Zig`: future hot-path DSP or codec experiments
- `WASM`: optional shared acceleration or analysis modules
- `WebGPU`: optional enhancement for visuals and tooling, never a playback requirement
- `Elixir`: possible future control-plane or relay orchestration layer, not the first runtime core

## Project Docs

- [VISION.md](/Users/s3nik/Desktop/radio-codec-wwwr/VISION.md)
- [ROADMAP.md](/Users/s3nik/Desktop/radio-codec-wwwr/ROADMAP.md)
- [RESEARCH.md](/Users/s3nik/Desktop/radio-codec-wwwr/RESEARCH.md)
- [PROVENANCE.md](/Users/s3nik/Desktop/radio-codec-wwwr/PROVENANCE.md)
- [progress.md](/Users/s3nik/Desktop/radio-codec-wwwr/progress.md)

## Provenance

The first implementation slice already has two evidence paths:

- product runtime events go to `var/provenance/events.jsonl`
- research runs go to `research/python/.runs/`

The product rule is:

- `stationd` stays small
- research tooling can be deep
- evidence should be inspectable later

## Research Lane

The project now has an explicit scientific validation lane alongside the product lane.

- `research/julia/`: DSP references, filter experiments, resampling validation, quality analysis
- `research/matlab/`: reference models, numerical cross-checking, lab-grade signal validation
- `research/python/`: experiment orchestration, metrics, datasets, and explicit DSPy/LangChain/LangSmith workflows
- `research/lisp/`: symbolic protocol reasoning, language/design experiments, and formal idea work

The rule is simple:

- research proves quality, protocol behavior, and measurements
- `stationd` stays small and production-oriented

## OpenSpec Change

This repo uses the OpenSpec workflow. The active change is:

- `openspec/changes/phone-as-radio-broadcast/`

That change currently defines:

- `station-discovery`
- `live-audio-broadcast`
- `audio-profile-negotiation`
- `station-administration`
- `inclusive-access`
