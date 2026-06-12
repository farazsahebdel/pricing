# Pricing Service — Architecture

## Overview

Real-time cryptocurrency price aggregator. Connects to Binance, KuCoin, and Gate.io via WebSocket, persists prices to PostgreSQL, and exposes data via GraphQL (queries + real-time subscriptions).

---

## System Diagram

```mermaid
graph TB
    subgraph "Exchange Layer"
        BIN["Binance WS<br/>wss://stream.binance.com:9443"]
        KUC["KuCoin WS<br/>wss://ws-api.kucoin.com"]
        GATE["Gate.io WS<br/>wss://ws.gate.io/v4/"]
    end

    subgraph "Provider Layer"
        BP["BinanceProvider<br/>internal/provider/binance.go"]
        KP["KuCoinProvider<br/>internal/provider/kucoin.go"]
        GP["GateIOProvider<br/>internal/provider/gateio.go"]
    end

    subgraph "Aggregation Layer"
        MGR["Manager<br/>internal/provider/manager.go<br/>Fan-in goroutines"]
        HUB["Hub<br/>internal/provider/hub.go<br/>Pub/Sub fan-out"]
    end

    subgraph "Storage Layer"
        DB_WRITER["DB Writer<br/>cmd/server/main.go:writeTickersLoop<br/>Throttled (1/s per symbol)"]
        REPO["Repository<br/>internal/repository/ticker.go<br/>PostgreSQL (pgx)"]
        PG[("PostgreSQL 16<br/>tickers table")]
    end

    subgraph "API Layer"
        RESOLVERS["GraphQL Resolvers<br/>internal/delivery/graphql/"]
        GQL_SRV["gqlgen HTTP Handler<br/>:8080/query"]
        PLAYGROUND["GraphQL Playground<br/>:8080/"]
    end

    subgraph "Clients"
        CLI["HTTP Clients<br/>curl, Apollo, etc."]
    end

    BIN -->|"24hrTicker stream"| BP
    KUC -->|"/market/ticker stream"| KP
    GATE -->|"spot.tickers stream"| GP

    BP -->|"chan *domain.Ticker"| MGR
    KP -->|"chan *domain.Ticker"| MGR
    GP -->|"chan *domain.Ticker"| MGR

    MGR -->|"fan-in"| HUB

    HUB -->|"Subscribe()"| DB_WRITER
    HUB -->|"Subscribe()"| RESOLVERS

    DB_WRITER -->|"UpsertTicker()"| REPO
    REPO -->|"SQL"| PG

    RESOLVERS -->|"GetTickers / GetTicker"| REPO
    RESOLVERS --> GQL_SRV
    PLAYGROUND --> GQL_SRV
    GQL_SRV -->|"HTTP"| CLI
```

---

## Data Flow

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

### Startup Sequence

1. Load config from env vars (`pkg/config`)
2. Connect to PostgreSQL, run migrations (`internal/repository/migrate.go`)
3. Create providers for Binance, KuCoin, Gate.io
4. Create Manager → starts all providers concurrently via `Start(ctx)`
5. Each provider:
   - Opens WebSocket connection
   - Subscribes to ticker streams for configured symbols
   - Sends parsed `*domain.Ticker` to its output channel
6. Manager merges all provider channels into one fan-in
7. Hub publishes all ticks to subscribers
8. DB Writer goroutine subscribes → throttles writes (1/s per exchange:symbol) → upserts to PostgreSQL
9. GraphQL server starts on `:8080`

### Runtime Data

- **Ticker received** (every ~100-1000ms per exchange)
- **Hub publishes** to all subscriber channels (non-blocking, drops slow consumers)
- **DB Writer** throttles: max 1 write per `exchange:symbol` per second
- **GraphQL Subscriptions** receive real-time ticks per client (with optional exchange/symbol filter)
- **GraphQL Queries** read latest state from PostgreSQL

---

## Project Structure

```
pricing/
├── cmd/server/main.go              # Entry point, wiring
├── internal/
│   ├── domain/
│   │   └── ticker.go               # Ticker entity, Exchange type
│   ├── provider/
│   │   ├── interface.go            # Provider interface
│   │   ├── manager.go              # Fan-in manager
│   │   ├── hub.go                  # Pub/sub hub for subscriptions
│   │   ├── binance.go              # Binance WS client
│   │   ├── kucoin.go               # KuCoin WS client (+ REST auth)
│   │   ├── gateio.go               # Gate.io WS client
│   │   └── utils.go                # parseFloat helper
│   ├── repository/
│   │   ├── ticker.go               # PostgreSQL repository (pgx)
│   │   ├── migrate.go              # Embedded SQL migrations
│   │   └── migrations/
│   │       ├── 000001_create_tickers.up.sql
│   │       └── 000001_create_tickers.down.sql
│   └── delivery/graphql/
│       ├── schema.graphqls         # GraphQL schema
│       ├── gqlgen.yml              # gqlgen config
│       ├── generated.go            # Generated runtime
│       ├── models_gen.go           # Generated models
│       ├── resolver.go             # Resolver struct
│       └── schema.resolvers.go     # Resolver implementations
├── pkg/
│   ├── config/config.go            # Env-based config (caarlos0/env)
│   └── logger/logger.go            # zerolog setup
├── docs/architecture.md            # This file
├── Dockerfile                      # Multi-stage build
├── docker-compose.yml              # app + postgres
├── Makefile
└── .env.example
```

---

## PostgreSQL Schema

```sql
CREATE TABLE tickers (
    id BIGSERIAL PRIMARY KEY,
    exchange VARCHAR(10) NOT NULL,      -- BINANCE | KUCOIN | GATEIO
    symbol VARCHAR(20) NOT NULL,        -- BTC-USDT, ETH-USDT, SOL-USDT
    price NUMERIC(20, 8) NOT NULL,
    volume_24h NUMERIC(30, 8),
    high_24h NUMERIC(20, 8),
    low_24h NUMERIC(20, 8),
    change_24h NUMERIC(10, 4),          -- percentage
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (exchange, symbol)
);
```

---

## GraphQL API

### Queries

```graphql
# All tickers with optional filters
query {
  prices(exchange: BINANCE, symbol: "BTC-USDT") {
    exchange symbol price volume24h high24h low24h change24h updatedAt
  }
}

# Single ticker
query {
  ticker(exchange: BINANCE, symbol: "BTC-USDT") {
    price volume24h high24h low24h change24h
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
  priceUpdates(exchange: BINANCE, symbol: "BTC-USDT") {
    exchange symbol price change24h updatedAt
  }
}
```

---

## Technology Choices

| Layer | Library | Version | Rationale |
|---|---|---|---|
| WebSocket | `coder/websocket` | v1.8.14 | Actively maintained (Coder), context-based API, Go team recommended |
| GraphQL | `99designs/gqlgen` | v0.17.90 | Schema-first codegen, type-safe, widely adopted |
| PostgreSQL | `jackc/pgx/v5` | v5.10.0 | Most popular PG driver, high performance, actively maintained |
| Migrations | embedded SQL | — | Simple, no extra dependency |
| Logging | `rs/zerolog` | v1.35.1 | Zero-allocation, structured |
| Config | `caarlos0/env/v11` | v11.4.1 | Struct-based env parsing, minimal |
| Container | Docker Compose | — | Multi-service orchestration |

---

## Concurrency Model

```
main goroutine
├── Manager.Start()          — starts provider goroutines
│   ├── BinanceProvider      — readLoop goroutine
│   ├── KuCoinProvider       — readLoop + pingLoop goroutines
│   ├── GateIOProvider       — readLoop + pingLoop goroutines
│   └── Manager.fanOut       — merges all provider channels
├── writeTickersLoop         — DB writer subscriber goroutine
├── GraphQL HTTP             — gqlgen handler (goroutine per request)
│   └── Subscription         — goroutine per subscriber channel
```

Each exchange connection runs independently. If one exchange disconnects, the others continue unaffected.
