package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	httpapp "github.com/YagorX/ozon-tech/internal/app/http"
	"github.com/YagorX/ozon-tech/internal/config"
	"github.com/YagorX/ozon-tech/internal/observability"
	shortener "github.com/YagorX/ozon-tech/internal/service"
	httpv1 "github.com/YagorX/ozon-tech/internal/transport/http/v1"
)

type App struct {
	logger *slog.Logger

	HTTPServer *httpapp.App
	db         *sql.DB

	errCh chan error
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, errors.New("config is nil")
	}

	runtimeLogger := observability.NewLogger(observability.LoggerOptions{
		Service: cfg.ServiceName,
		Env:     cfg.Env,
		Version: cfg.Version,
		Level:   cfg.LogLevel,
	})

	storage, db, readinessChecker, err := buildRepository(ctx, cfg, runtimeLogger.Logger)
	if err != nil {
		return nil, err
	}

	linkService, err := shortener.New(storage, cfg.HTTP.BaseURL)
	if err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, fmt.Errorf("create link service: %w", err)
	}

	httpRouter := httpv1.NewRouter(httpv1.RouterDeps{
		LogLevelController: runtimeLogger,
		ReadinessChecker:   readinessChecker,
		LinkService:        linkService,
	})

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr(),
		Handler:           httpRouter,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	httpRuntime, err := httpapp.New(runtimeLogger.Logger, httpServer)
	if err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, fmt.Errorf("create http app: %w", err)
	}

	return &App{
		logger:     runtimeLogger.Logger,
		HTTPServer: httpRuntime,
		db:         db,
		errCh:      make(chan error, 2),
	}, nil
}

func (a *App) Run() error {
	if a == nil {
		return errors.New("app is nil")
	}
	if a.HTTPServer == nil {
		return errors.New("http server is nil")
	}
	if a.logger == nil {
		return errors.New("logger is nil")
	}

	go func() {
		if err := a.HTTPServer.Run(); err != nil {
			a.errCh <- fmt.Errorf("http app failed: %w", err)
		}
	}()

	a.logger.Info(
		"url shortener bootstrap completed",
		slog.String("http_addr", a.HTTPServer.Addr()),
	)

	return nil
}

func (a *App) Errors() <-chan error {
	if a == nil {
		return nil
	}

	return a.errCh
}

func (a *App) Shutdown(ctx context.Context) error {
	if a == nil {
		return nil
	}

	var shutdownErr error

	if a.HTTPServer != nil {
		if err := a.HTTPServer.Stop(ctx); err != nil {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("stop http app: %w", err))
		}
	}

	if a.db != nil {
		if err := a.db.Close(); err != nil {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("close postgres db: %w", err))
		}
	}

	if a.logger != nil {
		a.logger.Info("url shortener stopped")
	}

	return shutdownErr
}
