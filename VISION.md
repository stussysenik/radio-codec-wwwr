# Vision

## Product

`stationd` is a self-hosted radio runtime that turns ordinary hardware into a live station.

The product goal is simple:

- one person can go live from almost anything
- other people can join from almost anything
- the system stays lightweight, private, accessible, and understandable

This is not a giant streaming platform first. It is a practical radio appliance at the application layer.

The project also has a separate scientific computing lane so protocol and DSP decisions can be verified before they harden into product behavior.

## Core Promise

The promise is:

- if you have a phone, Pi, old laptop, or cheap browser-capable device, you can participate
- if you want local-only operation, you can run it without cloud dependency
- if your device or network is weak, the system should degrade instead of breaking
- if you are operating the station, the controls should be obvious

## Constraints

The project is explicitly constrained by physical and economic reality.

- cheap phones matter more than flagship phones
- weak browsers matter more than perfect demo environments
- inconsistent networks matter more than lab-grade Wi-Fi
- single-operator simplicity matters more than maximal feature count
- accessibility and privacy are product constraints, not polish work

Design target:

- assume low-cost smartphones and ordinary mobile data conditions
- assume limited attention and limited operational knowledge
- assume many users will only ever scan a QR code and listen

## How The System Works

### Station Runtime

A host runs `stationd`.

That host may be:

- Raspberry Pi
- old notebook
- mini PC
- newer phone in a portable session role

`stationd` is responsible for:

- source capture and source normalization
- station discovery and join surfaces
- live session control
- codec/profile negotiation
- listener delivery
- metrics and status indicators
- local web administration

### Listener Path

The listener path must be the lightest path in the system.

The listener should be able to:

1. discover or scan
2. open a web page
3. hear audio

No mandatory account. No mandatory app install. No unnecessary personal data.

### Delivery Tiers

The system should use capability tiers rather than one rigid transport.

- `Tier 0: Compatibility`
  For older or weaker devices.
  Higher latency is acceptable if reach is improved.

- `Tier 1: Live`
  For modern devices that support low-latency transport.
  This is the main real-time experience.

- `Tier 2: Enhanced`
  For richer visuals, analysis, and nicer surfaces on capable devices.
  This tier must never be required for playback.

### Social And Visual Surfaces

Chat, waveforms, meters, and richer visual surfaces can become part of the experience, but they are not allowed to destabilize the core listener path.

Rules:

- audio first
- join first
- accessibility first
- visual features only if they degrade gracefully

## Audio Sources

The source model is where complexity can explode, so v1 keeps it narrow.

### Source Principle

Every source adapter must emit the same normalized audio stream into the station pipeline.

That means the rest of the system does not care whether the sound came from:

- a built-in microphone
- a USB audio interface
- a browser-based broadcaster
- a future native app
- a future relay source

### V1 Source Types

- `mic`
  Local microphone on the station host or connected device.

- `line-in`
  USB audio interface, mixer output, or sound-card input.

- `browser-push`
  A broadcaster page opens on a capable device and sends audio into the station.

### Later Source Types

- `app-push`
  Native app sending audio into the station.

- `relay`
  Re-broadcast another station or remote source.

- `playlist`
  Scheduled fallback content or automation.

### Simplicity Rules

- one primary program source in v1
- source switching is allowed, but no complex studio patch-bay behavior in v1
- source state must always be visible
- source health must be visible before the operator goes live

## Administration

The admin experience is part of the product, not an afterthought.

The operator should not need to understand media engineering to use the station.

### Required Indicators

The system should always expose:

- air state: `OFF AIR`, `LIVE`, `PAUSED`, `DEGRADED`
- privacy mode: `LAN`, `PRIVATE`, `PUBLIC`
- active source
- active profile
- listener count
- bitrate
- packet loss
- latency
- join URL
- QR join surface

### Deployment Modes

- `LAN Radio`
  Local-only, no cloud required.

- `Private Radio`
  Remote invited access over self-hosted private networking.

- `Public Radio`
  Internet-facing operation with explicit relay and proxy requirements.

The default mode should be `LAN Radio`.

## Accessibility

Accessibility is not optional.

The web listener and admin surfaces should target WCAG 2.2 AA and remain usable on small touch devices, keyboard navigation, and assistive technologies.

Practical implications:

- large touch targets
- visible focus states
- semantic controls
- good contrast
- readable typography
- small, resilient layouts
- no animation required to complete core tasks

## Privacy

Privacy-by-default is part of the operating model.

The default station should:

- avoid mandatory accounts
- avoid mandatory third-party analytics
- minimize stored personal data
- minimize retention
- allow local-only operation without external control services

## Reliability

Reliability is not only about uptime. It is also about graceful failure.

The station should:

- reconnect listeners cleanly
- surface degraded state clearly
- prefer fallback over hard failure
- keep services small and inspectable
- start as one main process before splitting into many services

## Scientific Validation

The project needs scientific verification, but that must happen in a separate lane from the runtime.

The system should use:

- `Julia` for DSP prototyping and mathematical analysis
- `MATLAB` for reference verification and numerical cross-checking
- `Python` for orchestration, metrics, experiment pipelines, and optional DSPy/LangChain/LangSmith workflows
- `Common Lisp` for symbolic and protocol-language research

The rule is:

- research validates behavior
- product code implements only what proves useful

## Stack Direction

### Primary Stack

- `Go` for the station runtime
- `TypeScript` for browser surfaces and optional app shells

This is the fastest productive path.

### Long-Term Performance Path

- `Zig` for hot-path DSP or codec work
- `WASM` for portable accelerated modules
- `WebGPU` for optional visual and analysis tooling

### Possible Reliability Expansion

- `Elixir` later for relay orchestration, public control plane, or multi-node supervision

That is a later system layer, not the first station runtime.

## Non-Goals

The first system is not:

- a novel codec research platform
- a social network
- an internet-scale broadcast cloud
- a custom operating system
- a studio-grade digital audio workstation
- a pile of mandatory research-tool dependencies in the production runtime

## Summary

We are building the smallest practical radio system that:

- runs on ordinary hardware
- reaches cheap devices
- stays understandable to one operator
- degrades gracefully
- preserves privacy
- remains accessible

If it cannot be operated simply, joined quickly, and heard on average hardware, it is too heavy.
