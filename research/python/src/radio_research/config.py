from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
import os

from dotenv import load_dotenv


PROJECT_ROOT = Path(__file__).resolve().parents[2]
REPO_ROOT = PROJECT_ROOT.parents[1]


@dataclass(frozen=True)
class Settings:
    project_root: Path
    repo_root: Path
    runs_dir: Path
    assets_dir: Path
    langsmith_project: str
    langsmith_tracing: bool


def load_settings() -> Settings:
    load_dotenv(PROJECT_ROOT / ".env")

    return Settings(
        project_root=PROJECT_ROOT,
        repo_root=REPO_ROOT,
        runs_dir=PROJECT_ROOT / ".runs",
        assets_dir=REPO_ROOT / "research" / "assets",
        langsmith_project=os.getenv("LANGSMITH_PROJECT", "radio-codec-wwwr"),
        langsmith_tracing=os.getenv("LANGSMITH_TRACING", "false").lower() == "true",
    )

