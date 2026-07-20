package redis

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Run("all env vars set", func(t *testing.T) {
		t.Setenv(envRedisAddr, "localhost:6379")
		t.Setenv(envRedisPassword, "secret")
		t.Setenv(envRedisDB, "0")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig returned error: %v", err)
		}
		if cfg.Addr != "localhost:6379" {
			t.Errorf("Addr = %q, want %q", cfg.Addr, "localhost:6379")
		}
		if cfg.Password != "secret" {
			t.Errorf("Password = %q, want %q", cfg.Password, "secret")
		}
		if cfg.DB != 0 {
			t.Errorf("DB = %d, want %d", cfg.DB, 0)
		}
	})

	t.Run("addr not set", func(t *testing.T) {
		t.Setenv(envRedisAddr, "")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for missing TEST_REDIS_ADDR")
		}
	})

	t.Run("invalid db", func(t *testing.T) {
		t.Setenv(envRedisAddr, "localhost:6379")
		t.Setenv(envRedisDB, "abc")

		_, err := LoadConfig()
		if err == nil {
			t.Fatal("LoadConfig returned nil error, want error for invalid TEST_REDIS_DB")
		}
	})
}
