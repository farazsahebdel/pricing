package domain

import (
	"testing"
	"time"
)

func TestTickerFields(t *testing.T) {
	now := time.Now()
	ticker := Ticker{
		Exchange:  ExchangeBinance,
		Symbol:    "BTCUSDT",
		Price:     50000.00,
		Volume24h: 1000.5,
		High24h:   51000.00,
		Low24h:    49000.00,
		Change24h: 1.25,
		UpdatedAt: now,
	}

	if ticker.Exchange != ExchangeBinance {
		t.Errorf("expected BINANCE, got %s", ticker.Exchange)
	}
	if ticker.Symbol != "BTCUSDT" {
		t.Errorf("expected BTCUSDT, got %s", ticker.Symbol)
	}
	if ticker.Price != 50000.00 {
		t.Errorf("expected 50000.00, got %f", ticker.Price)
	}
}

func TestAllExchanges(t *testing.T) {
	if len(AllExchanges) != 3 {
		t.Errorf("expected 3 exchanges, got %d", len(AllExchanges))
	}

	names := map[Exchange]bool{
		ExchangeBinance: false,
		ExchangeKuCoin:  false,
		ExchangeGateIO:  false,
	}

	for _, e := range AllExchanges {
		if _, ok := names[e]; !ok {
			t.Errorf("unexpected exchange: %s", e)
		}
		names[e] = true
	}

	for name, found := range names {
		if !found {
			t.Errorf("exchange %s not in AllExchanges", name)
		}
	}
}

func TestExchangeString(t *testing.T) {
	tests := []struct {
		e    Exchange
		want string
	}{
		{ExchangeBinance, "BINANCE"},
		{ExchangeKuCoin, "KUCOIN"},
		{ExchangeGateIO, "GATEIO"},
	}
	for _, tt := range tests {
		if string(tt.e) != tt.want {
			t.Errorf("got %s, want %s", tt.e, tt.want)
		}
	}
}
