package kafka

import (
	"fmt"
	"os"
	"strings"
)

const (
	envKafkaBrokers  = "TEST_KAFKA_BROKERS"
	envKafkaUsername = "TEST_KAFKA_USERNAME"
	envKafkaPassword = "TEST_KAFKA_PASSWORD"
)

// Config holds kafka connection configuration for tests.
//
// Environment variables (typically set via testutil.LoadEnv from .env.test):
//   TEST_KAFKA_BROKERS=localhost:9092,localhost:9093
//   TEST_KAFKA_USERNAME=elastic
//   TEST_KAFKA_PASSWORD=secret
type Config struct {
	Brokers  []string
	Username string
	Password string
}

// LoadConfig reads kafka configuration from environment variables.
// It expects TEST_KAFKA_BROKERS to be set (typically via testutil.LoadEnv).
// Username and Password are optional; when set, they enable SASL authentication.
func LoadConfig() (*Config, error) {
	brokersStr := os.Getenv(envKafkaBrokers)
	if brokersStr == "" {
		return nil, fmt.Errorf("kafka: env var %s not set", envKafkaBrokers)
	}

	brokers := parseBrokers(brokersStr)
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka: no valid brokers in %s", envKafkaBrokers)
	}

	return &Config{
		Brokers:  brokers,
		Username: os.Getenv(envKafkaUsername),
		Password: os.Getenv(envKafkaPassword),
	}, nil
}

// parseBrokers splits a comma-separated broker list, trims whitespace, and
// filters out empty entries.
func parseBrokers(s string) []string {
	parts := strings.Split(s, ",")
	brokers := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			brokers = append(brokers, p)
		}
	}
	return brokers
}
