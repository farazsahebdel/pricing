package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"pricing/internal/domain"
	"pricing/internal/provider"
	"pricing/internal/repository"

	"github.com/rs/zerolog"
)

type mockHub struct {
	*provider.Hub
}

type mockRepo struct {
	upsertCount atomic.Int32
}

func (m *mockRepo) UpsertTicker(ctx context.Context, t *domain.Ticker) error {
	m.upsertCount.Add(1)
	return nil
}

func (m *mockRepo) GetTickers(ctx context.Context, exchange, symbol string) ([]domain.Ticker, error) {
	return nil, nil
}

func (m *mockRepo) GetTicker(ctx context.Context, exchange, symbol string) (*domain.Ticker, error) {
	return nil, nil
}

func (m *mockRepo) ListSymbols(ctx context.Context) ([]string, error) {
	return nil, nil
}

func (m *mockRepo) Close() {}

var _ repository.Repository = (*mockRepo)(nil)

func TestWriteTickersLoop(t *testing.T) {
	hub := provider.NewHub()
	repo := &mockRepo{}
	log := zerolog.New(devNull{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go writeTickersLoop(ctx, hub, repo, log)
	time.Sleep(20 * time.Millisecond)

	hub.Publish(&domain.Ticker{
		Exchange: domain.ExchangeBinance,
		Symbol:   "BTCUSDT",
		Price:    50000,
	})
	hub.Publish(&domain.Ticker{
		Exchange: domain.ExchangeBinance,
		Symbol:   "BTCUSDT",
		Price:    50001,
	})

	time.Sleep(50 * time.Millisecond)
	if repo.upsertCount.Load() == 0 {
		t.Fatal("expected at least one upsert")
	}
}

func TestWriteTickersLoopThrottle(t *testing.T) {
	hub := provider.NewHub()
	repo := &mockRepo{}
	log := zerolog.New(devNull{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go writeTickersLoop(ctx, hub, repo, log)
	time.Sleep(20 * time.Millisecond)

	for i := 0; i < 10; i++ {
		hub.Publish(&domain.Ticker{
			Exchange: domain.ExchangeBinance,
			Symbol:   "BTCUSDT",
			Price:    float64(i),
		})
	}

	time.Sleep(100 * time.Millisecond)
	count := repo.upsertCount.Load()
	if count == 10 {
		t.Errorf("expected throttled upserts (<10), got %d", count)
	}
}

func TestWriteTickersLoopCtxCancel(t *testing.T) {
	hub := provider.NewHub()
	repo := &mockRepo{}
	log := zerolog.New(devNull{})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		writeTickersLoop(ctx, hub, repo, log)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("writeTickersLoop did not exit after context cancel")
	}
}

type devNull struct{}

func (devNull) Write(p []byte) (int, error) { return len(p), nil }
