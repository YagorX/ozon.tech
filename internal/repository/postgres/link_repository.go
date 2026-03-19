package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
)

type LinkRepository struct {
	logger *slog.Logger
	db     *sql.DB
}

func NewLinkRepository(logger *slog.Logger, db *sql.DB) (*LinkRepository, error) {
	if db == nil {
		return nil, errors.New("db is nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &LinkRepository{
		logger: logger,
		db:     db,
	}, nil
}

func (r *LinkRepository) Save(ctx context.Context, link domain.Link) error {
	const query = `
		INSERT INTO links (short_code, original_url)
		VALUES ($1, $2)
	`

	_, err := r.db.ExecContext(ctx, query, link.ShortCode, link.OriginalURL)
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "short_code"):
			return repository.ErrShortCodeConflict
		case strings.Contains(pgErr.ConstraintName, "original_url"):
			return repository.ErrOriginalURLConflict
		default:
			return repository.ErrOriginalURLConflict
		}
	}

	return err
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	const query = `
		SELECT short_code, original_url
		FROM links
		WHERE short_code = $1
	`

	var link domain.Link
	err := r.db.QueryRowContext(ctx, query, shortCode).Scan(&link.ShortCode, &link.OriginalURL)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Link{}, repository.ErrLinkNotFound
	}
	if err != nil {
		return domain.Link{}, err
	}

	return link, nil
}

func (r *LinkRepository) GetByOriginalURL(ctx context.Context, originalURL string) (domain.Link, error) {
	const query = `
		SELECT short_code, original_url
		FROM links
		WHERE original_url = $1
	`

	var link domain.Link
	err := r.db.QueryRowContext(ctx, query, originalURL).Scan(&link.ShortCode, &link.OriginalURL)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Link{}, repository.ErrLinkNotFound
	}
	if err != nil {
		return domain.Link{}, err
	}

	return link, nil
}
