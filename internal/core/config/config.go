package config

import (
	t "api/internal/core/types"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

func LoadEnv() (*t.Env, error) {
	var errs []error

	dbHost := reqString("DB_HOST", &errs)
	dbPort := reqString("DB_PORT", &errs)
	dbUser := reqString("POSTGRES_USER", &errs)
	dbPass := reqString("POSTGRES_PASSWORD", &errs)
	dbName := reqString("POSTGRES_DB", &errs)
	dbSSL := strWithDefault("DB_SSLMODE", "disable")

	redisHost := reqString("REDIS_HOST", &errs)
	redisPort := reqString("REDIS_PORT", &errs)
	redisHasPass := strWithDefault("REDIS_HAS_PASSWORD", "false")
	redisPass := strWithDefault("REDIS_PASSWORD", "")
	redisDB := strWithDefault("REDIS_DB", "0")

	pgQ := url.Values{}
	pgQ.Set("sslmode", dbSSL)

	pgURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(dbUser, dbPass),
		Host:     net.JoinHostPort(dbHost, dbPort),
		Path:     "/" + strings.TrimPrefix(dbName, "/"),
		RawQuery: pgQ.Encode(),
	}

	rURL := url.URL{
		Scheme: "redis",
		Host:   net.JoinHostPort(redisHost, redisPort),
		Path:   "/" + redisDB,
	}
	if redisHasPass == "true" && redisPass != "" {
		rURL.User = url.UserPassword("", redisPass)
	}

	env := &t.Env{
		Env: reqString("APP_ENV", &errs),

		HTTPAddr: reqString("HTTP_ADDR", &errs),
		DbUrl:    pgURL.String(),
		RedisURL: rURL.String(),
	}

	switch env.Env {
	case "development", "production", "test":
		fmt.Printf("env found in mode: %s", env.Env)
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be development, production, or test (got %q)", env.Env))
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return env, nil
}

func LoadConfig() *t.Config {
	cfg := &t.Config{
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return cfg
}

func LoadDBConfig(Url string) *t.DBConfig {
	cfg := &t.DBConfig{
		DbUrl:           Url,
		MaxConns:        10,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	}

	return cfg
}

func LoadRedisConfig(Url string) *t.RedisConfig {
	cfg := &t.RedisConfig{
		URL: Url,
	}

	return cfg
}

func reqString(key string, errs *[]error) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		*errs = append(*errs, fmt.Errorf("%s is required", key))
		return ""
	}

	return v
}

// func intWithDefault(key string, def int, errs *[]error) int {
// 	raw := strings.TrimSpace(os.Getenv(key))
// 	if raw == "" {
// 		return def
// 	}

// 	n, err := strconv.Atoi(raw)
// 	if err != nil {
// 		*errs = append(*errs, fmt.Errorf("%s must be an integer: %w", key, err))
// 		return def
// 	}

// 	return n
// }

func strWithDefault(key string, def string) string {
	str := strings.TrimSpace(os.Getenv(key))
	if str == "" {
		return def
	}

	return str
}

// func csvList(key string) []string {
// 	raw := strings.TrimSpace(os.Getenv(key))
// 	if raw == "" {
// 		return nil
// 	}
// 	parts := strings.Split(raw, ",")
// 	out := make([]string, 0, len(parts))

// 	for _, p := range parts {
// 		if item := strings.TrimSpace(p); item != "" {
// 			out = append(out, item)
// 		}
// 	}

// 	return out
// }

// func csvWithDefault(key string, def []string) []string {
// 	raw := strings.TrimSpace(os.Getenv(key))
// 	if raw == "" {
// 		return def
// 	}
// 	parts := strings.Split(raw, ",")
// 	out := make([]string, 0, len(parts))

// 	for _, p := range parts {
// 		if item := strings.TrimSpace(p); item != "" {
// 			out = append(out, item)
// 		}
// 	}

// 	return out
// }
