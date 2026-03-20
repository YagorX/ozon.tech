package in_memory

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
)

type LinkRepository struct {
	logger        *slog.Logger
	mu            sync.RWMutex
	byShortCode   map[string]domain.Link
	byOriginalURL map[string]domain.Link
}

func NewLinkRepository(logger *slog.Logger, initialCapacity int) (*LinkRepository, error) {
	if initialCapacity < 0 {
		return nil, errors.New("initial capacity must be >= 0")
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &LinkRepository{
		logger:        logger,
		byShortCode:   make(map[string]domain.Link, initialCapacity),
		byOriginalURL: make(map[string]domain.Link, initialCapacity),
	}, nil
}

func (r *LinkRepository) Save(_ context.Context, link domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.byOriginalURL[link.OriginalURL]; ok {
		if existing.ShortCode == link.ShortCode {
			return nil
		}
		return repository.ErrOriginalURLConflict
	}

	if existing, ok := r.byShortCode[link.ShortCode]; ok {
		if existing.OriginalURL == link.OriginalURL {
			return nil
		}
		return repository.ErrShortCodeConflict
	}

	r.byShortCode[link.ShortCode] = link
	r.byOriginalURL[link.OriginalURL] = link

	return nil
}

func (r *LinkRepository) GetByShortCode(_ context.Context, shortCode string) (domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	link, ok := r.byShortCode[shortCode]
	if !ok {
		return domain.Link{}, repository.ErrLinkNotFound
	}

	return link, nil
}

func (r *LinkRepository) GetByOriginalURL(_ context.Context, originalURL string) (domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	link, ok := r.byOriginalURL[originalURL]
	if !ok {
		return domain.Link{}, repository.ErrLinkNotFound
	}

	return link, nil
}

func (r *LinkRepository) CreateOrGet(_ context.Context, link domain.Link) (domain.Link, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.byOriginalURL[link.OriginalURL]; ok {
		return existing, false, nil
	}

	if existing, ok := r.byShortCode[link.ShortCode]; ok {
		if existing.OriginalURL == link.OriginalURL {
			return existing, false, nil
		}
		return domain.Link{}, false, repository.ErrShortCodeConflict
	}

	r.byShortCode[link.ShortCode] = link
	r.byOriginalURL[link.OriginalURL] = link

	return link, true, nil
}
