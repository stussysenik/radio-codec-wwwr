package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/s3nik/radio-codec-wwwr/internal/buildinfo"
	"github.com/s3nik/radio-codec-wwwr/internal/config"
	"github.com/s3nik/radio-codec-wwwr/internal/provenance"
	"github.com/s3nik/radio-codec-wwwr/internal/web"
)

type App struct {
	build       buildinfo.Info
	config      config.Config
	logger      *slog.Logger
	ledger      *provenance.Ledger
	web         *web.Server
	shutdownTTL time.Duration
}

func New(cfg config.Config, logger *slog.Logger, build buildinfo.Info) (*App, error) {
	ledger, err := provenance.New(cfg.ProvenanceDir)
	if err != nil {
		return nil, fmt.Errorf("create provenance ledger: %w", err)
	}

	server, err := web.New(cfg, build, ledger, logger)
	if err != nil {
		return nil, fmt.Errorf("create web server: %w", err)
	}

	return &App{
		build:       build,
		config:      cfg,
		logger:      logger,
		ledger:      ledger,
		web:         server,
		shutdownTTL: 5 * time.Second,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	_ = a.ledger.Append(provenance.Event{
		Kind: "station.start",
		Data: map[string]any{
			"station_name": a.config.StationName,
			"privacy_mode": a.config.PrivacyMode,
			"bind_addr":    a.config.BindAddr,
			"build":        a.build,
		},
	})

	a.logger.Info(
		"stationd starting",
		"station_name", a.config.StationName,
		"privacy_mode", a.config.PrivacyMode,
		"bind_addr", a.config.BindAddr,
		"version", a.build.Version,
	)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- a.web.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		_ = a.ledger.Append(provenance.Event{
			Kind: "station.crash",
			Data: map[string]any{"error": err.Error()},
		})
		return err
	case <-ctx.Done():
		_ = a.ledger.Append(provenance.Event{
			Kind: "station.stop_requested",
			Data: map[string]any{"reason": ctx.Err().Error()},
		})

		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTTL)
		defer cancel()

		if err := a.web.Shutdown(shutdownCtx); err != nil {
			_ = a.ledger.Append(provenance.Event{
				Kind: "station.shutdown_error",
				Data: map[string]any{"error": err.Error()},
			})
			return err
		}

		_ = a.ledger.Append(provenance.Event{Kind: "station.stop_complete"})
		return nil
	}
}
