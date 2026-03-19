package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/YagorX/ozon-tech/internal/domain"
	"github.com/YagorX/ozon-tech/internal/repository"
	shortener "github.com/YagorX/ozon-tech/internal/service"
)

type stubLinkService struct {
	createFn      func(ctx context.Context, originalURL string) (domain.Link, bool, error)
	getByCodeFn   func(ctx context.Context, shortCode string) (domain.Link, error)
	buildShortURL func(shortCode string) string
}

func (s stubLinkService) Create(ctx context.Context, originalURL string) (domain.Link, bool, error) {
	if s.createFn == nil {
		return domain.Link{}, false, nil
	}
	return s.createFn(ctx, originalURL)
}

func (s stubLinkService) GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	if s.getByCodeFn == nil {
		return domain.Link{}, nil
	}
	return s.getByCodeFn(ctx, shortCode)
}

func (s stubLinkService) BuildShortURL(shortCode string) string {
	if s.buildShortURL == nil {
		return "http://localhost:8080/" + shortCode
	}
	return s.buildShortURL(shortCode)
}

func TestLinkHandlerCreateSuccess(t *testing.T) {
	h := NewLinkHandler(stubLinkService{
		createFn: func(_ context.Context, originalURL string) (domain.Link, bool, error) {
			return domain.Link{ShortCode: "AbC123xyZ_", OriginalURL: originalURL}, false, nil
		},
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/links", strings.NewReader(`{"original_url":"https://example.com"}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	var resp createLinkResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ShortCode != "AbC123xyZ_" {
		t.Fatalf("unexpected short code: %s", resp.ShortCode)
	}
	if resp.ShortURL != "http://localhost:8080/AbC123xyZ_" {
		t.Fatalf("unexpected short url: %s", resp.ShortURL)
	}
	if resp.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", resp.OriginalURL)
	}
	if resp.Reused {
		t.Fatalf("expected reused=false")
	}
}

func TestLinkHandlerCreateRejectsUnknownField(t *testing.T) {
	called := false
	h := NewLinkHandler(stubLinkService{
		createFn: func(_ context.Context, originalURL string) (domain.Link, bool, error) {
			called = true
			return domain.Link{}, false, nil
		},
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/links", strings.NewReader(`{"original_url":"https://example.com","extra":"value"}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	if called {
		t.Fatalf("service should not be called for invalid payload")
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if resp.Error.Code != "invalid_argument" {
		t.Fatalf("unexpected error code: %s", resp.Error.Code)
	}
}

func TestLinkHandlerGetByCodeNotFound(t *testing.T) {
	h := NewLinkHandler(stubLinkService{
		getByCodeFn: func(_ context.Context, shortCode string) (domain.Link, error) {
			return domain.Link{}, repository.ErrLinkNotFound
		},
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/links/AbC123xyZ_", nil)
	req.SetPathValue("short_code", "AbC123xyZ_")
	rec := httptest.NewRecorder()

	h.GetByCode(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestLinkHandlerRedirectRejectsInvalidShortCode(t *testing.T) {
	h := NewLinkHandler(stubLinkService{
		getByCodeFn: func(_ context.Context, shortCode string) (domain.Link, error) {
			return domain.Link{}, shortener.ErrInvalidShortCode
		},
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/bad", nil)
	req.SetPathValue("short_code", "bad")
	rec := httptest.NewRecorder()

	h.Redirect(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestWriteRequestDecodeErrorReturns413(t *testing.T) {
	rec := httptest.NewRecorder()

	writeRequestDecodeError(rec, ErrRequestBodyTooLarge)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status 413, got %d", rec.Code)
	}
}

func TestWriteRequestDecodeErrorFallsBackTo400(t *testing.T) {
	rec := httptest.NewRecorder()

	writeRequestDecodeError(rec, errors.New("boom"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
