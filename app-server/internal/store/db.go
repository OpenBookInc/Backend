package store

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, host, port, database, user, password, sslKeyPath string) (*Store, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		user, password, host, port, database)

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Configure TLS if a key path is provided
	if sslKeyPath != "" {
		caCert, err := os.ReadFile(sslKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read SSL certificate from %s: %w", sslKeyPath, err)
		}

		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("failed to parse SSL certificate from %s", sslKeyPath)
		}

		config.ConnConfig.TLSConfig = &tls.Config{
			RootCAs:    caCertPool,
			ServerName: host,
		}

		connString += "?sslmode=verify-full"
		config, err = pgxpool.ParseConfig(connString)
		if err != nil {
			return nil, fmt.Errorf("failed to parse database config with SSL: %w", err)
		}
		config.ConnConfig.TLSConfig = &tls.Config{
			RootCAs:    caCertPool,
			ServerName: host,
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}
