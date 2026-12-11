package module_index

import (
	"context"
	"log/slog"
)

func statusFromBool(ok bool) string {
	if ok {
		return "ok"
	}
	return "down"
}

func newService(repo *repository) *service {
	return &service{repo: repo}
}

func (s *service) health(ctx context.Context) healthData {
	okDB, errDB := s.repo.healthDB(ctx)
	okRd, errRd := s.repo.healthRedis(ctx)

	if errDB != nil {
		slog.ErrorContext(ctx, "healthcheck db failed", "err", errDB)
	}
	if errRd != nil {
		slog.ErrorContext(ctx, "healthcheck redis failed", "err", errRd)
	}

	return healthData{
		Server: "ok",
		DB:     statusFromBool(okDB),
		Redis:  statusFromBool(okRd),
	}
}
