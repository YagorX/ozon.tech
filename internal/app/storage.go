package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/YagorX/ozon-tech/internal/config"
	"github.com/YagorX/ozon-tech/internal/repository"
	inmemory "github.com/YagorX/ozon-tech/internal/repository/in_memory"
	"github.com/YagorX/ozon-tech/internal/repository/postgres"
	"github.com/YagorX/ozon-tech/internal/transport/http/v1/contracts"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func buildRepository(
	ctx context.Context,
	cfg *config.Config,
	logger *slog.Logger,
) (repository.LinkRepository, *sql.DB, contracts.ReadinessChecker, error) {
	switch cfg.StorageType {
	case config.StorageMemory:
		storage, err := inmemory.NewLinkRepository(logger, cfg.InMemory.InitialCapacity)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("create in-memory storage: %w", err)
		}

		return storage, nil, noopReadinessChecker{}, nil

	case config.StoragePostgres:
		db, err := sql.Open("pgx", cfg.Postgres.DSN)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("open postgres: %w", err)
		}

		db.SetMaxOpenConns(cfg.Postgres.MaxOpenConns)
		db.SetMaxIdleConns(cfg.Postgres.MaxIdleConns)
		db.SetConnMaxLifetime(cfg.Postgres.ConnMaxLifetime)

		pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
		defer pingCancel()

		if err := db.PingContext(pingCtx); err != nil {
			_ = db.Close()
			return nil, nil, nil, fmt.Errorf("ping postgres: %w", err)
		}

		storage, err := postgres.NewLinkRepository(logger, db)
		if err != nil {
			_ = db.Close()
			return nil, nil, nil, fmt.Errorf("create postgres storage: %w", err)
		}

		return storage, db, &postgresReadinessChecker{db: db}, nil

	default:
		return nil, nil, nil, fmt.Errorf("unsupported storage type: %s", cfg.StorageType)
	}
}
