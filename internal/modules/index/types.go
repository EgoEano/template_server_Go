package module_index

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type controller struct {
	svc *service
}
type service struct {
	repo *repository
}
type repository struct {
	dbPool    *pgxpool.Pool
	redisPool *redis.Client
}

type healthData struct {
	Server string `json:"server"`
	DB     string `json:"db"`
	Redis  string `json:"redis"`
}
