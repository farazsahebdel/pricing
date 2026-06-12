package config

import "github.com/caarlos0/env/v11"

type Config struct {
	HTTPPort      string `env:"HTTP_PORT" envDefault:"8080"`
	DBHost        string `env:"DB_HOST" envDefault:"localhost"`
	DBPort        string `env:"DB_PORT" envDefault:"5432"`
	DBUser        string `env:"DB_USER" envDefault:"pricing"`
	DBPassword    string `env:"DB_PASSWORD" envDefault:"pricing"`
	DBName        string `env:"DB_NAME" envDefault:"pricing"`
	DBSSLMode     string `env:"DB_SSLMODE" envDefault:"disable"`
	Symbols       string `env:"SYMBOLS" envDefault:"BTCUSDT,ETHUSDT,SOLUSDT"`
	LogLevel      string `env:"LOG_LEVEL" envDefault:"info"`
}

func Load() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
