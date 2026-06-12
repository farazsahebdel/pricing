package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"pricing/internal/domain"

	"github.com/coder/websocket"
	"github.com/rs/zerolog"
)

type kucoinBulletResp struct {
	Code string `json:"code"`
	Data struct {
		Token                string           `json:"token"`
		InstanceServers      []kucoinInstance `json:"instanceServers"`
	} `json:"data"`
}

type kucoinInstance struct {
	Endpoint     string `json:"endpoint"`
	Encrypt      bool   `json:"encrypt"`
	Protocol     string `json:"protocol"`
	PingInterval int    `json:"pingInterval"`
	PingTimeout  int    `json:"pingTimeout"`
}

type kucoinSubMsg struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	Topic          string `json:"topic"`
	PrivateChannel bool   `json:"privateChannel"`
	Response       bool   `json:"response"`
}

type kucoinTickerData struct {
	Sequence    string `json:"sequence"`
	BestAsk     string `json:"bestAsk"`
	Size        string `json:"size"`
	BestBid     string `json:"bestBid"`
	Price       string `json:"price"`
	Time        int64  `json:"time"`
	Volume      string `json:"vol"`
	High        string `json:"high"`
	Low         string `json:"low"`
	ChangePrice string `json:"changePrice"`
	ChangeRate  string `json:"changeRate"`
}

type KuCoinProvider struct {
	name        domain.Exchange
	symbols     []string
	conn        *websocket.Conn
	mu          sync.Mutex
	log         zerolog.Logger
	httpClient  *http.Client
	pingEvery   time.Duration
}

func NewKuCoin(symbols []string, log zerolog.Logger) *KuCoinProvider {
	return &KuCoinProvider{
		name:       domain.ExchangeKuCoin,
		symbols:    symbols,
		log:        log.With().Str("exchange", "kucoin").Logger(),
		httpClient: &http.Client{Timeout: 10 * time.Second},
		pingEvery:  20 * time.Second,
	}
}

func (k *KuCoinProvider) Name() domain.Exchange { return k.name }

func (k *KuCoinProvider) Start(ctx context.Context) (<-chan *domain.Ticker, error) {
	out := make(chan *domain.Ticker, 128)

	token, endpoint, err := k.getWSEndpoint(ctx)
	if err != nil {
		return nil, fmt.Errorf("kucoin ws endpoint: %w", err)
	}

	wsURL := fmt.Sprintf("%s?token=%s", endpoint, token)
	k.log.Info().Str("url", wsURL).Msg("kucoin connecting")
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("kucoin dial: %w", err)
	}
	k.mu.Lock()
	k.conn = conn
	k.mu.Unlock()

	// wait for welcome message before subscribing
	if err := k.waitForWelcome(ctx, conn); err != nil {
		conn.Close(websocket.StatusNormalClosure, "")
		return nil, fmt.Errorf("kucoin welcome: %w", err)
	}

	for _, sym := range k.symbols {
		sub := kucoinSubMsg{
			ID:             fmt.Sprintf("ticker-%s", sym),
			Type:           "subscribe",
			Topic:          fmt.Sprintf("/market/ticker:%s", sym),
			PrivateChannel: false,
			Response:       true,
		}
		msg, _ := json.Marshal(sub)
		if err := conn.Write(ctx, websocket.MessageText, msg); err != nil {
			conn.Close(websocket.StatusNormalClosure, "")
			return nil, fmt.Errorf("kucoin subscribe %s: %w", sym, err)
		}
	}

	k.log.Info().Int("symbols", len(k.symbols)).Msg("kucoin connected and subscribed")
	go k.readLoop(ctx, out)
	go k.pingLoop(ctx)
	return out, nil
}

func (k *KuCoinProvider) waitForWelcome(ctx context.Context, conn *websocket.Conn) error {
	_, msg, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(msg, &raw); err != nil {
		return err
	}
	if raw["type"] != "welcome" {
		return fmt.Errorf("expected welcome, got: %s", string(msg))
	}
	return nil
}

func (k *KuCoinProvider) getWSEndpoint(ctx context.Context) (token, endpoint string, err error) {
	body := `{}`
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.kucoin.com/api/v1/bullet-public",
		bytes.NewReader([]byte(body)))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result kucoinBulletResp
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", err
	}
	if result.Code != "200000" {
		return "", "", fmt.Errorf("kucoin api error: code=%s", result.Code)
	}
	if len(result.Data.InstanceServers) == 0 {
		return "", "", fmt.Errorf("no instance servers")
	}

	server := result.Data.InstanceServers[0]
	if server.PingInterval > 0 {
		k.pingEvery = time.Duration(server.PingInterval) * time.Second
	}
	return result.Data.Token, server.Endpoint, nil
}

func (k *KuCoinProvider) readLoop(ctx context.Context, out chan<- *domain.Ticker) {
	defer func() {
		k.mu.Lock()
		if k.conn != nil {
			k.conn.Close(websocket.StatusNormalClosure, "done")
		}
		k.mu.Unlock()
		close(out)
		k.log.Info().Msg("kucoin read loop exited")
	}()

	for {
		_, msg, err := k.conn.Read(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			k.log.Error().Err(err).Msg("read error")
			return
		}

		var raw map[string]interface{}
		if err := json.Unmarshal(msg, &raw); err != nil {
			continue
		}

		msgType, _ := raw["type"].(string)
		switch msgType {
		case "welcome", "ack", "pong":
			continue
		case "message":
			subj, _ := raw["subject"].(string)
			if subj != "trade.ticker" {
				continue
			}
			symbol := ""
			if topic, ok := raw["topic"].(string); ok {
				parts := strings.SplitN(topic, ":", 2)
				if len(parts) == 2 {
					symbol = parts[1]
				}
			}
			var data kucoinTickerData
			if d, ok := raw["data"].(map[string]interface{}); ok {
				dBytes, _ := json.Marshal(d)
				json.Unmarshal(dBytes, &data)
			}
			tick := parseKuCoinTicker(symbol, data)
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

func (k *KuCoinProvider) pingLoop(ctx context.Context) {
	ticker := time.NewTicker(k.pingEvery / 2)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			k.mu.Lock()
			conn := k.conn
			k.mu.Unlock()
			if conn == nil {
				return
			}
			msg, _ := json.Marshal(map[string]string{
				"id":   fmt.Sprintf("ping-%d", time.Now().UnixMilli()),
				"type": "ping",
			})
			if err := conn.Write(ctx, websocket.MessageText, msg); err != nil {
				k.log.Error().Err(err).Msg("ping failed")
				return
			}
		}
	}
}

func (k *KuCoinProvider) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.conn != nil {
		return k.conn.Close(websocket.StatusNormalClosure, "shutdown")
	}
	return nil
}

func parseKuCoinTicker(symbol string, d kucoinTickerData) *domain.Ticker {
	price := parseFloat(d.Price)
	high := parseFloat(d.High)
	low := parseFloat(d.Low)
	vol := parseFloat(d.Volume)
	change := parseFloat(d.ChangeRate)
	if price == 0 {
		return nil
	}
	changePct := change
	if changePct != 0 && changePct < 1 {
		changePct = change * 100
	}
	return &domain.Ticker{
		Exchange:  domain.ExchangeKuCoin,
		Symbol:    symbol,
		Price:     price,
		High24h:   high,
		Low24h:    low,
		Volume24h: vol,
		Change24h: changePct,
		UpdatedAt: time.Now(),
	}
}
