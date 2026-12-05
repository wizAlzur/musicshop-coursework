package config

import (
	"time"

	env "musicshop/internal/platform/config"
)

type Config struct {
	ListenAddress     string
	DatabaseURL       string
	GatewayKey        string
	SessionTTL        time.Duration
	BootstrapEmail    string
	BootstrapPassword string
}

func MustLoad() Config {
	cfg := Config{
		ListenAddress:  env.Env("LISTEN_ADDR", ":50051"),
		DatabaseURL:    env.Required("DATABASE_URL"),
		GatewayKey:     env.Required("GATEWAY_RPC_KEY"),
		SessionTTL:     env.Duration("SESSION_TTL", 12*time.Hour),
		BootstrapEmail: env.Env("BOOTSTRAP_ADMIN_EMAIL", ""),
	}
	if cfg.BootstrapEmail != "" {
		cfg.BootstrapPassword = env.Required("BOOTSTRAP_ADMIN_PASSWORD")
	}
	return cfg
}
