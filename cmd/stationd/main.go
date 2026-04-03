package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/s3nik/radio-codec-wwwr/internal/app"
	"github.com/s3nik/radio-codec-wwwr/internal/buildinfo"
	"github.com/s3nik/radio-codec-wwwr/internal/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runtime, err := app.New(cfg, logger, buildinfo.Current())
	if err != nil {
		logger.Error("failed to create station runtime", "error", err)
		os.Exit(1)
	}

	if err := runtime.Run(ctx); err != nil {
		logger.Error("stationd exited with error", "error", err)
		os.Exit(1)
	}
}
