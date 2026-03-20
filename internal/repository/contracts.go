package repository

import (
	"context"
	"errors"

	"github.com/YagorX/ozon-tech/internal/domain"
)

var (
	ErrLinkNotFound        = errors.New("link not found")
	ErrShortCodeConflict   = errors.New("short code conflict")
	ErrOriginalURLConflict = errors.New("original url conflict")
)

type LinkRepository interface {
	Save(ctx context.Context, link domain.Link) error
	GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error)
	GetByOriginalURL(ctx context.Context, originalURL string) (domain.Link, error)
	CreateOrGet(ctx context.Context, link domain.Link) (domain.Link, bool, error)
}
