from __future__ import annotations

import os

from radio_research.config import Settings


def configure_langsmith(settings: Settings) -> dict[str, str]:
    env_updates = {
        "LANGSMITH_PROJECT": settings.langsmith_project,
        "LANGSMITH_TRACING": "true" if settings.langsmith_tracing else "false",
    }

    for key, value in env_updates.items():
        os.environ[key] = value

    return env_updates

