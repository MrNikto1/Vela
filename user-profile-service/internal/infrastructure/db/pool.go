package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/config"
)

func NewPool(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return pool, nil
}
