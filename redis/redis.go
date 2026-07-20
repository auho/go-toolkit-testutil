package redis

import (
	"fmt"
	"os"
	"strconv"
)

const (
	envRedisAddr     = "TEST_REDIS_ADDR"
	envRedisPassword = "TEST_REDIS_PASSWORD"
	envRedisDB       = "TEST_REDIS_DB"
)

// Config holds redis connection configuration for tests.
//
// Environment variables (typically set via testutil.LoadEnv from .env.test):
//   TEST_REDIS_ADDR=localhost:6379
//   TEST_REDIS_PASSWORD=secret
//   TEST_REDIS_DB=0
type Config struct {
	Addr     string
	Password string
	DB       int
}

// LoadConfig reads redis configuration from environment variables.
// It expects TEST_REDIS_ADDR to be set (typically via testutil.LoadEnv).
// TEST_REDIS_PASSWORD and TEST_REDIS_DB are optional.
func LoadConfig() (*Config, error) {
	addr := os.Getenv(envRedisAddr)
	if addr == "" {
		return nil, fmt.Errorf("redis: env var %s not set", envRedisAddr)
	}

	cfg := &Config{
		Addr:     addr,
		Password: os.Getenv(envRedisPassword),
	}

	if dbStr := os.Getenv(envRedisDB); dbStr != "" {
		db, err := strconv.Atoi(dbStr)
		if err != nil {
			return nil, fmt.Errorf("redis: parse %s %q: %w", envRedisDB, dbStr, err)
		}
		cfg.DB = db
	}

	return cfg, nil
}
