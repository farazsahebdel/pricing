package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"pricing/internal/domain"

	"github.com/coder/websocket"
	"github.com/rs/zerolog"
)

type BinanceProvider struct {
	name    domain.Exchange
	symbols []string
	conn    *websocket.Conn
	mu      sync.Mutex
	log     zerolog.Logger
}

func NewBinance(symbols []string, log zerolog.Logger) *BinanceProvider {
	binanceSyms := make([]string, len(symbols))
	for i, s := range symbols {
		binanceSyms[i] = strings.ToLower(strings.ReplaceAll(s, "-", "")) + "@ticker"
	}
	return &BinanceProvider{
		name:    domain.ExchangeBinance,
		symbols: binanceSyms,
		log:     log.With().Str("exchange", "binance").Logger(),
	}
}

func (b *BinanceProvider) Name() domain.Exchange { return b.name }

func (b *BinanceProvider) Start(ctx context.Context) (<-chan *domain.Ticker, error) {
	out := make(chan *domain.Ticker, 128)

	streams := strings.Join(b.symbols, "/")
	url := fmt.Sprintf("wss://stream.binance.com:9443/stream?streams=%s", streams)
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("binance dial: %w", err)
	}
	b.mu.Lock()
	b.conn = conn
	b.mu.Unlock()

	b.log.Info().Str("url", url).Msg("binance connected")
	go b.readLoop(ctx, out)
	return out, nil
}

func (b *BinanceProvider) readLoop(ctx context.Context, out chan<- *domain.Ticker) {
	defer func() {
		b.mu.Lock()
		b.conn.Close(websocket.StatusNormalClosure, "done")
		b.mu.Unlock()
		close(out)
		b.log.Info().Msg("binance read loop exited")
	}()

	for {
		_, msg, err := b.conn.Read(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			b.log.Error().Err(err).Msg("read error")
			return
		}

		var envelope struct {
			Stream string          `json:"stream"`
			Data   json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(msg, &envelope); err != nil {
			continue
		}
		if envelope.Stream == "" || len(envelope.Data) == 0 {
			continue
		}

		var raw map[string]interface{}
		if err := json.Unmarshal(envelope.Data, &raw); err != nil {
			continue
		}

		tick := parseBinanceMap(raw)
		if tick != nil {
			select {
			case out <- tick:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (b *BinanceProvider) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn != nil {
		return b.conn.Close(websocket.StatusNormalClosure, "shutdown")
	}
	return nil
}

func parseBinanceMap(data map[string]interface{}) *domain.Ticker {
	symbol, _ := data["s"].(string)
	if symbol == "" {
		return nil
	}
	price := toFloat64(data["c"])
	high := toFloat64(data["h"])
	low := toFloat64(data["l"])
	vol := toFloat64(data["v"])
	change := toFloat64(data["P"])
	if price == 0 {
		return nil
	}
	return &domain.Ticker{
		Exchange:  domain.ExchangeBinance,
		Symbol:    symbol,
		Price:     price,
		High24h:   high,
		Low24h:    low,
		Volume24h: vol,
		Change24h: change,
		UpdatedAt: time.Now(),
	}
}
