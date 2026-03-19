package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/YagorX/ozon-tech/internal/transport/http/v1/contracts"
)

type AdminHandler struct {
	logger contracts.LogLevelController
}

func NewAdminHandler(logger contracts.LogLevelController) *AdminHandler {
	return &AdminHandler{logger: logger}
}

func (h *AdminHandler) LogLevel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	if h.logger == nil {
		writeError(w, http.StatusInternalServerError, "internal", "logger is not initialized")
		return
	}

	level := r.URL.Query().Get("level")
	if level != "" {
		if err := h.logger.SetLevel(level); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", err.Error())
			return
		}

		slog.Warn("log level changed", slog.String("level", h.logger.Level().String()))
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"level": fmt.Sprintf("%s", h.logger.Level()),
	})
}
