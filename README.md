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
