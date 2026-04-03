async function loadJSON(path) {
  const response = await fetch(path, {
    headers: { Accept: "application/json" },
  });

  if (!response.ok) {
    throw new Error(`Request failed for ${path}: ${response.status}`);
  }

  return response.json();
}

function updateText(id, value) {
  const node = document.getElementById(id);
  if (node) {
    node.textContent = String(value);
  }
}

function updateStatus(status) {
  updateText("air-state", status.air_state);
  updateText("station-name", status.station_name);
  updateText("privacy-mode", status.privacy_mode);
  updateText("active-source", status.active_source);
  updateText("quality-profile", status.quality_profile);
  updateText("listener-count", status.listener_count);
  updateText("provenance-path", status.provenance_path);
}

async function boot() {
  try {
    const [status, about] = await Promise.all([
      loadJSON("/api/v1/status"),
      loadJSON("/api/v1/about"),
    ]);

    updateStatus(status);

    const aboutNode = document.getElementById("about-json");
    if (aboutNode) {
      aboutNode.textContent = JSON.stringify(about, null, 2);
    }
  } catch (error) {
    updateText("air-state", "DEGRADED");
    updateText("station-name", "Status unavailable");
    const aboutNode = document.getElementById("about-json");
    if (aboutNode) {
      aboutNode.textContent = String(error);
    }
  }
}

boot();

