package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Baocq711/be-dacn/address-service/config"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

var mu sync.Mutex

const (
	MaxConnections  = 20
	MinConnections  = 5
	MaxConnIdleTime = 5 * time.Minute
	MaxConnLifetime = 30 * time.Minute
	PingTimeout     = 5 * time.Second
)

type Config struct {
	Logger *logger.Logger
	Env    *config.Env
}

func New(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	mu.Lock()
	defer mu.Unlock()

	pool, err := newPool(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func CloseDB(pool *pgxpool.Pool) {
	mu.Lock()
	defer mu.Unlock()

	if pool != nil {
		pool.Close()
	}
}

func newPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	dsn := buildDSN(cfg.Env)

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	poolCfg.MaxConns = MaxConnections
	poolCfg.MinConns = MinConnections
	poolCfg.MaxConnIdleTime = MaxConnIdleTime
	poolCfg.MaxConnLifetime = MaxConnLifetime

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, PingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	cfg.Logger.Info("Database connected")
	return pool, nil
}

func buildDSN(env *config.Env) string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		env.DatabaseHost,
		env.DatabaseUser,
		env.DatabasePassword,
		env.DatabaseName,
		env.DatabasePort,
		env.DatabaseSSLMode,
		env.TimeZone,
	)
}
