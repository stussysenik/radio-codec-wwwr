# AGENTS

## Purpose

This file is the repo-level operating contract for `radio-codec-wwwr`.

The project has two lanes:

- `product lane`: the smallest practical self-hosted radio system
- `research lane`: scientific validation, modeling, and experimentation

## Canonical Boundaries

1. `stationd` stays small and production-oriented.
2. Research tooling can be deep, but it does not become a mandatory runtime dependency of `stationd`.
3. Go is the station runtime center.
4. TypeScript stays at the UI edges.
5. Zig, WASM, and WebGPU remain optional acceleration or enhancement layers.
6. OMX is an execution and planning layer, not a shipped product dependency.

## Definition Of Done

Every meaningful slice should try to land:

1. one focused automated test
2. one real smoke command
3. one explicit failure-mode check where practical
4. one docs update when the operator or research surface changes
5. one `progress.md` entry with UTC timestamp and evidence

## Demoable Station Standard

Near-term progress should be measured against a simple bar:

- one operator can start `stationd`
- one listener can reach the web surface
- status and provenance are inspectable
- compatibility behavior is explicit
- operator confusion is bounded by a small, clear UI

## Evidence Rules

- Keep runtime events inspectable in `var/provenance/events.jsonl`.
- Keep research runs inspectable in `research/python/.runs/`.
- Keep loop logs under `.omx/logs/`.
- Use `scripts/qa.sh` as the canonical top-level validation dispatcher.

