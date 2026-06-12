package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pricing/internal/delivery/graphql"
	"pricing/internal/provider"
	"pricing/internal/repository"
	"pricing/pkg/config"
	"pricing/pkg/logger"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/rs/zerolog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	log.Info().Msg("starting pricing service")

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	repo, err := repository.NewPostgresRepo(ctx, dsn)
	cancel()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer repo.Close()

	ctx = context.Background()
	if err := repository.RunMigrations(ctx, repo.Pool()); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	symbols := strings.Split(cfg.Symbols, ",")

	providers := []provider.Provider{
		provider.NewBinance(symbols, log),
		provider.NewKuCoin(symbols, log),
		provider.NewGateIO(symbols, log),
	}
	manager := provider.NewManager(log, providers...)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	manager.Start(ctx)
	go writeTickersLoop(ctx, manager.Hub(), repo, log)

	resolver := graphql.NewResolver(repo, manager.Hub(), log)
	schema := graphql.NewExecutableSchema(graphql.Config{Resolvers: resolver})
	srv := handler.NewDefaultServer(schema)

	mux := http.NewServeMux()
	mux.Handle("/", playground.Handler("GraphQL playground", "/query"))
	mux.Handle("/query", srv)

	httpServer := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: mux,
	}

	go func() {
		log.Info().Str("port", cfg.HTTPPort).Msg("HTTP server listening")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	manager.Stop()
	httpServer.Shutdown(shutdownCtx)
	log.Info().Msg("shutdown complete")
}

func writeTickersLoop(ctx context.Context, hub *provider.Hub, repo repository.Repository, log zerolog.Logger) {
	ch := hub.Subscribe()
	defer hub.Unsubscribe(ch)

	throttle := make(map[string]time.Time)

	for {
		select {
		case <-ctx.Done():
			return
		case update, ok := <-ch:
			if !ok {
				return
			}
			key := string(update.Ticker.Exchange) + ":" + update.Ticker.Symbol
			if last, ok := throttle[key]; ok && time.Since(last) < time.Second {
				continue
			}
			throttle[key] = time.Now()

			if err := repo.UpsertTicker(ctx, update.Ticker); err != nil {
				log.Error().Err(err).Str("key", key).Msg("failed to upsert ticker")
			}
		}
	}
}
