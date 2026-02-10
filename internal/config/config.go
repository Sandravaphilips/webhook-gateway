package config

import (
	"errors"
	"os"
)

type Config struct {
	WebhookSecret string
	UpstreamURL   string
	Port          string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		WebhookSecret: os.Getenv("WEBHOOK_SECRET"),
		UpstreamURL:   os.Getenv("UPSTREAM_URL"),
		Port:          os.Getenv("PORT"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if cfg.WebhookSecret == "" {
		return nil, errors.New("Configuration error: WEBHOOK_SECRET is not set")
	}

	if cfg.UpstreamURL == "" {
		return nil, errors.New("Configuration error: UPSTREAM_URL is not set")
	}

	return cfg, nil
}
