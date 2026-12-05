package config

import (
	"time"

	env "musicshop/internal/platform/config"
)

type Config struct {
	ListenAddress  string
	DatabaseURL    string
	GatewayKey     string
	OrderingKey    string
	CatalogAddress string
	PaymentAddress string
	PollInterval   time.Duration
}

func MustLoad() Config {
	return Config{
		ListenAddress:  env.Env("LISTEN_ADDR", ":50053"),
		DatabaseURL:    env.Required("DATABASE_URL"),
		GatewayKey:     env.Required("GATEWAY_RPC_KEY"),
		OrderingKey:    env.Required("ORDERING_RPC_KEY"),
		CatalogAddress: env.Required("CATALOG_ADDR"),
		PaymentAddress: env.Required("PAYMENT_ADDR"),
		PollInterval:   env.Duration("PAYMENT_POLL_INTERVAL", 2*time.Second),
	}
}
