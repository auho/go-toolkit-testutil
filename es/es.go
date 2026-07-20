package es

import (
	"errors"
	"os"
)

// Config holds elasticsearch connection configuration for tests.
type Config struct {
	Address  string
	Username string
	Password string
}

// LoadConfig reads elasticsearch configuration from environment variables.
// It expects TEST_ES_ADDRESS to be set (typically via testutil.LoadEnv).
func LoadConfig() (*Config, error) {
	addr := os.Getenv("TEST_ES_ADDRESS")
	if addr == "" {
		return nil, errors.New("TEST_ES_ADDRESS is not set")
	}

	return &Config{
		Address:  addr,
		Username: os.Getenv("TEST_ES_USERNAME"),
		Password: os.Getenv("TEST_ES_PASSWORD"),
	}, nil
}
