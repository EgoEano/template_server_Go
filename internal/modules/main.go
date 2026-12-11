package modules

import (
	module_index "api/internal/modules/index"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func RegisterModules(
	mux *http.ServeMux,
	dbPool *pgxpool.Pool,
	redisPool *redis.Client,
) {
	module_index.RegisterModule(mux, dbPool, redisPool)
}
