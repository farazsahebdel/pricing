package repository

import (
	"context"
	"fmt"
	"time"

	"pricing/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	UpsertTicker(ctx context.Context, t *domain.Ticker) error
	GetTickers(ctx context.Context, exchange string, symbol string) ([]domain.Ticker, error)
	GetTicker(ctx context.Context, exchange string, symbol string) (*domain.Ticker, error)
	ListSymbols(ctx context.Context) ([]string, error)
	Close()
}

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(ctx context.Context, dsn string) (*PostgresRepo, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}
	config.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return &PostgresRepo{pool: pool}, nil
}

func (r *PostgresRepo) UpsertTicker(ctx context.Context, t *domain.Ticker) error {
	query := `
		INSERT INTO tickers (exchange, symbol, price, volume_24h, high_24h, low_24h, change_24h, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (exchange, symbol)
		DO UPDATE SET
			price = EXCLUDED.price,
			volume_24h = EXCLUDED.volume_24h,
			high_24h = EXCLUDED.high_24h,
			low_24h = EXCLUDED.low_24h,
			change_24h = EXCLUDED.change_24h,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.pool.Exec(ctx, query,
		string(t.Exchange), t.Symbol, t.Price, t.Volume24h,
		t.High24h, t.Low24h, t.Change24h, time.Now(),
	)
	return err
}

func (r *PostgresRepo) GetTickers(ctx context.Context, exchange, symbol string) ([]domain.Ticker, error) {
	query := `SELECT exchange, symbol, price, volume_24h, high_24h, low_24h, change_24h, updated_at
		FROM tickers WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if exchange != "" {
		query += fmt.Sprintf(" AND exchange = $%d", argIdx)
		args = append(args, exchange)
		argIdx++
	}
	if symbol != "" {
		query += fmt.Sprintf(" AND symbol = $%d", argIdx)
		args = append(args, symbol)
		argIdx++
	}
	query += " ORDER BY exchange, symbol"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickers []domain.Ticker
	for rows.Next() {
		var t domain.Ticker
		if err := rows.Scan(&t.Exchange, &t.Symbol, &t.Price, &t.Volume24h,
			&t.High24h, &t.Low24h, &t.Change24h, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tickers = append(tickers, t)
	}
	return tickers, nil
}

func (r *PostgresRepo) GetTicker(ctx context.Context, exchange, symbol string) (*domain.Ticker, error) {
	query := `SELECT exchange, symbol, price, volume_24h, high_24h, low_24h, change_24h, updated_at
		FROM tickers WHERE exchange = $1 AND symbol = $2`
	var t domain.Ticker
	err := r.pool.QueryRow(ctx, query, exchange, symbol).Scan(
		&t.Exchange, &t.Symbol, &t.Price, &t.Volume24h,
		&t.High24h, &t.Low24h, &t.Change24h, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *PostgresRepo) ListSymbols(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, "SELECT DISTINCT symbol FROM tickers ORDER BY symbol")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		symbols = append(symbols, s)
	}
	return symbols, nil
}

func (r *PostgresRepo) Pool() *pgxpool.Pool {
	return r.pool
}

func (r *PostgresRepo) Close() {
	if r.pool != nil {
		r.pool.Close()
	}
}
