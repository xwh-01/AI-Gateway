package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"ai-gateway-lab/internal/config"
	"ai-gateway-lab/internal/jobs"
)

func main() {
	cfg, err := config.LoadJobService()
	if err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("load config failed", slog.Any("error", err))
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           jobs.NewRouter(logger, cfg.Server.RequestTimeout, cfg.App.Version),
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
	}

	logger.Info("job-service starting",
		slog.String("addr", server.Addr),
		slog.String("env", cfg.App.Env),
		slog.String("version", cfg.App.Version),
		slog.Duration("request_timeout", cfg.Server.RequestTimeout),
		slog.Duration("shutdown_timeout", cfg.Server.ShutdownTimeout),
	)

	serverErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(shutdownSignal)

	select {
	case err := <-serverErr:
		if err != nil {
			logger.Error("job-service stopped unexpectedly", slog.Any("error", err))
			os.Exit(1)
		}
	case sig := <-shutdownSignal:
		logger.Info("shutdown signal received", slog.String("signal", sig.String()))
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("job-service stopped")
}
