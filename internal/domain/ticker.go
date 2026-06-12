package domain

import "time"

type Exchange string

const (
	ExchangeBinance Exchange = "BINANCE"
	ExchangeKuCoin  Exchange = "KUCOIN"
	ExchangeGateIO  Exchange = "GATEIO"
)

var AllExchanges = []Exchange{ExchangeBinance, ExchangeKuCoin, ExchangeGateIO}

type Ticker struct {
	Exchange  Exchange  `json:"exchange"`
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Volume24h float64   `json:"volume24h"`
	High24h   float64   `json:"high24h"`
	Low24h    float64   `json:"low24h"`
	Change24h float64   `json:"change24h"`
	UpdatedAt time.Time `json:"updatedAt"`
}
