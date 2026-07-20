package rabbitmq

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Run("url set", func(t *testing.T) {
		t.Setenv(envRabbitmqURL, "amqp://user:pass@localhost:5672/vhost")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if cfg.URL != "amqp://user:pass@localhost:5672/vhost" {
			t.Errorf("URL = %q, want %q", cfg.URL, "amqp://user:pass@localhost:5672/vhost")
		}
	})

	t.Run("url not set", func(t *testing.T) {
		t.Setenv(envRabbitmqURL, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for missing TEST_RABBITMQ_URL")
		}
	})
}
