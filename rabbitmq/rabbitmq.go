package rabbitmq

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

const (
	envRabbitmqAddr     = "TEST_RABBITMQ_ADDR"
	envRabbitmqUsername = "TEST_RABBITMQ_USERNAME"
	envRabbitmqPassword = "TEST_RABBITMQ_PASSWORD"
	envRabbitmqVhost    = "TEST_RABBITMQ_VHOST"
	envRabbitmqTLS      = "TEST_RABBITMQ_TLS"
)

// Config holds rabbitmq connection configuration for tests.
//
// Environment variables (typically set via testutil.LoadEnv from .env.test):
//
//	TEST_RABBITMQ_ADDR=localhost:5672
//	TEST_RABBITMQ_USERNAME=user
//	TEST_RABBITMQ_PASSWORD=secret
//	TEST_RABBITMQ_VHOST=vhost
//	TEST_RABBITMQ_TLS=false
type Config struct {
	Addr     string
	Username string
	Password string
	Vhost    string
	TLS      bool
}

// LoadConfig reads rabbitmq configuration from environment variables.
// It expects TEST_RABBITMQ_ADDR to be set (typically via testutil.LoadEnv).
// USERNAME, PASSWORD and VHOST are optional. TLS defaults to false.
func LoadConfig() (*Config, error) {
	addr := os.Getenv(envRabbitmqAddr)
	if addr == "" {
		return nil, fmt.Errorf("rabbitmq: env var %s not set", envRabbitmqAddr)
	}

	cfg := &Config{
		Addr:     addr,
		Username: os.Getenv(envRabbitmqUsername),
		Password: os.Getenv(envRabbitmqPassword),
		Vhost:    os.Getenv(envRabbitmqVhost),
	}

	if tlsStr := os.Getenv(envRabbitmqTLS); tlsStr != "" {
		tls, err := strconv.ParseBool(tlsStr)
		if err != nil {
			return nil, fmt.Errorf("rabbitmq: parse %s %q: %w", envRabbitmqTLS, tlsStr, err)
		}
		cfg.TLS = tls
	}

	return cfg, nil
}

// URL generates an amqp/amqps URL using the Vhost from env config.
func (c *Config) URL() string {
	return c.buildURL(c.Vhost)
}

// URLWithVhost generates an amqp/amqps URL with the given vhost, useful
// when vhost is not configured in env or a different vhost is needed at runtime.
func (c *Config) URLWithVhost(vhost string) string {
	return c.buildURL(vhost)
}

// buildURL constructs an amqp/amqps URL. The vhost is percent-encoded so
// that special characters such as "/" are preserved correctly (e.g. the
// default vhost "/" is encoded as "%2F").
func (c *Config) buildURL(vhost string) string {
	scheme := "amqp"
	if c.TLS {
		scheme = "amqps"
	}

	u := &url.URL{
		Scheme: scheme,
		Host:   c.Addr,
	}
	if c.Username != "" {
		if c.Password != "" {
			u.User = url.UserPassword(c.Username, c.Password)
		} else {
			u.User = url.User(c.Username)
		}
	}
	if vhost != "" {
		u.Path = "/" + vhost
		u.RawPath = "/" + url.PathEscape(vhost)
	}

	return u.String()
}
