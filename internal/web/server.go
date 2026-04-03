package web

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/s3nik/radio-codec-wwwr/internal/buildinfo"
	"github.com/s3nik/radio-codec-wwwr/internal/config"
	"github.com/s3nik/radio-codec-wwwr/internal/provenance"
)

//go:embed static/*
var staticFS embed.FS

type Server struct {
	build   buildinfo.Info
	config  config.Config
	http    *http.Server
	logger  *slog.Logger
	ledger  *provenance.Ledger
	started time.Time
	handler http.Handler
}

func New(cfg config.Config, build buildinfo.Info, ledger *provenance.Ledger, logger *slog.Logger) (*Server, error) {
	staticFiles, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, fmt.Errorf("prepare embedded assets: %w", err)
	}

	server := &Server{
		build:   build,
		config:  cfg,
		logger:  logger,
		ledger:  ledger,
		started: time.Now().UTC(),
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	mux.HandleFunc("/api/v1/status", server.handleStatus)
	mux.HandleFunc("/api/v1/about", server.handleAbout)
	mux.HandleFunc("/admin", server.handleAdmin)
	mux.HandleFunc("/", server.handleIndex)

	server.handler = loggingMiddleware(logger, mux)
	server.http = &http.Server{
		Addr:    cfg.BindAddr,
		Handler: server.handler,
	}

	return server, nil
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) ListenAndServe() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	s.serveHTML(w, "index.html")
}

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/admin" {
		http.NotFound(w, r)
		return
	}

	s.serveHTML(w, "admin.html")
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]any{
		"station_name":                    s.config.StationName,
		"air_state":                       "OFF_AIR",
		"privacy_mode":                    strings.ToUpper(s.config.PrivacyMode),
		"active_source":                   s.config.SourceKind,
		"quality_profile":                 "compatibility_pending",
		"listener_count":                  0,
		"latency_ms":                      0,
		"packet_loss_percent":             0,
		"bitrate_kbps":                    0,
		"join_without_account":            true,
		"supports_modern_live":            true,
		"supports_compatibility_fallback": true,
		"delivery_tiers":                  []string{"compatibility", "live", "enhanced"},
		"provenance_path":                 s.ledger.Path(),
		"started_at":                      s.started,
	})
}

func (s *Server) handleAbout(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]any{
		"build":           s.build,
		"station_name":    s.config.StationName,
		"bind_addr":       s.config.BindAddr,
		"privacy_mode":    s.config.PrivacyMode,
		"provenance_path": s.ledger.Path(),
	})
}

func (s *Server) serveHTML(w http.ResponseWriter, name string) {
	data, err := staticFS.ReadFile("static/" + name)
	if err != nil {
		http.Error(w, "asset missing", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("http request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
