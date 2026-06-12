package provider

import (
	"context"
	"io"
	"testing"
	"time"

	"pricing/internal/domain"

	"github.com/rs/zerolog"
)

func TestHubSubscribePublish(t *testing.T) {
	hub := NewHub()

	ch := hub.Subscribe()
	defer hub.Unsubscribe(ch)

	ticker := &domain.Ticker{
		Exchange: domain.ExchangeBinance,
		Symbol:   "BTCUSDT",
		Price:    50000.00,
	}

	hub.Publish(ticker)

	select {
	case update := <-ch:
		if update.Ticker != ticker {
			t.Error("received wrong ticker")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ticker")
	}
}

func TestHubMultipleSubscribers(t *testing.T) {
	hub := NewHub()

	ch1 := hub.Subscribe()
	ch2 := hub.Subscribe()
	defer hub.Unsubscribe(ch1)
	defer hub.Unsubscribe(ch2)

	ticker := &domain.Ticker{
		Exchange: domain.ExchangeBinance,
		Symbol:   "BTCUSDT",
		Price:    50000.00,
	}

	hub.Publish(ticker)

	for i, ch := range []chan *TickerUpdate{ch1, ch2} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Errorf("subscriber %d timed out", i)
		}
	}
}

func TestHubUnsubscribe(t *testing.T) {
	hub := NewHub()

	ch := hub.Subscribe()
	hub.Unsubscribe(ch)

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected closed channel after unsubscribe")
		}
	case <-time.After(time.Second):
		t.Fatal("expected channel to be closed")
	}
}

func TestHubSlowSubscriber(t *testing.T) {
	hub := NewHub()

	ch := hub.Subscribe()
	defer hub.Unsubscribe(ch)

	for i := 0; i < 100; i++ {
		hub.Publish(&domain.Ticker{
			Exchange: domain.ExchangeBinance,
			Symbol:   "BTCUSDT",
			Price:    float64(i),
		})
	}

	drained := 0
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				goto done
			}
			drained++
		case <-time.After(100 * time.Millisecond):
			goto done
		}
	}
done:
	if drained == 0 {
		t.Error("expected at least some messages to be delivered")
	}
}

func TestNewManager(t *testing.T) {
	mgr := NewManager(newTestLogger())
	if mgr == nil {
		t.Fatal("expected non-nil manager")
	}
	if mgr.Hub() == nil {
		t.Fatal("expected non-nil hub")
	}
}

func TestManagerStartStop(t *testing.T) {
	mgr := NewManager(newTestLogger())
	ctx, cancel := context.WithCancel(context.Background())
	mgr.Start(ctx)
	cancel()
	mgr.Stop()
}

func newTestLogger() zerolog.Logger {
	return zerolog.New(io.Discard)
}
