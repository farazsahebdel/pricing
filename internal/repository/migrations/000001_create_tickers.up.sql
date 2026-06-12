CREATE TABLE IF NOT EXISTS tickers (
    id BIGSERIAL PRIMARY KEY,
    exchange VARCHAR(10) NOT NULL,
    symbol VARCHAR(20) NOT NULL,
    price NUMERIC(20, 8) NOT NULL,
    volume_24h NUMERIC(30, 8),
    high_24h NUMERIC(20, 8),
    low_24h NUMERIC(20, 8),
    change_24h NUMERIC(10, 4),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (exchange, symbol)
);

CREATE INDEX IF NOT EXISTS idx_tickers_exchange_symbol ON tickers (exchange, symbol);
CREATE INDEX IF NOT EXISTS idx_tickers_updated_at ON tickers (updated_at DESC);
