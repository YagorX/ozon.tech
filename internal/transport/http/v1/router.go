package v1

import (
	"log/slog"
	"net/http"

	"github.com/YagorX/ozon-tech/internal/transport/http/v1/contracts"
	"github.com/YagorX/ozon-tech/internal/transport/http/v1/handlers"
	"github.com/YagorX/ozon-tech/internal/transport/http/v1/middleware"
)

type RouterDeps struct {
	LogLevelController contracts.LogLevelController
	ReadinessChecker   contracts.ReadinessChecker
	LinkService        contracts.LinkService
}

func NewRouter(deps RouterDeps) http.Handler {
	logger := slog.Default()
	if deps.LogLevelController != nil {
		if l := deps.LogLevelController.GetSlog(); l != nil {
			logger = l
		}
	}

	mux := http.NewServeMux()

	healthHandler := handlers.NewHealthHandler(deps.ReadinessChecker)
	adminHandler := handlers.NewAdminHandler(deps.LogLevelController)
	linkHandler := handlers.NewLinkHandler(deps.LinkService, logger)

	mux.HandleFunc("GET /healthz", healthHandler.Health)
	mux.HandleFunc("GET /ready", healthHandler.Ready)
	mux.HandleFunc("GET /admin/log-level", adminHandler.LogLevel)
	mux.HandleFunc("POST /admin/log-level", adminHandler.LogLevel)

	mux.HandleFunc("POST /api/v1/links", linkHandler.Create)
	mux.HandleFunc("GET /api/v1/links/{short_code}", linkHandler.GetByCode)
	mux.HandleFunc("GET /{short_code}", linkHandler.Redirect)

	return middleware.Chain(
		mux,
		middleware.Recovery(logger),
		middleware.Logging(logger),
	)
}
