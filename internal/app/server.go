package app

import (
	"api/internal/core/config"
	"api/internal/core/connection/pg"
	"api/internal/core/connection/redis"
	"api/internal/core/utils"
	"api/internal/modules"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func RunServer(ctx context.Context) error {
	// cfg
	cfg := config.LoadConfig()
	env, err := config.LoadEnv()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// db
	dbCfg := config.LoadDBConfig(env.DbUrl)
	dbPool, poolErr := pg.Connect(ctx, dbCfg)
	if poolErr != nil {
		return fmt.Errorf("run server: connect db: %w", poolErr)
	}
	defer dbPool.Close()

	// redis
	redisCfg := config.LoadRedisConfig(env.RedisURL)
	redisPool, redisErr := redis.Connect(ctx, redisCfg)
	if redisErr != nil {
		return fmt.Errorf("run server: connect redis: %w", redisErr)
	}
	defer redisPool.Close()

	// routes
	mux := http.NewServeMux()
	modules.RegisterModules(mux, dbPool, redisPool)

	addr := env.HTTPAddr
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	// start, catch, shutdown
	errCh := make(chan error, 1)
	utils.Go("http-server", func() {
		defer close(errCh)

		slog.Info("starting HTTP server", "addr", addr, "env", env.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen and serve: %w", err)
		}
	})

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received, stopping server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown: %w", err)
		}

		slog.Info("server stopped gracefully")
		return nil

	case err := <-errCh:
		return err
	}
}
