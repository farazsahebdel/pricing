# Pricing

Real-time cryptocurrency price aggregator. Connects to **Binance**, **KuCoin**, and **Gate.io** via WebSocket, persists prices to PostgreSQL, and exposes data via GraphQL (queries + real-time subscriptions).

## Architecture

```
Exchange WS ──> Provider ──> Manager (fan-in) ──> Hub (pub/sub)
                                                      │
                                          ┌───────────┴───────────┐
                                          ▼                       ▼
                                    DB Writer              GraphQL Subscriptions
                                    (1/s throttle)         (per-connection channels)
                                          │                       │
                                          ▼                       ▼
                                    PostgreSQL                HTTP Clients
```

See `docs/architecture.md` for full Mermaid diagrams and data flow details.

## Quick Start

```bash
git clone <repo-url>
cd pricing

# Start everything with Docker
docker compose up --build -d

# Open GraphQL playground
open http://localhost:8080
```

## GraphQL API

### Queries

```graphql
# All prices
query {
  prices {
    exchange symbol price volume24h high24h low24h change24h
  }
}

# Filter by exchange or symbol
query {
  prices(exchange: BINANCE, symbol: "BTCUSDT") {
    price change24h
  }
}

# Single ticker
query {
  ticker(exchange: GATEIO, symbol: "BTC-USDT") {
    price high24h low24h
  }
}

# Available markets
query {
  markets
}
```

### Subscriptions

```graphql
# Real-time price updates (with optional filters)
subscription {
  priceUpdates(exchange: KUCOIN) {
    exchange symbol price change24h updatedAt
  }
}
```

## Configuration

All config via environment variables:

| Variable | Default | Description |
|---|---|---|
| `HTTP_PORT` | `8080` | GraphQL server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `pricing` | PostgreSQL user |
| `DB_PASSWORD` | `pricing` | PostgreSQL password |
| `DB_NAME` | `pricing` | PostgreSQL database |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `SYMBOLS` | `BTC-USDT,ETH-USDT,SOL-USDT` | Trading pairs to track |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |

## Tests

All packages have **unit tests** covering parsing, pub/sub, throttling, configuration, logging, and GraphQL resolvers.

```bash
# Run all tests
make test
go test ./... -v
```

| Package | Tests | What's tested |
|---|---|---|
| `pkg/config` | 2 | Default config values, env var overrides |
| `pkg/logger` | 4 | Valid levels, invalid level fallback, empty string handling |
| `internal/domain` | 3 | Ticker fields, Exchange constants and string formatting |
| `internal/provider` | 11 | Parser functions (Binance map, Gate.io, KuCoin), parseFloat/toFloat64 helpers, Hub pub/sub lifecycle, Manager initialization and stop |
| `internal/repository` | 4 | Invalid DSN handling, embedded migration validation, interface compliance |
| `cmd/server` | 3 | writeTickersLoop: basic ticker delivery, throttle (1/s per key), context cancellation |
| `internal/delivery/graphql` | 5 | Query resolvers: prices, filtered prices, single ticker, markets, not-found handling |

> [!NOTE]
> Repository integration tests (requiring a real PostgreSQL) use build tags. Run with:
> ```bash
> go test -tags=integration ./internal/repository/...
> ```

## Development

```bash
# Run locally (requires PostgreSQL on localhost:5432)
cp .env.example .env
go run ./cmd/server

# Build binary
make build

# Run tests
make test

# Regenerate GraphQL code
make generate
```

## Tech Stack

| Layer | Library | Why |
|---|---|---|
| WebSocket | [`coder/websocket`](https://github.com/coder/websocket) | Context-based, actively maintained |
| GraphQL | [`gqlgen`](https://github.com/99designs/gqlgen) | Schema-first codegen, type-safe |
| PostgreSQL | [`pgx/v5`](https://github.com/jackc/pgx) | High-performance PG driver |
| Config | [`caarlos0/env`](https://github.com/caarlos0/env) | Struct-based env parsing |
| Logging | [`rs/zerolog`](https://github.com/rs/zerolog) | Zero-allocation structured logging |
