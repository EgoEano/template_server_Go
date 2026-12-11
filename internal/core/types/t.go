package t

import "time"

// server
type Env struct {
	Env string

	HTTPAddr string
	DbUrl    string
	RedisURL string
}

type Config struct {
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

type DBConfig struct {
	DbUrl           string
	MaxConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

type RedisConfig struct {
	URL string
}
