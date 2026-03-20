package shortener

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sync/singleflight"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
)

var (
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidShortCode = errors.New("invalid short code")
	ErrGenerateCode     = errors.New("failed to generate unique short code")
)

type createResult struct {
	link   domain.Link
	reused bool
}

type Service struct {
	repo    repository.LinkRepository
	baseURL string
	group   singleflight.Group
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

	result, err, _ := s.group.Do(normalizedURL, func() (any, error) {
		seenCodes := make(map[string]struct{}, maxGenerateTry)

		for range maxGenerateTry {
			shortCode, err := generateShortCode()
			if err != nil {
				return nil, fmt.Errorf("generate short code: %w", err)
			}

			if _, seen := seenCodes[shortCode]; seen {
				continue
			}
			seenCodes[shortCode] = struct{}{}

			link := domain.Link{
				ShortCode:   shortCode,
				OriginalURL: normalizedURL,
			}

			stored, created, err := s.repo.CreateOrGet(ctx, link)
			switch {
			case err == nil:
				return createResult{
					link:   stored,
					reused: !created,
				}, nil

			case errors.Is(err, repository.ErrShortCodeConflict):
				continue

			default:
				return nil, fmt.Errorf("create or get link: %w", err)
			}
		}

		return nil, ErrGenerateCode
	})
	if err != nil {
		return domain.Link{}, false, err
	}

	createRes := result.(createResult)

	return createRes.link, createRes.reused, nil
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
