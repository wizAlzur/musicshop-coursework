package config

import env "musicshop/internal/platform/config"

type Config struct {
	ListenAddress string
	DatabaseURL   string
	OrderingKey   string
	ProviderURL   string
	ShopID        string
	SecretKey     string
	ReturnURL     string
	RequireTest   bool
}

func MustLoad() Config {
	return Config{
		ListenAddress: env.Env("LISTEN_ADDR", ":50054"),
		DatabaseURL:   env.Required("DATABASE_URL"),
		OrderingKey:   env.Required("ORDERING_RPC_KEY"),
		ProviderURL:   env.Env("YOOKASSA_API_URL", "https://api.yookassa.ru/v3"),
		ShopID:        env.Required("YOOKASSA_SHOP_ID"),
		SecretKey:     env.Required("YOOKASSA_SECRET_KEY"),
		ReturnURL:     env.Required("PAYMENT_RETURN_URL"),
		RequireTest:   env.Bool("REQUIRE_TEST_PAYMENTS", true),
	}
}
