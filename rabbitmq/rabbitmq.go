package rabbitmq

import (
	"fmt"
	"os"
)

const envRabbitmqURL = "TEST_RABBITMQ_URL"

// Config holds rabbitmq connection configuration for tests.
//
// Environment variables (typically set via testutil.LoadEnv from .env.test):
//   TEST_RABBITMQ_URL=amqp://user:pass@localhost:5672/vhost
type Config struct {
	URL string
}

// LoadConfig reads rabbitmq configuration from environment variables.
// It expects TEST_RABBITMQ_URL to be set (typically via testutil.LoadEnv).
func LoadConfig() (*Config, error) {
	url := os.Getenv(envRabbitmqURL)
	if url == "" {
		return nil, fmt.Errorf("rabbitmq: env var %s not set", envRabbitmqURL)
	}

	return &Config{URL: url}, nil
}
