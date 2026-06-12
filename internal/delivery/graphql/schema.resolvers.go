package graphql

import (
	"context"
	"fmt"

	"pricing/internal/domain"
)

func (r *queryResolver) Prices(ctx context.Context, exchange *domain.Exchange, symbol *string) ([]*domain.Ticker, error) {
	ex := ""
	if exchange != nil {
		ex = string(*exchange)
	}
	sym := ""
	if symbol != nil {
		sym = *symbol
	}
	tickers, err := r.repo.GetTickers(ctx, ex, sym)
	if err != nil {
		return nil, fmt.Errorf("get tickers: %w", err)
	}
	result := make([]*domain.Ticker, len(tickers))
	for i := range tickers {
		result[i] = &tickers[i]
	}
	return result, nil
}

func (r *queryResolver) Ticker(ctx context.Context, exchange domain.Exchange, symbol string) (*domain.Ticker, error) {
	t, err := r.repo.GetTicker(ctx, string(exchange), symbol)
	if err != nil {
		return nil, fmt.Errorf("get ticker: %w", err)
	}
	return t, nil
}

func (r *queryResolver) Markets(ctx context.Context) ([]string, error) {
	symbols, err := r.repo.ListSymbols(ctx)
	if err != nil {
		return nil, fmt.Errorf("list symbols: %w", err)
	}
	return symbols, nil
}

type queryResolver struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }

func (r *Resolver) Query() QueryResolver         { return &queryResolver{r} }
func (r *Resolver) Subscription() SubscriptionResolver { return &subscriptionResolver{r} }

func (r *subscriptionResolver) PriceUpdates(ctx context.Context, exchange *domain.Exchange, symbol *string) (<-chan *domain.Ticker, error) {
	ch := r.hub.Subscribe()
	out := make(chan *domain.Ticker, 64)

	go func() {
		defer func() {
			r.hub.Unsubscribe(ch)
			close(out)
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case update, ok := <-ch:
				if !ok {
					return
				}
				if exchange != nil && update.Ticker.Exchange != *exchange {
					continue
				}
				if symbol != nil && update.Ticker.Symbol != *symbol {
					continue
				}
				select {
				case out <- update.Ticker:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, nil
}
