package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/YagorX/ozon-tech/internal/repository"
	linkservice "github.com/YagorX/ozon-tech/internal/service"
	"github.com/YagorX/ozon-tech/internal/transport/http/v1/contracts"
)

type LinkHandler struct {
	service contracts.LinkService
	logger  *slog.Logger
}

func NewLinkHandler(service contracts.LinkService, logger *slog.Logger) *LinkHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &LinkHandler{
		service: service,
		logger:  logger,
	}
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.LinkHandler.Create"

	if h.service == nil {
		h.logger.Error("link service is not initialized", slog.String("op", op))
		writeError(w, http.StatusInternalServerError, "internal", "link service is not initialized")
		return
	}

	var req createLinkRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeRequestDecodeError(w, err)
		return
	}

	link, reused, err := h.service.Create(r.Context(), req.OriginalURL)
	if err != nil {
		switch {
		case errors.Is(err, linkservice.ErrInvalidURL):
			writeError(w, http.StatusBadRequest, "invalid_argument", "original_url must be a valid absolute URL")
		default:
			h.logger.Error(
				"failed to create short link",
				slog.String("op", op),
				slog.String("original_url", req.OriginalURL),
				slog.String("error", err.Error()),
			)
			writeError(w, http.StatusInternalServerError, "internal", "failed to create short link")
		}
		return
	}

	status := http.StatusCreated
	if reused {
		status = http.StatusOK
	}

	writeJSON(w, status, createLinkResponse{
		ShortCode:   link.ShortCode,
		ShortURL:    h.service.BuildShortURL(link.ShortCode),
		OriginalURL: link.OriginalURL,
		Reused:      reused,
	})
}

func (h *LinkHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.LinkHandler.GetByCode"

	if h.service == nil {
		h.logger.Error("link service is not initialized", slog.String("op", op))
		writeError(w, http.StatusInternalServerError, "internal", "link service is not initialized")
		return
	}

	shortCode := r.PathValue("short_code")
	link, err := h.service.GetByShortCode(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, linkservice.ErrInvalidShortCode):
			writeError(w, http.StatusBadRequest, "invalid_argument", "short_code must match ^[A-Za-z0-9_]{10}$")
		case errors.Is(err, repository.ErrLinkNotFound):
			writeError(w, http.StatusNotFound, "not_found", "link not found")
		default:
			h.logger.Error(
				"failed to get link",
				slog.String("op", op),
				slog.String("short_code", shortCode),
				slog.String("error", err.Error()),
			)
			writeError(w, http.StatusInternalServerError, "internal", "failed to get link")
		}
		return
	}

	writeJSON(w, http.StatusOK, getLinkResponse{
		ShortCode:   link.ShortCode,
		ShortURL:    h.service.BuildShortURL(link.ShortCode),
		OriginalURL: link.OriginalURL,
	})
}

func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.LinkHandler.Redirect"

	if h.service == nil {
		h.logger.Error("link service is not initialized", slog.String("op", op))
		writeError(w, http.StatusInternalServerError, "internal", "link service is not initialized")
		return
	}

	shortCode := r.PathValue("short_code")
	link, err := h.service.GetByShortCode(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, linkservice.ErrInvalidShortCode):
			writeError(w, http.StatusBadRequest, "invalid_argument", "short_code must match ^[A-Za-z0-9_]{10}$")
		case errors.Is(err, repository.ErrLinkNotFound):
			writeError(w, http.StatusNotFound, "not_found", "link not found")
		default:
			h.logger.Error(
				"failed to resolve link",
				slog.String("op", op),
				slog.String("short_code", shortCode),
				slog.String("error", err.Error()),
			)
			writeError(w, http.StatusInternalServerError, "internal", "failed to resolve link")
		}
		return
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}
