package database

import (
	"context"
	"fmt"
	"time"

	"errors"
	"github.com/AjaySusanth/campushub/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

func New(cfg config.DBConfig) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database configuration: %w", sanitizeError(err, cfg.Password))
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool for %s: %w", cfg.RedactedDSN(), sanitizeError(err, cfg.Password))
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database at %s: %w", cfg.RedactedDSN(), sanitizeError(err, cfg.Password))
	}

	return pool, nil
}

func sanitizeError(err error, password string) error {
	if err == nil || password == "" {
		return err
	}
	if strings.Contains(err.Error(), password) {
		return errors.New(strings.ReplaceAll(err.Error(), password, "xxxxx"))
	}
	return err
}
