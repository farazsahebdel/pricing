package repository

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/000001_create_tickers.up.sql
var createTickersSQL string

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, createTickersSQL)
	if err != nil {
		return fmt.Errorf("run migration: %w", err)
	}
	return nil
}
