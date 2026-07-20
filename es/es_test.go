package es

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Run("all env vars set", func(t *testing.T) {
		t.Setenv(envEsAddress, "http://localhost:9200")
		t.Setenv(envEsUsername, "elastic")
		t.Setenv(envEsPassword, "secret")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if cfg.Address != "http://localhost:9200" {
			t.Errorf("Address = %q, want %q", cfg.Address, "http://localhost:9200")
		}
		if cfg.Username != "elastic" {
			t.Errorf("Username = %q, want %q", cfg.Username, "elastic")
		}
		if cfg.Password != "secret" {
			t.Errorf("Password = %q, want %q", cfg.Password, "secret")
		}
	})

	t.Run("address not set", func(t *testing.T) {
		t.Setenv(envEsAddress, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for missing TEST_ES_ADDRESS")
		}
	})
}
