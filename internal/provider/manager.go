package provider

import (
	"context"
	"sync"

	"pricing/internal/domain"

	"github.com/rs/zerolog"
)

type Manager struct {
	providers []Provider
	hub       *Hub
	log       zerolog.Logger
	closeOnce sync.Once
	cancel    context.CancelFunc
}

func NewManager(log zerolog.Logger, providers ...Provider) *Manager {
	return &Manager{
		providers: providers,
		hub:       NewHub(),
		log:       log,
	}
}

func (m *Manager) Hub() *Hub { return m.hub }

func (m *Manager) Start(ctx context.Context) {
	ctx, m.cancel = context.WithCancel(ctx)
	fanIn := make(chan *domain.Ticker, 256)
	var wg sync.WaitGroup

	for _, p := range m.providers {
		p := p
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch, err := p.Start(ctx)
			if err != nil {
				m.log.Error().Err(err).Str("exchange", string(p.Name())).Msg("provider failed to start")
				return
			}
			for tick := range ch {
				select {
				case fanIn <- tick:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(fanIn)
	}()

	go m.fanOut(ctx, fanIn)
}

func (m *Manager) fanOut(ctx context.Context, in <-chan *domain.Ticker) {
	for {
		select {
		case <-ctx.Done():
			return
		case tick, ok := <-in:
			if !ok {
				return
			}
			m.hub.Publish(tick)
		}
	}
}

func (m *Manager) Stop() {
	m.closeOnce.Do(func() {
		if m.cancel != nil {
			m.cancel()
		}
		for _, p := range m.providers {
			if err := p.Close(); err != nil {
				m.log.Error().Err(err).Str("exchange", string(p.Name())).Msg("close error")
			}
		}
	})
}
