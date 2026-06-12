package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != "8080" {
		t.Errorf("expected HTTPPort 8080, got %s", cfg.HTTPPort)
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("expected DBHost localhost, got %s", cfg.DBHost)
	}
	if cfg.DBPort != "5432" {
		t.Errorf("expected DBPort 5432, got %s", cfg.DBPort)
	}
	if cfg.DBUser != "pricing" {
		t.Errorf("expected DBUser pricing, got %s", cfg.DBUser)
	}
	if cfg.DBName != "pricing" {
		t.Errorf("expected DBName pricing, got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "disable" {
		t.Errorf("expected DBSSLMode disable, got %s", cfg.DBSSLMode)
	}
	if cfg.Symbols != "BTCUSDT,ETHUSDT,SOLUSDT" {
		t.Errorf("expected Symbols BTCUSDT,..., got %s", cfg.Symbols)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected LogLevel info, got %s", cfg.LogLevel)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	os.Setenv("HTTP_PORT", "9090")
	os.Setenv("DB_HOST", "pg.example.com")
	os.Setenv("DB_PORT", "15432")
	os.Setenv("DB_USER", "admin")
	os.Setenv("DB_PASSWORD", "secret")
	os.Setenv("DB_NAME", "mydb")
	os.Setenv("DB_SSLMODE", "require")
	os.Setenv("SYMBOLS", "BTCUSDT,ETHUSDT")
	os.Setenv("LOG_LEVEL", "debug")
	defer func() {
		os.Unsetenv("HTTP_PORT")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_NAME")
		os.Unsetenv("DB_SSLMODE")
		os.Unsetenv("SYMBOLS")
		os.Unsetenv("LOG_LEVEL")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != "9090" {
		t.Errorf("expected HTTPPort 9090, got %s", cfg.HTTPPort)
	}
	if cfg.DBHost != "pg.example.com" {
		t.Errorf("expected DBHost pg.example.com, got %s", cfg.DBHost)
	}
	if cfg.DBPort != "15432" {
		t.Errorf("expected DBPort 15432, got %s", cfg.DBPort)
	}
	if cfg.DBUser != "admin" {
		t.Errorf("expected DBUser admin, got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "secret" {
		t.Errorf("expected DBPassword secret, got %s", cfg.DBPassword)
	}
	if cfg.DBName != "mydb" {
		t.Errorf("expected DBName mydb, got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "require" {
		t.Errorf("expected DBSSLMode require, got %s", cfg.DBSSLMode)
	}
	if cfg.Symbols != "BTCUSDT,ETHUSDT" {
		t.Errorf("expected Symbols BTCUSDT,ETHUSDT, got %s", cfg.Symbols)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("expected LogLevel debug, got %s", cfg.LogLevel)
	}
}
