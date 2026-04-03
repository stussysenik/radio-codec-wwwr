package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/s3nik/radio-codec-wwwr/internal/buildinfo"
	"github.com/s3nik/radio-codec-wwwr/internal/config"
	"github.com/s3nik/radio-codec-wwwr/internal/provenance"
)

func TestStatusEndpoint(t *testing.T) {
	t.Parallel()

	ledger, err := provenance.New(t.TempDir())
	if err != nil {
		t.Fatalf("new ledger: %v", err)
	}

	server, err := New(config.Config{
		BindAddr:      "127.0.0.1:0",
		StationName:   "WWWR",
		PrivacyMode:   "lan",
		SourceKind:    "mic",
		ProvenanceDir: t.TempDir(),
	}, buildinfo.Current(), ledger, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	testServer := httptest.NewServer(server.Handler())
	defer testServer.Close()

	res, err := http.Get(testServer.URL + "/api/v1/status")
	if err != nil {
		t.Fatalf("get status: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var payload map[string]any
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("decode status payload: %v", err)
	}

	if payload["station_name"] != "WWWR" {
		t.Fatalf("expected station name WWWR, got %#v", payload["station_name"])
	}
}
