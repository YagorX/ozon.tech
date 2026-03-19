package contracts

import (
	"context"
	"log/slog"

	"github.com/YagorX/ozon-tech/internal/domain"
)

type LogLevelController interface {
	SetLevel(level string) error
	Level() slog.Level
	GetSlog() *slog.Logger
}

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type ReadinessChecker interface {
	Check(ctx context.Context) error
}

type LinkService interface {
	Create(ctx context.Context, originalURL string) (domain.Link, bool, error)
	GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error)
	BuildShortURL(shortCode string) string
}
