package pg

import (
	t "api/internal/core/types"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(
	ctx context.Context,
	dbCfg *t.DBConfig,
) (*pgxpool.Pool, error) {
	if dbCfg == nil || dbCfg.DbUrl == "" {
		return nil, fmt.Errorf("database config or url is empty")
	}

	poolCfg, err := pgxpool.ParseConfig(dbCfg.DbUrl)
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}

	if dbCfg.MaxConns > 0 {
		poolCfg.MaxConns = dbCfg.MaxConns
	}
	if dbCfg.MaxConnLifetime > 0 {
		poolCfg.MaxConnLifetime = dbCfg.MaxConnLifetime
	}
	if dbCfg.MaxConnIdleTime > 0 {
		poolCfg.MaxConnIdleTime = dbCfg.MaxConnIdleTime
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping error: %w", err)
	}
	slog.Info("postgres connected")

	return pool, nil
}

func QueryAll[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	query string,
	args ...any,
) ([]T, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, err
	}
	return items, nil
}
