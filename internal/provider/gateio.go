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

type gateioSubMsg struct {
	Time    int64    `json:"time"`
	Channel string   `json:"channel"`
	Event   string   `json:"event"`
	Payload []string `json:"payload"`
}

type gateioTickerResp struct {
	Channel string          `json:"channel"`
	Event   string          `json:"event"`
	Time    int64           `json:"time"`
	Result json.RawMessage `json:"result"`
}

type gateioTickerData struct {
	CurrencyPair    string `json:"currency_pair"`
	Last            string `json:"last"`
	LowestAsk       string `json:"lowest_ask"`
	HighestBid      string `json:"highest_bid"`
	ChangePercentage string `json:"change_percentage"`
	BaseVolume      string `json:"base_volume"`
	QuoteVolume     string `json:"quote_volume"`
	High24h         string `json:"high_24h"`
	Low24h          string `json:"low_24h"`
}

type GateIOProvider struct {
	name    domain.Exchange
	symbols []string
	conn    *websocket.Conn
	mu      sync.Mutex
	log     zerolog.Logger
}

func NewGateIO(symbols []string, log zerolog.Logger) *GateIOProvider {
	gateSyms := make([]string, len(symbols))
	for i, s := range symbols {
		gateSyms[i] = strings.ReplaceAll(s, "-", "_")
	}
	return &GateIOProvider{
		name:    domain.ExchangeGateIO,
		symbols: gateSyms,
		log:     log.With().Str("exchange", "gateio").Logger(),
	}
}

func (g *GateIOProvider) Name() domain.Exchange { return g.name }

func (g *GateIOProvider) Start(ctx context.Context) (<-chan *domain.Ticker, error) {
	out := make(chan *domain.Ticker, 128)

	conn, _, err := websocket.Dial(ctx, "wss://api.gateio.ws/ws/v4/", nil)
	if err != nil {
		return nil, fmt.Errorf("gateio dial: %w", err)
	}
	g.mu.Lock()
	g.conn = conn
	g.mu.Unlock()

	sub := gateioSubMsg{
		Time:    time.Now().Unix(),
		Channel: "spot.tickers",
		Event:   "subscribe",
		Payload: g.symbols,
	}
	subJSON, _ := json.Marshal(sub)
	if err := conn.Write(ctx, websocket.MessageText, subJSON); err != nil {
		conn.Close(websocket.StatusNormalClosure, "")
		return nil, fmt.Errorf("gateio subscribe: %w", err)
	}

	g.log.Info().Int("symbols", len(g.symbols)).Msg("gateio connected and subscribed")
	go g.readLoop(ctx, out)
	go g.pingLoop(ctx)
	return out, nil
}

func (g *GateIOProvider) readLoop(ctx context.Context, out chan<- *domain.Ticker) {
	defer func() {
		g.mu.Lock()
		if g.conn != nil {
			g.conn.Close(websocket.StatusNormalClosure, "done")
		}
		g.mu.Unlock()
		close(out)
	}()

	for {
		_, msg, err := g.conn.Read(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			g.log.Error().Err(err).Msg("read error")
			return
		}

		var raw gateioTickerResp
		if err := json.Unmarshal(msg, &raw); err != nil {
			g.log.Warn().Err(err).Msg("gateio unmarshal failed")
			continue
		}

		if raw.Channel != "spot.tickers" || raw.Event != "update" {
			continue
		}

		var tickers []gateioTickerData
		if err := json.Unmarshal(raw.Result, &tickers); err != nil {
			var single gateioTickerData
			if err := json.Unmarshal(raw.Result, &single); err != nil {
				continue
			}
			tickers = []gateioTickerData{single}
		}

		for _, t := range tickers {
			tick := parseGateIOTicker(t)
			if tick != nil {
				select {
				case out <- tick:
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

func (g *GateIOProvider) pingLoop(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.mu.Lock()
			conn := g.conn
			g.mu.Unlock()
			if conn != nil {
				ping := map[string]interface{}{
					"time":    time.Now().Unix(),
					"channel": "spot.ping",
				}
				msg, _ := json.Marshal(ping)
				if err := conn.Write(ctx, websocket.MessageText, msg); err != nil {
					g.log.Error().Err(err).Msg("ping failed")
					return
				}
			}
		}
	}
}

func (g *GateIOProvider) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.conn != nil {
		return g.conn.Close(websocket.StatusNormalClosure, "shutdown")
	}
	return nil
}

func parseGateIOTicker(t gateioTickerData) *domain.Ticker {
	price := parseFloat(t.Last)
	high := parseFloat(t.High24h)
	low := parseFloat(t.Low24h)
	vol := parseFloat(t.BaseVolume)
	change := parseFloat(t.ChangePercentage)
	if price == 0 {
		return nil
	}
	return &domain.Ticker{
		Exchange:  domain.ExchangeGateIO,
		Symbol:    strings.ReplaceAll(t.CurrencyPair, "_", "-"),
		Price:     price,
		High24h:   high,
		Low24h:    low,
		Volume24h: vol,
		Change24h: change,
		UpdatedAt: time.Now(),
	}
}
