package rabbitmq

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Run("addr not set", func(t *testing.T) {
		t.Setenv(envRabbitmqAddr, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for missing TEST_RABBITMQ_ADDR")
		}
	})

	t.Run("defaults", func(t *testing.T) {
		t.Setenv(envRabbitmqAddr, "localhost:5672")
		t.Setenv(envRabbitmqUsername, "")
		t.Setenv(envRabbitmqPassword, "")
		t.Setenv(envRabbitmqVhost, "")
		t.Setenv(envRabbitmqTLS, "")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if cfg.Addr != "localhost:5672" {
			t.Errorf("Addr = %q, want %q", cfg.Addr, "localhost:5672")
		}
		if cfg.TLS {
			t.Errorf("TLS = true, want false")
		}
	})

	t.Run("all fields set", func(t *testing.T) {
		t.Setenv(envRabbitmqAddr, "rabbitmq.example.com:5673")
		t.Setenv(envRabbitmqUsername, "user")
		t.Setenv(envRabbitmqPassword, "pass")
		t.Setenv(envRabbitmqVhost, "myvhost")
		t.Setenv(envRabbitmqTLS, "true")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if cfg.Addr != "rabbitmq.example.com:5673" {
			t.Errorf("Addr = %q, want %q", cfg.Addr, "rabbitmq.example.com:5673")
		}
		if cfg.Username != "user" {
			t.Errorf("Username = %q, want %q", cfg.Username, "user")
		}
		if cfg.Password != "pass" {
			t.Errorf("Password = %q, want %q", cfg.Password, "pass")
		}
		if cfg.Vhost != "myvhost" {
			t.Errorf("Vhost = %q, want %q", cfg.Vhost, "myvhost")
		}
		if !cfg.TLS {
			t.Errorf("TLS = false, want true")
		}
	})

	t.Run("invalid TLS", func(t *testing.T) {
		t.Setenv(envRabbitmqAddr, "localhost:5672")
		t.Setenv(envRabbitmqTLS, "notabool")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for invalid TEST_RABBITMQ_TLS")
		}
	})
}

func TestURL(t *testing.T) {
	cfg := &Config{
		Addr:     "localhost:5672",
		Username: "user",
		Password: "pass",
		Vhost:    "myvhost",
	}

	got := cfg.URL()
	want := "amqp://user:pass@localhost:5672/myvhost"
	if got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}

func TestURLTLS(t *testing.T) {
	cfg := &Config{
		Addr:     "localhost:5671",
		Username: "user",
		Password: "pass",
		Vhost:    "myvhost",
		TLS:      true,
	}

	got := cfg.URL()
	want := "amqps://user:pass@localhost:5671/myvhost"
	if got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}

func TestURLNoAuth(t *testing.T) {
	cfg := &Config{
		Addr: "localhost:5672",
	}

	got := cfg.URL()
	want := "amqp://localhost:5672"
	if got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}

func TestURLUsernameNoPassword(t *testing.T) {
	cfg := &Config{
		Addr:     "localhost:5672",
		Username: "user",
	}

	got := cfg.URL()
	want := "amqp://user@localhost:5672"
	if got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}

func TestURLWithVhost(t *testing.T) {
	cfg := &Config{
		Addr:     "localhost:5672",
		Username: "user",
		Password: "pass",
	}

	tests := []struct {
		name  string
		vhost string
		want  string
	}{
		{"plain vhost", "myvhost", "amqp://user:pass@localhost:5672/myvhost"},
		{"slash vhost", "/", "amqp://user:pass@localhost:5672/%2F"},
		{"vhost with slash", "my/vhost", "amqp://user:pass@localhost:5672/my%2Fvhost"},
		{"empty vhost", "", "amqp://user:pass@localhost:5672"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfg.URLWithVhost(tt.vhost)
			if got != tt.want {
				t.Errorf("URLWithVhost(%q) = %q, want %q", tt.vhost, got, tt.want)
			}
		})
	}
}
