# Provenance

## Purpose

This project should produce inspectable evidence, not just intention.

Provenance means:

- build state is identifiable
- runtime events are recorded locally
- research experiments leave reproducible artifacts
- meaningful changes leave a short progress ledger entry

## Product Provenance

`stationd` should keep a local event ledger under:

- `var/provenance/events.jsonl`

That ledger is for:

- startup
- shutdown
- failure markers
- future session and source events

It is intentionally simple and local-first.

## Research Provenance

The research lane should record:

- experiment name
- run timestamp
- toolchain used
- parameters
- produced artifacts

The first home for that work is:

- `research/python/.runs/`

## Change Evidence Rules

Every meaningful slice should try to land:

1. one focused automated test
2. one concrete smoke command
3. one docs update if the operator or research surface changes
4. one `progress.md` entry with UTC timestamp and evidence

## Current Evidence Surfaces

- `progress.md`
- `var/provenance/events.jsonl`
- `research/python/.runs/`
- OpenSpec artifacts under `openspec/`

