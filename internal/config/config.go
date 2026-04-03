package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	BindAddr      string
	StationName   string
	PrivacyMode   string
	SourceKind    string
	ProvenanceDir string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		BindAddr:      getenv("STATIOND_BIND_ADDR", "127.0.0.1:8080"),
		StationName:   getenv("STATIOND_NAME", "Radio Codec WWWR"),
		PrivacyMode:   strings.ToLower(getenv("STATIOND_PRIVACY_MODE", "lan")),
		SourceKind:    strings.ToLower(getenv("STATIOND_SOURCE_KIND", "mic")),
		ProvenanceDir: getenv("STATIOND_PROVENANCE_DIR", filepath.Join("var", "provenance")),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	switch c.PrivacyMode {
	case "lan", "private", "public":
	default:
		return fmt.Errorf("unsupported privacy mode %q", c.PrivacyMode)
	}

	switch c.SourceKind {
	case "mic", "line-in", "browser-push", "app-push", "relay":
	default:
		return fmt.Errorf("unsupported source kind %q", c.SourceKind)
	}

	if strings.TrimSpace(c.BindAddr) == "" {
		return fmt.Errorf("bind address must not be empty")
	}

	if strings.TrimSpace(c.StationName) == "" {
		return fmt.Errorf("station name must not be empty")
	}

	return nil
}

func getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}

	return fallback
}
