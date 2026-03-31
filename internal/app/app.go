package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Koval-Dmitrii/links-shortener/internal/config"
	httpcontroller "github.com/Koval-Dmitrii/links-shortener/internal/controller/http"
	"github.com/Koval-Dmitrii/links-shortener/internal/repository/inmemory"
	"github.com/Koval-Dmitrii/links-shortener/internal/repository/postgres"
	"github.com/Koval-Dmitrii/links-shortener/internal/usecase/link"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	repo, cleanup, err := buildRepository(ctx, cfg, logger)
	if err != nil {
		logger.Fatal("failed to build repository", zap.Error(err))
	}
	defer cleanup()

	generator, err := link.NewRandomGenerator(cfg.CodeLength, cfg.CodeAlphabet)
	if err != nil {
		logger.Fatal("failed to create generator", zap.Error(err))
	}

	service, err := link.NewService(repo, generator, cfg.BaseURL, cfg.CodeLength, cfg.CodeAlphabet)
	if err != nil {
		logger.Fatal("failed to create service", zap.Error(err))
	}

	handler := httpcontroller.NewHandler(service).Routes()

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: time.Duration(cfg.HTTPReadHeaderTimeoutSeconds) * time.Second,
		ReadTimeout:       time.Duration(cfg.HTTPReadTimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(cfg.HTTPWriteTimeoutSeconds) * time.Second,
		IdleTimeout:       time.Duration(cfg.HTTPIdleTimeoutSeconds) * time.Second,
		MaxHeaderBytes:    cfg.HTTPMaxHeaderBytes,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("links-shortener started",
			zap.String("addr", cfg.HTTPAddr),
			zap.String("storage", cfg.Storage),
		)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err = <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return
		}
		logger.Fatal("listen and serve", zap.Error(err))
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Duration(cfg.HTTPShutdownTimeoutSeconds)*time.Second)
		defer shutdownCancel()

		if err = server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed, connections may be terminated forcefully",
				zap.Error(err))
		} else {
			logger.Info("server stopped gracefully")
		}
		return
	}
}

func buildRepository(ctx context.Context, cfg *config.Config, logger *zap.Logger) (link.Repository, func(), error) {
	switch cfg.Storage {
	case config.StorageInMemory:
		return inmemory.NewInMemoryRepository(), func() {}, nil

	case config.StoragePostgres:
		if err := runMigrations(ctx, cfg.PostgresDSN); err != nil {
			return nil, nil, fmt.Errorf("run postgres migrations: %w", err)
		}

		db, err := sql.Open("pgx", cfg.PostgresDSN)
		if err != nil {
			return nil, nil, fmt.Errorf("open postgres: %w", err)
		}
		if err = db.PingContext(ctx); err != nil {
			closeErr := db.Close()
			if closeErr != nil {
				return nil, nil, fmt.Errorf("ping postgres: %w", errors.Join(err, fmt.Errorf("close postgres after ping failure: %w", closeErr)))
			}
			return nil, nil, fmt.Errorf("ping postgres: %w", err)
		}

		repo := postgres.NewPostgresRepository(db)
		return repo, func() {
			if closeErr := db.Close(); closeErr != nil {
				logger.Error("failed to close postgres db", zap.Error(closeErr))
			}
		}, nil

	default:
		return nil, nil, fmt.Errorf("invalid storage mode: %s", cfg.Storage)
	}
}

func runMigrations(ctx context.Context, dsn string) (err error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open postgres for migrations: %w", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close migrations db connection: %w", closeErr))
		}
	}()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping postgres for migrations: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	migrationsDir := filepath.Join(".", "migrations")
	if err := goose.UpContext(ctx, db, migrationsDir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	return nil
}
