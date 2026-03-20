package config

import (
	"strings"

	envloader "github.com/openbook/shared/envloader"
)

type Config struct {
	PGHost     string
	PGPort     string
	PGDatabase string
	PGUser     string
	PGPassword string
	PGKeyPath  string

	SupabaseJWKSURL        string
	SupabaseURL            string
	SupabasePublishableKey string

	CORSAllowedOrigins []string

	ServerPort string

	GatewayHost string
	GatewayPort string
}

func Load() (*Config, error) {
	if err := envloader.LoadEnvFile(""); err != nil {
		return nil, err
	}

	if err := envloader.ValidateRequired([]string{
		"PG_HOST", "PG_PORT", "PG_DATABASE", "PG_USER", "PG_PASSWORD", "PG_KEY_PATH",
		"SUPABASE_URL", "SUPABASE_PUBLISHABLE_KEY",
		"CORS_ALLOWED_ORIGINS", "APP_SERVER_PORT",
		"GATEWAY_HOST", "GATEWAY_PORT",
	}); err != nil {
		return nil, err
	}

	pgHost, _ := envloader.GetEnvAsString("PG_HOST", true)
	pgPort, _ := envloader.GetEnvAsString("PG_PORT", true)
	pgDatabase, _ := envloader.GetEnvAsString("PG_DATABASE", true)
	pgUser, _ := envloader.GetEnvAsString("PG_USER", true)
	pgPassword, _ := envloader.GetEnvAsString("PG_PASSWORD", true)
	pgKeyPath, _ := envloader.GetEnvAsString("PG_KEY_PATH", true)

	supabaseURL, _ := envloader.GetEnvAsString("SUPABASE_URL", true)
	supabasePublishableKey, _ := envloader.GetEnvAsString("SUPABASE_PUBLISHABLE_KEY", true)

	corsOriginsRaw, _ := envloader.GetEnvAsString("CORS_ALLOWED_ORIGINS", true)
	corsAllowedOrigins := strings.Split(corsOriginsRaw, ",")
	for i := range corsAllowedOrigins {
		corsAllowedOrigins[i] = strings.TrimSpace(corsAllowedOrigins[i])
	}

	serverPort, _ := envloader.GetEnvAsString("APP_SERVER_PORT", true)

	gatewayHost, _ := envloader.GetEnvAsString("GATEWAY_HOST", true)
	gatewayPort, _ := envloader.GetEnvAsString("GATEWAY_PORT", true)

	return &Config{
		PGHost:            pgHost,
		PGPort:            pgPort,
		PGDatabase:        pgDatabase,
		PGUser:            pgUser,
		PGPassword:        pgPassword,
		PGKeyPath:         pgKeyPath,
		SupabaseJWKSURL:        supabaseURL + "/auth/v1/.well-known/jwks.json",
		SupabaseURL:            supabaseURL,
		SupabasePublishableKey: supabasePublishableKey,
		CORSAllowedOrigins:    corsAllowedOrigins,
		ServerPort:             serverPort,
		GatewayHost:            gatewayHost,
		GatewayPort:            gatewayPort,
	}, nil
}
