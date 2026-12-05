package config

import env "musicshop/internal/platform/config"

type Config struct {
	ListenAddress   string
	GatewayKey      string
	IdentityAddress string
	CatalogAddress  string
	OrderingAddress string
	TLSCertFile     string
	TLSKeyFile      string
	WebRoot         string
}

func MustLoad() Config {
	return Config{
		ListenAddress:   env.Env("LISTEN_ADDR", ":8443"),
		GatewayKey:      env.Required("GATEWAY_RPC_KEY"),
		IdentityAddress: env.Required("IDENTITY_ADDR"),
		CatalogAddress:  env.Required("CATALOG_ADDR"),
		OrderingAddress: env.Required("ORDERING_ADDR"),
		TLSCertFile:     env.Required("TLS_CERT_FILE"),
		TLSKeyFile:      env.Required("TLS_KEY_FILE"),
		WebRoot:         env.Env("WEB_ROOT", ""),
	}
}
