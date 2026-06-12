package provider

import (
	"testing"

	"pricing/internal/domain"
)

func TestParseFloat(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"50000.00", 50000.00},
		{"0.001", 0.001},
		{"", 0},
		{"invalid", 0},
		{"-1.5", -1.5},
	}
	for _, tt := range tests {
		got := parseFloat(tt.input)
		if got != tt.want {
			t.Errorf("parseFloat(%q) = %f, want %f", tt.input, got, tt.want)
		}
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		input interface{}
		want  float64
	}{
		{float64(50000), 50000.00},
		{"50000.00", 50000.00},
		{int(100), 100.0},
		{int64(200), 200.0},
		{nil, 0.0},
	}
	for _, tt := range tests {
		got := toFloat64(tt.input)
		if got != tt.want {
			t.Errorf("toFloat64(%v) = %f, want %f", tt.input, got, tt.want)
		}
	}
}

func TestParseBinanceMap(t *testing.T) {
	data := map[string]interface{}{
		"s": "BTCUSDT",
		"c": "50000.00",
		"h": "51000.00",
		"l": "49000.00",
		"v": "1000.5",
		"P": "2.5",
	}

	tick := parseBinanceMap(data)
	if tick == nil {
		t.Fatal("expected non-nil ticker")
	}
	if tick.Exchange != domain.ExchangeBinance {
		t.Errorf("expected BINANCE, got %s", tick.Exchange)
	}
	if tick.Symbol != "BTCUSDT" {
		t.Errorf("expected BTCUSDT, got %s", tick.Symbol)
	}
	if tick.Price != 50000.00 {
		t.Errorf("expected 50000.00, got %f", tick.Price)
	}
	if tick.Change24h != 2.5 {
		t.Errorf("expected 2.5, got %f", tick.Change24h)
	}
}

func TestParseBinanceMapNilOnZeroPrice(t *testing.T) {
	data := map[string]interface{}{
		"s": "BTCUSDT",
		"c": "0",
		"h": "0",
		"l": "0",
		"v": "0",
		"P": "0",
	}
	if tick := parseBinanceMap(data); tick != nil {
		t.Error("expected nil for zero price")
	}
}

func TestParseBinanceMapNilOnEmptySymbol(t *testing.T) {
	data := map[string]interface{}{
		"s": "",
		"c": "50000",
	}
	if tick := parseBinanceMap(data); tick != nil {
		t.Error("expected nil for empty symbol")
	}
}

func TestParseGateIOTicker(t *testing.T) {
	data := gateioTickerData{
		CurrencyPair:    "BTC_USDT",
		Last:            "50000.00",
		High24h:         "51000.00",
		Low24h:          "49000.00",
		BaseVolume:      "1000.5",
		ChangePercentage: "2.5",
	}

	tick := parseGateIOTicker(data)
	if tick == nil {
		t.Fatal("expected non-nil ticker")
	}
	if tick.Exchange != domain.ExchangeGateIO {
		t.Errorf("expected GATEIO, got %s", tick.Exchange)
	}
	if tick.Symbol != "BTC-USDT" {
		t.Errorf("expected BTC-USDT, got %s", tick.Symbol)
	}
	if tick.Price != 50000.00 {
		t.Errorf("expected 50000.00, got %f", tick.Price)
	}
}

func TestParseKuCoinTicker(t *testing.T) {
	data := kucoinTickerData{
		Price:     "50000.00",
		High:      "51000.00",
		Low:       "49000.00",
		Volume:    "1000.5",
		ChangeRate: "0.025",
	}

	tick := parseKuCoinTicker("BTC-USDT", data)
	if tick == nil {
		t.Fatal("expected non-nil ticker")
	}
	if tick.Exchange != domain.ExchangeKuCoin {
		t.Errorf("expected KUCOIN, got %s", tick.Exchange)
	}
	if tick.Symbol != "BTC-USDT" {
		t.Errorf("expected BTC-USDT, got %s", tick.Symbol)
	}
	if tick.Price != 50000.00 {
		t.Errorf("expected 50000.00, got %f", tick.Price)
	}
	if tick.Change24h != 2.5 {
		t.Errorf("expected 2.5 (0.025 * 100), got %f", tick.Change24h)
	}
}

func TestParseKuCoinTickerZeroPrice(t *testing.T) {
	data := kucoinTickerData{
		Price: "0",
	}
	if tick := parseKuCoinTicker("BTC-USDT", data); tick != nil {
		t.Error("expected nil for zero price")
	}
}
