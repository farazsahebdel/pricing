package provider

import (
	"context"

	"pricing/internal/domain"
)

type Provider interface {
	Start(ctx context.Context) (<-chan *domain.Ticker, error)
	Close() error
	Name() domain.Exchange
}
