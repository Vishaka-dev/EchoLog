package database

import (
	"context"
	"fmt"
	"github.com/Vishaka-dev/EchoLog/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"net"
	"net/url"
	"time"
)

func Connect(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	databaseURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.PostgresUser, cfg.PostgresPassword),
		Host:   net.JoinHostPort(cfg.PostgresHost, cfg.PostgresPort),
		Path:   cfg.PostgresDB,
	}
	poolConfig, err := pgxpool.ParseConfig(databaseURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to aprse database confuration: %w", err)
	}

	// connection pool limits
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database connection pool: %w", err)
	}

	// reachability verificcation
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to PostgresSQL: %w", err)
	}
	return pool, nil
}
