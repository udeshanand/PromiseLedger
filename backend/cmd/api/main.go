package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
	"github.com/promiseledger/promiseledger/backend/internal/platform"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid application configuration", "error", err)
		os.Exit(2)
	}
	logger := newLogger(cfg.LogLevel)
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		migrationURL := cfg.MigrationDatabaseURL
		if err := validateMigrationTarget(migrationURL, os.Getenv("MIGRATION_EXPECTED_HOST"), os.Getenv("MIGRATION_EXPECTED_PORT"), os.Getenv("MIGRATION_EXPECTED_DATABASE"), os.Getenv("MIGRATION_EXPECTED_USER")); err != nil {
			logger.Error("migration target validation failed", "error", err)
			os.Exit(2)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		pool, err := database.NewPool(ctx, migrationURL)
		if err != nil {
			logger.Error("database migration connection failed", "error", err)
			os.Exit(1)
		}
		defer pool.Close()
		if err := database.RunMigrations(ctx, pool); err != nil {
			logger.Error("database migrations failed", "error", err)
			os.Exit(1)
		}
		logger.Info("database migrations applied")
		return
	}
	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pool, err = database.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("database unavailable; application will remain live but not ready", "error", err)
		} else {
			defer pool.Close()
		}
	}
	if cfg.Environment == "production" {
		if pool == nil {
			os.Exit(1)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := database.VerifyRuntime(ctx, pool)
		cancel()
		if err != nil {
			logger.Error("production database runtime rejected", "error", err)
			os.Exit(1)
		}
	}

	app := platform.NewServer(cfg, pool, logger)
	address := ":" + cfg.Port
	if cfg.PrivateAIEnabled && cfg.Mode == "local" {
		address = "127.0.0.1" + address
	}
	server := &http.Server{Addr: address, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	stop, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()
	serve := make(chan error, 1)
	go func() { serve <- server.ListenAndServe() }()
	logger.Info("API server starting", "port", cfg.Port, "environment", cfg.Environment)
	select {
	case err := <-serve:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("API server stopped unexpectedly")
			os.Exit(1)
		}
	case <-stop.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown deadline reached")
			_ = server.Close()
		}
	}
}

func validateMigrationTarget(raw, host, port, databaseName, user string) error {
	if raw == "" || host == "" || port == "" || databaseName == "" || user == "" {
		return errors.New("MIGRATION_DATABASE_URL and all MIGRATION_EXPECTED_* target fields are required")
	}
	parsed, err := pgxpool.ParseConfig(raw)
	if err != nil {
		return errors.New("invalid MIGRATION_DATABASE_URL")
	}
	expectedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil || expectedPort == 0 {
		return errors.New("invalid MIGRATION_EXPECTED_PORT")
	}
	connection := parsed.ConnConfig
	if !strings.EqualFold(connection.Host, host) || connection.Port != uint16(expectedPort) || connection.Database != databaseName || connection.User != user || len(connection.Fallbacks) != 0 {
		return errors.New("migration target does not match expected host, port, database and user")
	}
	return nil
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
