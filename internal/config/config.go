package config

import (
	"flag"
	"os"
)

type Config struct {
	StorageType string
	DatabaseURL string
} // ОБЯЗАТЕЛЬНО ПЕРЕСМОТРЕТЬ ФАЙЛ

func Load() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.StorageType, "storage", "inmemory", "storage type: inmemory or postgres")
	flag.StringVar(&cfg.DatabaseURL, "database-url", "", "postgres connection string")
	flag.Parse()
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	}
	return cfg
}
