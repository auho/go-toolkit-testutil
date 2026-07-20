package es

import (
	"fmt"
	"os"
)

const (
	envEsAddress  = "TEST_ES_ADDRESS"
	envEsUsername = "TEST_ES_USERNAME"
	envEsPassword = "TEST_ES_PASSWORD"
)

// Config holds elasticsearch connection configuration for tests.
//
// Environment variables (typically set via testutil.LoadEnv from .env.test):
//   TEST_ES_ADDRESS=http://localhost:9200
//   TEST_ES_USERNAME=elastic
//   TEST_ES_PASSWORD=secret
type Config struct {
	Address  string
	Username string
	Password string
}

// LoadConfig reads elasticsearch configuration from environment variables.
// It expects TEST_ES_ADDRESS to be set (typically via testutil.LoadEnv).
func LoadConfig() (*Config, error) {
	addr := os.Getenv(envEsAddress)
	if addr == "" {
		return nil, fmt.Errorf("es: env var %s not set", envEsAddress)
	}

	return &Config{
		Address:  addr,
		Username: os.Getenv(envEsUsername),
		Password: os.Getenv(envEsPassword),
	}, nil
}
