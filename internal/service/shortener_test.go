package shortener

import (
	"context"
	"testing"

	"github.com/YagorX/ozon-tech/internal/domain"
	inmemory "github.com/YagorX/ozon-tech/internal/repository/in_memory"
)

func newTestService(t *testing.T) (*Service, *inmemory.LinkRepository) {
	t.Helper()

	repo, err := inmemory.NewLinkRepository(nil, 0)
	if err != nil {
		t.Fatalf("create in-memory repo: %v", err)
	}

	svc, err := New(repo, "http://localhost:8080")
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	return svc, repo
}

func TestServiceCreateReturnsExistingLink(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	existing := domain.Link{
		ShortCode:   "AbC123xyZ_",
		OriginalURL: "https://example.com/products/42",
	}
	if err := repo.Save(ctx, existing); err != nil {
		t.Fatalf("save existing link: %v", err)
	}

	link, reused, err := svc.Create(ctx, existing.OriginalURL)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if !reused {
		t.Fatalf("expected reused link")
	}
	if link != existing {
		t.Fatalf("expected %v, got %v", existing, link)
	}
}

func TestServiceCreateCreatesNewLink(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	link, reused, err := svc.Create(ctx, "https://example.com/articles/go")
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if reused {
		t.Fatalf("expected new link, got reused")
	}
	if len(link.ShortCode) != 10 {
		t.Fatalf("expected short code length 10, got %d", len(link.ShortCode))
	}
	if !isValidShortCode(link.ShortCode) {
		t.Fatalf("generated invalid short code: %s", link.ShortCode)
	}

	if link.OriginalURL != "https://example.com/articles/go" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
	if got := svc.BuildShortURL(link.ShortCode); got != "http://localhost:8080/"+link.ShortCode {
		t.Fatalf("unexpected short url: %s", got)
	}
}

func TestServiceCreateRejectsInvalidURL(t *testing.T) {
	svc, _ := newTestService(t)

	_, _, err := svc.Create(context.Background(), "not-a-url")
	if err != ErrInvalidURL {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestServiceGetByShortCodeRejectsInvalidCode(t *testing.T) {
	svc, _ := newTestService(t)

	_, err := svc.GetByShortCode(context.Background(), "bad")
	if err != ErrInvalidShortCode {
		t.Fatalf("expected ErrInvalidShortCode, got %v", err)
	}
}

func TestGenerateShortCodeProducesValidCode(t *testing.T) {
	code, err := generateShortCode()
	if err != nil {
		t.Fatalf("generate short code: %v", err)
	}

	if len(code) != shortCodeLength {
		t.Fatalf("expected code length %d, got %d", shortCodeLength, len(code))
	}

	if !isValidShortCode(code) {
		t.Fatalf("generated invalid short code: %s", code)
	}
}
