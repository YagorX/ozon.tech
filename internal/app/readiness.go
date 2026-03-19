package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type postgresReadinessChecker struct {
	db *sql.DB
}

func (c *postgresReadinessChecker) Check(ctx context.Context) error {
	if c == nil || c.db == nil {
		return errors.New("postgres is not initialized")
	}

	if err := c.db.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres not ready: %w", err)
	}

	return nil
}

type noopReadinessChecker struct{}

func (noopReadinessChecker) Check(context.Context) error {
	return nil
}
