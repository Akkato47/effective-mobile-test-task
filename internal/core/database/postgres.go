package database

import (
	"context"
	"log/slog"

	"go-starter/internal/core/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.DbUrl)
	if err != nil {
		slog.Error("unable to create connection pool", slog.String("error", err.Error()))
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		slog.Error("unable to ping database", slog.String("error", err.Error()))
		pool.Close()
		return nil, err
	}

	slog.Info("connected to PostgreSQL")
	return pool, nil
}
