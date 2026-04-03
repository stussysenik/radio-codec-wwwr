## Context

This repository is starting from zero, so the first useful deliverable is a stable protocol definition rather than premature application code. The product idea is ambitious, but the first version has to be narrow enough to validate on real phones: one broadcaster device, a small set of nearby listeners, local-first joining, and audio quality that feels closer to "broadcast" than "voice chat."

The project name says "codec," but the first engineering constraint is more practical: interoperability matters more than inventing a new compression scheme. A minimal system needs a transport, a discovery model, a session handshake, and a codec profile registry before it needs new DSP research.

## Goals / Non-Goals

**Goals:**
- Define an open, implementation-agnostic protocol surface for nearby live audio broadcast.
- Make joining a live session fast enough to feel closer to AirDrop than to entering a meeting code.
- Preserve high audio quality as the default baseline, not an afterthought.
- Keep the first milestone small enough to prototype on phones without inventing new infrastructure.
- Leave room for later DSP experimentation without making that a dependency for the first runtime.
- Make self-hosting straightforward enough that a Raspberry Pi, old notebook, or mini PC can become a station with minimal administration.
- Keep the listener path viable on low-cost smartphones and ordinary network conditions.
- Treat accessibility and data minimization as core product constraints, not post-launch cleanup.

**Non-Goals:**
- Inventing a novel audio compression algorithm in the first milestone
- Solving internet-scale broadcast, federation, or global discovery
- Replacing FM, Bluetooth LE Audio, or carrier-level radio stacks
- Guaranteeing lossless audio for all listeners and all network conditions
- Embedding Julia or MATLAB into the production app runtime
- Building a custom operating system or modifying BIOS / firmware
- Requiring a native install, paid plan, or user account before someone can listen

## Decisions

### 1. Treat the first milestone as an open protocol plus codec profiles, not as a brand-new codec

The system will define a transport-agnostic session model and a small codec profile registry. The mandatory interoperable profile will be Opus at 48 kHz with stereo support and a high-bitrate operating window suitable for music and live program audio.

Why this over inventing a new codec:
- Opus is open, mature, widely available, and designed for low-latency audio.
- A custom codec would delay the project before we learn whether discovery and session UX are even correct.
- Quality problems can be measured now, then used to justify later DSP work.

Alternatives considered:
- LC3: efficient, but less universally available outside Bluetooth-oriented stacks.
- AAC-LD or AAC-ELD: viable technically, but not fully open and less attractive for a universal open spec.
- Lossless-only transport: attractive for lab demos, but too expensive for a phone-first MVP.

### 2. Use local-first discovery with passive announcement plus QR fallback

The broadcaster will expose an ephemeral station descriptor over the local environment and also generate a short-lived QR join payload. Passive discovery is the low-friction path; QR is the hard fallback when local permissions, subnet isolation, or platform restrictions block discovery.

Why this approach:
- AirDrop-like feel comes from fast nearby presence, not from a manual address form.
- QR fallback keeps the join path working even when local discovery is constrained.
- The spec stays open because the join payload can be implemented by any client.

Alternatives considered:
- QR-only: too much friction to qualify as nearby broadcast.
- BLE-only discovery: attractive for proximity, but operationally messy across platforms and permission models.
- Global cloud directory: useful later, but not aligned with local-first minimality.

### 3. Use WebRTC as the initial media transport

The first reference implementation should use WebRTC for the media plane and a small local signaling layer for session setup. This keeps encryption, jitter handling, packet loss recovery, and device support inside a proven runtime.

Why this over custom RTP or QUIC on day one:
- WebRTC is already tuned for real-time audio on mobile devices.
- Opus support is effectively built in.
- It reduces the amount of transport engineering needed before first audio works.

Alternatives considered:
- RTP multicast on local Wi-Fi: elegant for "radio," but poorly supported across phones and hostile network environments.
- Raw QUIC datagrams: promising for later versions, but a larger implementation burden for the first slice.
- WebSockets with chunked audio: too fragile for low-latency continuous audio.

### 4. Constrain the first implementation to small-room fan-out

The broadcaster device will be treated as the station and the source of truth for session control, but the initial target is a small listener set rather than large-scale broadcast. This accepts per-listener transport cost in exchange for a faster prototype.

Why this constraint exists:
- Phone uplink, CPU, and battery budgets make "infinite listeners" unrealistic for an MVP.
- A small-room target is sufficient to validate the product concept.
- If the model works, later versions can replace fan-out with an SFU or relay tier without rewriting the spec.

Alternatives considered:
- Building relay infrastructure immediately: more scalable, but adds operational weight before the local product is proven.
- Enforcing single-listener only: simpler, but too narrow to feel like a station.

### 5. Keep Julia and MATLAB in an offline evaluation lane

Julia DSP packages or MATLAB can be valuable for reference filters, resampler experiments, perceptual analysis, and conformance fixtures. They will not be required to run the broadcaster or listener application.

Why this boundary matters:
- Runtime portability is easier if production paths stay in mainstream mobile and systems languages.
- Research tooling changes faster than production runtime contracts.
- Objective evaluation can happen in parallel without freezing the product architecture.

Alternatives considered:
- Embedding DSP research tooling into the runtime: too heavy and unnecessary for the first milestone.
- Ignoring offline analysis entirely: faster initially, but weaker when quality questions appear.

### 6. Use Go for the station core and TypeScript only at the edges

The project will center on a single Go station process, tentatively named `stationd`, that owns discovery, signaling, session control, metrics, and the initial WebRTC integration. Listener-facing and admin-facing web surfaces can be static assets served by the Go process. If a dedicated mobile app is needed, it should be built as a separate TypeScript application with the same protocol contract.

Why this over Zig, Redwood, or a TypeScript-first backend:
- Go produces portable binaries that fit the "old laptop becomes a station" and "Pi becomes a station" model.
- Pion gives the project a credible pure-Go WebRTC path.
- A single binary is administratively simpler than shipping Node runtimes to every host.
- TypeScript remains useful for web UI and optional mobile clients without taking over the runtime core.

Alternatives considered:
- Zig core: attractive for binary size and systems work, but slower for the first end-to-end prototype.
- Redwood or other full-stack web frameworks: useful for websites and dashboards, but not the right center for a local-first radio appliance.
- TypeScript everywhere: faster for web UI, but weaker for headless deploys on mixed hardware.

### 7. Make listener access web-first and broadcaster access app-capable

Listeners should be able to join from a browser first, because "scan and listen" is the fastest adoption path. Broadcasting and administration can start with a responsive local web UI but should preserve a path to a dedicated phone app for better foreground-session handling and device integration.

Why this split is pragmatic:
- Browser listeners avoid installation friction.
- A local web admin UI can be embedded into the station binary and served from the same process.
- A future broadcaster app can reuse the same protocol while improving microphone and session ergonomics on phones.

Alternatives considered:
- Native app for every listener: too much distribution friction for the first release.
- Browser-only broadcaster forever: acceptable for demos, but fragile for long-running phone sessions.

### 8. Define three deployment profiles: LAN, private overlay, and public internet

The administration model will support three clear operating modes:

- `LAN Radio`: station is visible only on the local network and requires no external control plane.
- `Private Radio`: station is reachable over a private self-hosted overlay for remote invited listeners.
- `Public Radio`: station is internet-facing with self-hosted reverse proxy and relay infrastructure.

The default profile is `LAN Radio`. `Private Radio` is the privacy-preserving remote mode. `Public Radio` is an explicit opt-in because it adds operational and abuse-handling burden.

Why this model exists:
- Administrators need a crisp mental model for privacy and exposure.
- Local-only operation should work without third-party dependencies.
- Remote private operation should not force a public cloud media path.

Alternatives considered:
- One "universal" mode: too ambiguous operationally.
- Public-by-default mode: wrong for privacy-focused self-hosting.

### 9. Design for low-cost hardware and weak networks first

The project should assume many listeners are on older Android phones, lower-memory browsers, and inconsistent connectivity. High-quality Opus remains the baseline on healthy links, but the system must also define a lower-bandwidth compatibility profile and a light web surface that does not depend on heavy frontend stacks at runtime.

Why this matters:
- Reach is determined more by device and network tolerance than by peak quality.
- A listener path that requires a flagship phone is not a universal radio product.
- A lightweight web surface reduces app-store and storage friction.

Alternatives considered:
- Premium-device-first launch: easier to polish, but misaligned with the stated accessibility goal.
- Always-low-bitrate strategy: more inclusive, but sacrifices the project's broadcast-quality ambition.

### 10. Make privacy-by-default an administrative property

The system should not require listener accounts, behavioral analytics, or long-lived personal data for core operation. Inference from GDPR guidance: the safest default is to collect the least personal data necessary for the session and keep retention short and explicit.

Why this approach:
- Privacy expectations are part of the product promise.
- Lower data collection reduces operational and compliance burden.
- A no-account listener path is materially better for adoption.

Alternatives considered:
- Mandatory account model: easier for social features, but wrong for friction and privacy.
- Analytics-first product instrumentation: useful commercially, but conflicts with data minimization.

### 11. Use WCAG 2.2 AA as the web accessibility target

The listener and administration web surfaces should target WCAG 2.2 AA. This includes touch-target sizing, focus visibility, accessible authentication patterns where relevant, and strong support for small screens and alternative input modes.

Why this target:
- W3C recommends WCAG 2.2 for current accessibility work.
- The same standard covers web content on mobile devices as well as desktop browsers.
- A browser-first listener path only works if it is actually operable on the devices people have.

Alternatives considered:
- Accessibility review later: faster initially, but costly to retrofit.
- Native-only accessibility investment: leaves the web join path weaker than the product requires.

## Risks / Trade-offs

- [WebRTC fan-out from a phone can saturate CPU or uplink] -> Start with a small listener target and document scalability limits explicitly.
- [Local discovery can fail due to permissions or network isolation] -> Require QR fallback with expiring join payloads.
- [Opus is high quality but not lossless] -> Define an optional PCM diagnostic profile for trusted local environments.
- [Mobile platforms impose background networking and microphone restrictions] -> Design the first broadcaster flow around active foreground sessions.
- [The word "universal" can inflate scope] -> Keep the first spec local-first and interoperability-focused, not feature-complete.
- [A public WebRTC deployment needs relays and abuse controls] -> Make public mode optional and separate it from the private default deployment story.
- [Self-hosting can become operationally messy if every role is a different service] -> Start with a single Go station binary that embeds its web surfaces.
- [Low-end devices may fail under heavy frontend bundles] -> Keep the web surfaces plain and performance-budgeted from the start.
- [Accessibility can regress silently during rapid iteration] -> Add automated checks and manual test passes against the web surfaces.
- [Privacy drift can appear through logs and analytics] -> Make telemetry opt-in and define strict defaults for minimization and retention.

## Migration Plan

This is a greenfield change, so there is no production migration path yet. The first implementation should preserve clear seams between discovery, control, and media so later transport changes do not invalidate the public spec surface.

## Open Questions

- Is web listener support required in the first prototype, or can the first slice be native-app to native-app only?
- Should the first broadcaster support microphone-only capture, or also line-in / system audio on supported devices?
- What listener-count target is realistic for the first reference implementation on current phones?
- Do we want a QUIC-based experimental path in parallel with WebRTC once the baseline works?
- Should `Private Radio` use a headscale-compatible overlay first, or should private remote access wait until after LAN mode is complete?
- What exact low-bandwidth target should define the compatibility profile for weak-network listeners?
