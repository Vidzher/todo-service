package core_pg

import (
	"context"
	"fmt"
	"time"

	"github.com/Vidzher/todo-service/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
	OpTimeout time.Duration
}

func NewPool(ctx context.Context, cfg config.Config) (*Pool, error) {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.Pool.User,
		cfg.Pool.Password,
		cfg.Pool.Host,
		cfg.Pool.Port,
		cfg.Pool.DBName,
	)

	pgxCfg, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("parse pgx config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgxCfg)
	if err != nil {
		return nil, fmt.Errorf("create pgxpool:%w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping pgxpool: %w", err)
	}

	return &Pool{
		Pool:      pool,
		OpTimeout: cfg.Pool.Timeout,
	}, nil
}
