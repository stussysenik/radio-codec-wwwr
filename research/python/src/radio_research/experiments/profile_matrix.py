from __future__ import annotations

import argparse
import json

import dspy
import langchain  # noqa: F401
import langsmith

from radio_research.config import load_settings
from radio_research.provenance import create_run, write_manifest
from radio_research.tracing import configure_langsmith


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Create a provenance-tracked baseline profile-matrix research run."
    )
    parser.add_argument(
        "--notes",
        default="Initial profile matrix scaffold",
        help="Human note recorded in the run manifest.",
    )
    return parser


def main() -> None:
    parser = build_parser()
    args = parser.parse_args()

    settings = load_settings()
    trace_env = configure_langsmith(settings)

    run, run_dir = create_run(settings, "profile-matrix", notes=args.notes)
    run.parameters = {
        "langsmith_env": trace_env,
        "dspy_version": getattr(dspy, "__version__", "unknown"),
        "langsmith_version": getattr(langsmith, "__version__", "unknown"),
    }

    manifest_path = write_manifest(run_dir, run)
    print(
        json.dumps(
            {
                "run_id": run.run_id,
                "run_dir": str(run_dir),
                "manifest": str(manifest_path),
            },
            indent=2,
        )
    )


if __name__ == "__main__":
    main()

