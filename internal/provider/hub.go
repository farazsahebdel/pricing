package provider

import (
	"sync"

	"pricing/internal/domain"
)

type TickerUpdate struct {
	Ticker *domain.Ticker
}

type Hub struct {
	subscribers []chan *TickerUpdate
	mu          sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{}
}

func (h *Hub) Subscribe() chan *TickerUpdate {
	ch := make(chan *TickerUpdate, 64)
	h.mu.Lock()
	h.subscribers = append(h.subscribers, ch)
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(ch chan *TickerUpdate) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, s := range h.subscribers {
		if s == ch {
			h.subscribers = append(h.subscribers[:i], h.subscribers[i+1:]...)
			close(ch)
			return
		}
	}
}

func (h *Hub) Publish(t *domain.Ticker) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, s := range h.subscribers {
		select {
		case s <- &TickerUpdate{Ticker: t}:
		default:
		}
	}
}
