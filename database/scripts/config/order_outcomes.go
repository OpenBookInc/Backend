package config

import (
	"fmt"
	"os"

	"github.com/openbook/shared/envloader"
)

// OrderOutcomesConfig holds configuration for the order outcomes grading script.
// Only requires database configuration (no external API calls).
type OrderOutcomesConfig struct {
	PGHost     string
	PGPort     string
	PGDatabase string
	PGUser     string
	PGPassword string
	PGKeyPath  string
}

// LoadOrderOutcomesConfigFromFile loads environment variables from the specified file,
// then reads configuration. If envFile is empty, it will load from .env in the
// current directory (required). Validates that all required configuration variables are set.
func LoadOrderOutcomesConfigFromFile(envFile string) (*OrderOutcomesConfig, error) {
	if err := envloader.LoadEnvFile(envFile); err != nil {
		return nil, err
	}

	cfg := LoadOrderOutcomesConfig()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadOrderOutcomesConfig reads order outcomes configuration from environment variables.
// This does not load any .env files - use LoadOrderOutcomesConfigFromFile for that.
func LoadOrderOutcomesConfig() *OrderOutcomesConfig {
	return &OrderOutcomesConfig{
		PGHost:     os.Getenv("PG_HOST"),
		PGPort:     os.Getenv("PG_PORT"),
		PGDatabase: os.Getenv("PG_DATABASE"),
		PGUser:     os.Getenv("PG_USER"),
		PGPassword: os.Getenv("PG_PASSWORD"),
		PGKeyPath:  os.Getenv("PG_KEY_PATH"),
	}
}

// Validate checks that all required order outcomes configuration fields are set.
func (c *OrderOutcomesConfig) Validate() error {
	if c.PGHost == "" {
		return fmt.Errorf("missing required environment variable: PG_HOST")
	}
	if c.PGPort == "" {
		return fmt.Errorf("missing required environment variable: PG_PORT")
	}
	if c.PGDatabase == "" {
		return fmt.Errorf("missing required environment variable: PG_DATABASE")
	}
	if c.PGUser == "" {
		return fmt.Errorf("missing required environment variable: PG_USER")
	}
	if c.PGPassword == "" {
		return fmt.Errorf("missing required environment variable: PG_PASSWORD")
	}
	if c.PGKeyPath == "" {
		return fmt.Errorf("missing required environment variable: PG_KEY_PATH")
	}

	return nil
}
