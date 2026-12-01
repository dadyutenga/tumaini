package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bms/internal/app"
	"bms/internal/config"
	"bms/internal/platform/clock"
	"bms/internal/platform/monitoring"
)

func main() {
	cfg := config.MustLoad()
	flush, err := monitoring.Init(cfg)
	if err != nil {
		slog.Error("sentry", "err", err)
		os.Exit(1)
	}
	defer flush()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	application, err := app.New(ctx, cfg, clock.System{})
	if err != nil {
		slog.Error("start", "err", err)
		flush()
		os.Exit(1)
	}
	defer application.Close()
	application.StartJobs(ctx)
	go func() {
		if err := application.Fiber.Listen(cfg.HTTPAddr); err != nil {
			slog.Error("listen", "err", err)
			flush()
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_ = application.Fiber.ShutdownWithContext(shutdown)
}
