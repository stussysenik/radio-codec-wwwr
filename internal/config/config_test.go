package config

import "testing"

func TestValidateRejectsUnknownPrivacyMode(t *testing.T) {
	t.Parallel()

	cfg := Config{
		BindAddr:      "127.0.0.1:8080",
		StationName:   "WWWR",
		PrivacyMode:   "moon",
		SourceKind:    "mic",
		ProvenanceDir: "var/provenance",
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected privacy mode validation error")
	}
}

func TestLoadFromEnvUsesDefaults(t *testing.T) {
	t.Setenv("STATIOND_PRIVACY_MODE", "")
	t.Setenv("STATIOND_SOURCE_KIND", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.PrivacyMode != "lan" {
		t.Fatalf("expected default privacy mode lan, got %q", cfg.PrivacyMode)
	}

	if cfg.SourceKind != "mic" {
		t.Fatalf("expected default source kind mic, got %q", cfg.SourceKind)
	}
}
