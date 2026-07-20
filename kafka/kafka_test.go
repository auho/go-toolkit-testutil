package kafka

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Run("all env vars set", func(t *testing.T) {
		t.Setenv(envKafkaBrokers, "localhost:9092,localhost:9093")
		t.Setenv(envKafkaUsername, "elastic")
		t.Setenv(envKafkaPassword, "secret")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if len(cfg.Brokers) != 2 {
			t.Fatalf("Brokers len = %d, want 2", len(cfg.Brokers))
		}
		if cfg.Brokers[0] != "localhost:9092" {
			t.Errorf("Brokers[0] = %q, want %q", cfg.Brokers[0], "localhost:9092")
		}
		if cfg.Brokers[1] != "localhost:9093" {
			t.Errorf("Brokers[1] = %q, want %q", cfg.Brokers[1], "localhost:9093")
		}
		if cfg.Username != "elastic" {
			t.Errorf("Username = %q, want %q", cfg.Username, "elastic")
		}
		if cfg.Password != "secret" {
			t.Errorf("Password = %q, want %q", cfg.Password, "secret")
		}
	})

	t.Run("brokers with spaces", func(t *testing.T) {
		t.Setenv(envKafkaBrokers, " localhost:9092 , localhost:9093 ")
		t.Setenv(envKafkaUsername, "")
		t.Setenv(envKafkaPassword, "")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if len(cfg.Brokers) != 2 {
			t.Fatalf("Brokers len = %d, want 2", len(cfg.Brokers))
		}
		if cfg.Brokers[0] != "localhost:9092" {
			t.Errorf("Brokers[0] = %q, want %q", cfg.Brokers[0], "localhost:9092")
		}
		if cfg.Brokers[1] != "localhost:9093" {
			t.Errorf("Brokers[1] = %q, want %q", cfg.Brokers[1], "localhost:9093")
		}
	})

	t.Run("only commas", func(t *testing.T) {
		t.Setenv(envKafkaBrokers, ",,")
		t.Setenv(envKafkaUsername, "")
		t.Setenv(envKafkaPassword, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for no valid brokers")
		}
	})

	t.Run("brokers not set", func(t *testing.T) {
		t.Setenv(envKafkaBrokers, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for missing TEST_KAFKA_BROKERS")
		}
	})

	t.Run("only brokers no SASL", func(t *testing.T) {
		t.Setenv(envKafkaBrokers, "localhost:9092")
		t.Setenv(envKafkaUsername, "")
		t.Setenv(envKafkaPassword, "")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if len(cfg.Brokers) != 1 {
			t.Fatalf("Brokers len = %d, want 1", len(cfg.Brokers))
		}
		if cfg.Brokers[0] != "localhost:9092" {
			t.Errorf("Brokers[0] = %q, want %q", cfg.Brokers[0], "localhost:9092")
		}
		if cfg.Username != "" {
			t.Errorf("Username = %q, want empty", cfg.Username)
		}
		if cfg.Password != "" {
			t.Errorf("Password = %q, want empty", cfg.Password)
		}
	})
}
