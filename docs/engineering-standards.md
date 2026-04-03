# Engineering Standards

## Core Principles

- Keep modules small and single-purpose.
- Prefer explicit state and inspectable artifacts over hidden magic.
- Keep `stationd` lean.
- Keep research tooling outside the runtime core unless it proves direct product value.
- Add the smallest test that proves the behavior that matters.
- Land evidence, not vibes.

## Change Checklist

1. Is the boundary between product and research still clear?
2. Is the failure mode explicit?
3. Is the behavior replayable from logs, artifacts, or fixtures?
4. Is there at least one focused test?
5. Is there at least one concrete smoke command?
6. Did the change update docs if the surface changed?

## Quality Gates

- `./scripts/validate-repo.sh`
- `./scripts/qa.sh`
- `./scripts/qa.sh core`
- `./scripts/qa.sh research`

