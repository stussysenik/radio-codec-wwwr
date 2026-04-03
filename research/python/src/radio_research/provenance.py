from __future__ import annotations

from dataclasses import asdict, dataclass, field
from datetime import UTC, datetime
from pathlib import Path
import json
import re

from radio_research.config import Settings


def _slug(value: str) -> str:
    value = value.strip().lower()
    value = re.sub(r"[^a-z0-9]+", "-", value)
    return value.strip("-") or "run"


@dataclass
class ResearchRun:
    run_id: str
    created_at: str
    experiment: str
    tools: list[str]
    notes: str = ""
    parameters: dict[str, object] = field(default_factory=dict)
    artifacts: list[str] = field(default_factory=list)


def create_run(settings: Settings, experiment: str, *, notes: str = "") -> tuple[ResearchRun, Path]:
    timestamp = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ")
    run_id = f"{timestamp}-{_slug(experiment)}"
    run_dir = settings.runs_dir / run_id
    run_dir.mkdir(parents=True, exist_ok=True)

    run = ResearchRun(
        run_id=run_id,
        created_at=datetime.now(UTC).isoformat(),
        experiment=experiment,
        tools=["dspy", "langchain", "langsmith", "numpy", "scipy"],
        notes=notes,
    )

    return run, run_dir


def write_manifest(run_dir: Path, run: ResearchRun) -> Path:
    manifest_path = run_dir / "manifest.json"
    manifest_path.write_text(json.dumps(asdict(run), indent=2) + "\n", encoding="utf-8")
    return manifest_path

