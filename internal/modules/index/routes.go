package module_index

import (
	"api/internal/core/utils"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func RegisterModule(
	mux *http.ServeMux,
	dbPool *pgxpool.Pool,
	redisPool *redis.Client,
) {
	repo := newRepository(dbPool, redisPool)
	svc := newService(repo)
	ctrl := newController(svc)

	utils.HandleRoute(
		mux,
		"GET /health",
		[]utils.Middleware{},
		ctrl.health,
	)
}
