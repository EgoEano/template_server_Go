package module_index

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func newRepository(
	dbPool *pgxpool.Pool,
	redisPool *redis.Client,
) *repository {
	return &repository{
		dbPool:    dbPool,
		redisPool: redisPool,
	}
}

func (r *repository) healthDB(ctx context.Context) (bool, error) {
	if r == nil || r.dbPool == nil {
		return false, fmt.Errorf("repository db pool is nil")
	}

	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var ok int
	if err := r.dbPool.QueryRow(checkCtx, "SELECT 1").Scan(&ok); err != nil {
		return false, fmt.Errorf("health check query failed: %w", err)
	}

	return ok == 1, nil
}

func (r *repository) healthRedis(ctx context.Context) (bool, error) {
	if r == nil || r.redisPool == nil {
		return false, fmt.Errorf("repository redis pool is nil")
	}

	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := r.redisPool.Ping(checkCtx).Err(); err != nil {
		return false, fmt.Errorf("redis ping: %w", err)
	}

	return true, nil
}
