package config

import "os"

type Config struct {
	TomTomAPIKey string
	DatabaseURL  string
	Port         string
}

func Load() (*Config, error) {
	cfg := &Config{
		TomTomAPIKey: os.Getenv("TOMTOM_API_KEY"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		Port:         os.Getenv("PORT"),
	}
	return cfg, nil
}
