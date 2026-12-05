package config

import env "musicshop/internal/platform/config"

type Config struct {
	ListenAddress string
	DatabaseURL   string
	GatewayKey    string
	OrderingKey   string
}

func MustLoad() Config {
	return Config{
		ListenAddress: env.Env("LISTEN_ADDR", ":50052"),
		DatabaseURL:   env.Required("DATABASE_URL"),
		GatewayKey:    env.Required("GATEWAY_RPC_KEY"),
		OrderingKey:   env.Required("ORDERING_RPC_KEY"),
	}
}
