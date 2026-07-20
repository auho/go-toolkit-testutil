package redis

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// Config holds redis connection configuration for tests.
type Config struct {
	Addr     string
	Password string
	DB       int
}

// LoadConfig reads redis configuration from environment variables.
// It expects TEST_REDIS_ADDR, TEST_REDIS_PASSWORD, TEST_REDIS_DB to be set
// (typically via testutil.LoadEnv).
func LoadConfig() (*Config, error) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		return nil, errors.New("TEST_REDIS_ADDR is not set")
	}

	cfg := &Config{
		Addr:     addr,
		Password: os.Getenv("TEST_REDIS_PASSWORD"),
	}

	if dbStr := os.Getenv("TEST_REDIS_DB"); dbStr != "" {
		db, err := strconv.Atoi(dbStr)
		if err != nil {
			return nil, fmt.Errorf("parse TEST_REDIS_DB %q: %w", dbStr, err)
		}
		cfg.DB = db
	}

	return cfg, nil
}
