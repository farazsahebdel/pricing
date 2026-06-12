package graphql

import (
	"context"
	"testing"
	"time"

	"pricing/internal/domain"
	"pricing/internal/provider"

	"github.com/rs/zerolog"
)

type mockRepo struct {
	tickers []domain.Ticker
	symbols []string
}

func (m *mockRepo) UpsertTicker(ctx context.Context, t *domain.Ticker) error {
	return nil
}

func (m *mockRepo) GetTickers(ctx context.Context, exchange, symbol string) ([]domain.Ticker, error) {
	var result []domain.Ticker
	for _, t := range m.tickers {
		if exchange != "" && string(t.Exchange) != exchange {
			continue
		}
		if symbol != "" && t.Symbol != symbol {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

func (m *mockRepo) GetTicker(ctx context.Context, exchange, symbol string) (*domain.Ticker, error) {
	for _, t := range m.tickers {
		if string(t.Exchange) == exchange && t.Symbol == symbol {
			return &t, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) ListSymbols(ctx context.Context) ([]string, error) {
	return m.symbols, nil
}

func (m *mockRepo) Close() {}

func TestPricesQuery(t *testing.T) {
	now := time.Now()
	repo := &mockRepo{
		tickers: []domain.Ticker{
			{Exchange: domain.ExchangeBinance, Symbol: "BTCUSDT", Price: 50000, UpdatedAt: now},
			{Exchange: domain.ExchangeGateIO, Symbol: "BTC-USDT", Price: 50001, UpdatedAt: now},
			{Exchange: domain.ExchangeBinance, Symbol: "ETHUSDT", Price: 3000, UpdatedAt: now},
		},
		symbols: []string{"BTC-USDT", "BTCUSDT", "ETHUSDT"},
	}

	resolver := NewResolver(repo, provider.NewHub(), zerolog.New(devNull{}))
	r := &queryResolver{resolver}

	tickers, err := r.Prices(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tickers) != 3 {
		t.Fatalf("expected 3 tickers, got %d", len(tickers))
	}
}

func TestPricesQueryFiltered(t *testing.T) {
	now := time.Now()
	repo := &mockRepo{
		tickers: []domain.Ticker{
			{Exchange: domain.ExchangeBinance, Symbol: "BTCUSDT", Price: 50000, UpdatedAt: now},
			{Exchange: domain.ExchangeGateIO, Symbol: "BTC-USDT", Price: 50001, UpdatedAt: now},
		},
	}

	resolver := NewResolver(repo, provider.NewHub(), zerolog.New(devNull{}))
	r := &queryResolver{resolver}

	exchange := domain.ExchangeBinance
	symbol := "BTCUSDT"
	tickers, err := r.Prices(context.Background(), &exchange, &symbol)
	if err != nil {
		t.Fatal(err)
	}
	if len(tickers) != 1 {
		t.Fatalf("expected 1 ticker, got %d", len(tickers))
	}
	if tickers[0].Price != 50000 {
		t.Errorf("expected price 50000, got %f", tickers[0].Price)
	}
}

func TestTickerQuery(t *testing.T) {
	now := time.Now()
	repo := &mockRepo{
		tickers: []domain.Ticker{
			{Exchange: domain.ExchangeGateIO, Symbol: "BTC-USDT", Price: 50001, UpdatedAt: now},
		},
	}

	resolver := NewResolver(repo, provider.NewHub(), zerolog.New(devNull{}))
	r := &queryResolver{resolver}

	ticker, err := r.Ticker(context.Background(), domain.ExchangeGateIO, "BTC-USDT")
	if err != nil {
		t.Fatal(err)
	}
	if ticker == nil {
		t.Fatal("expected non-nil ticker")
	}
	if ticker.Price != 50001 {
		t.Errorf("expected price 50001, got %f", ticker.Price)
	}
}

func TestMarketsQuery(t *testing.T) {
	repo := &mockRepo{
		symbols: []string{"BTC-USDT", "ETH-USDT"},
	}

	resolver := NewResolver(repo, provider.NewHub(), zerolog.New(devNull{}))
	r := &queryResolver{resolver}

	symbols, err := r.Markets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(symbols) != 2 {
		t.Fatalf("expected 2 symbols, got %d", len(symbols))
	}
}

func TestTickerQueryNotFound(t *testing.T) {
	repo := &mockRepo{}

	resolver := NewResolver(repo, provider.NewHub(), zerolog.New(devNull{}))
	r := &queryResolver{resolver}

	ticker, err := r.Ticker(context.Background(), domain.ExchangeBinance, "DOGEUSDT")
	if err != nil {
		t.Fatal(err)
	}
	if ticker != nil {
		t.Fatal("expected nil ticker")
	}
}

type devNull struct{}

func (devNull) Write(p []byte) (int, error) { return len(p), nil }
