package shortener

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
)

var (
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidShortCode = errors.New("invalid short code")
	ErrGenerateCode     = errors.New("failed to generate unique short code")
)

type Service struct {
	repo    repository.LinkRepository
	baseURL string
}

func New(repo repository.LinkRepository, baseURL string) (*Service, error) {
	if repo == nil {
		return nil, errors.New("repository is nil")
	}
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("base url is empty")
	}

	return &Service{
		repo:    repo,
		baseURL: strings.TrimRight(baseURL, "/"),
	}, nil
}

func (s *Service) Create(ctx context.Context, originalURL string) (domain.Link, bool, error) {
	normalizedURL, err := normalizeURL(originalURL)
	if err != nil {
		return domain.Link{}, false, ErrInvalidURL
	}

	existing, err := s.repo.GetByOriginalURL(ctx, normalizedURL)
	switch {
	case err == nil:
		return existing, true, nil
	case !errors.Is(err, repository.ErrLinkNotFound):
		return domain.Link{}, false, fmt.Errorf("get by original url: %w", err)
	}

	for range maxGenerateTry {
		shortCode, err := generateShortCode()
		if err != nil {
			return domain.Link{}, false, fmt.Errorf("generate short code: %w", err)
		}

		_, err = s.repo.GetByShortCode(ctx, shortCode)
		switch {
		case err == nil:
			continue
		case !errors.Is(err, repository.ErrLinkNotFound):
			return domain.Link{}, false, fmt.Errorf("get by short code: %w", err)
		}

		link := domain.Link{
			ShortCode:   shortCode,
			OriginalURL: normalizedURL,
		}

		err = s.repo.Save(ctx, link)
		switch {
		case err == nil:
			return link, false, nil
		case errors.Is(err, repository.ErrOriginalURLConflict):
			existing, getErr := s.repo.GetByOriginalURL(ctx, normalizedURL)
			if getErr == nil {
				return existing, true, nil
			}

			return domain.Link{}, false, fmt.Errorf("save link after original url conflict: %w", err)
		case errors.Is(err, repository.ErrShortCodeConflict):
			continue
		default:
			return domain.Link{}, false, fmt.Errorf("save link: %w", err)
		}
	}

	return domain.Link{}, false, ErrGenerateCode
}

func (s *Service) GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	if !isValidShortCode(shortCode) {
		return domain.Link{}, ErrInvalidShortCode
	}

	link, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return domain.Link{}, err
	}

	return link, nil
}

func (s *Service) BuildShortURL(shortCode string) string {
	return s.baseURL + "/" + shortCode
}
