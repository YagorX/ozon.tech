package in_memory

import (
	"context"
	"testing"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
)

func TestLinkRepositorySaveAndGet(t *testing.T) {
	repo, err := NewLinkRepository(nil, 0)
	if err != nil {
		t.Fatalf("create repo: %v", err)
	}

	link := domain.Link{
		ShortCode:   "AbC123xyZ_",
		OriginalURL: "https://example.com/articles/1",
	}

	if err := repo.Save(context.Background(), link); err != nil {
		t.Fatalf("save link: %v", err)
	}

	gotByCode, err := repo.GetByShortCode(context.Background(), link.ShortCode)
	if err != nil {
		t.Fatalf("get by short code: %v", err)
	}
	if gotByCode != link {
		t.Fatalf("expected %v, got %v", link, gotByCode)
	}

	gotByURL, err := repo.GetByOriginalURL(context.Background(), link.OriginalURL)
	if err != nil {
		t.Fatalf("get by original url: %v", err)
	}
	if gotByURL != link {
		t.Fatalf("expected %v, got %v", link, gotByURL)
	}
}

func TestLinkRepositorySaveReturnsOriginalURLConflict(t *testing.T) {
	repo, err := NewLinkRepository(nil, 0)
	if err != nil {
		t.Fatalf("create repo: %v", err)
	}

	first := domain.Link{ShortCode: "AbC123xyZ_", OriginalURL: "https://example.com/shared"}
	second := domain.Link{ShortCode: "XyZ123AbC_", OriginalURL: first.OriginalURL}

	if err := repo.Save(context.Background(), first); err != nil {
		t.Fatalf("save first link: %v", err)
	}

	if err := repo.Save(context.Background(), second); err != repository.ErrOriginalURLConflict {
		t.Fatalf("expected ErrOriginalURLConflict, got %v", err)
	}
}

func TestLinkRepositorySaveReturnsShortCodeConflict(t *testing.T) {
	repo, err := NewLinkRepository(nil, 0)
	if err != nil {
		t.Fatalf("create repo: %v", err)
	}

	first := domain.Link{ShortCode: "AbC123xyZ_", OriginalURL: "https://example.com/one"}
	second := domain.Link{ShortCode: first.ShortCode, OriginalURL: "https://example.com/two"}

	if err := repo.Save(context.Background(), first); err != nil {
		t.Fatalf("save first link: %v", err)
	}

	if err := repo.Save(context.Background(), second); err != repository.ErrShortCodeConflict {
		t.Fatalf("expected ErrShortCodeConflict, got %v", err)
	}
}
