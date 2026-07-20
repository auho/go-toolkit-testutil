package mysql

import (
	"strings"
	"testing"
)

func TestLoadDSN(t *testing.T) {
	t.Run("DSN with dbname and params", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)/db?charset=utf8mb4&parseTime=True&loc=Local")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		if !strings.Contains(dsn, "/mydb?") {
			t.Errorf("DSN %q does not contain %q", dsn, "/mydb?")
		}
		if !strings.Contains(dsn, "charset=utf8mb4") {
			t.Errorf("DSN %q does not preserve params", dsn)
		}
	})

	t.Run("DSN with params only", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		if !strings.Contains(dsn, "/mydb?") {
			t.Errorf("DSN %q does not contain %q", dsn, "/mydb?")
		}
		if !strings.Contains(dsn, "charset=utf8mb4") {
			t.Errorf("DSN %q does not preserve params", dsn)
		}
	})

	t.Run("DSN with dbname only", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)/db")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		if !strings.HasSuffix(dsn, "/mydb") {
			t.Errorf("DSN %q does not end with %q", dsn, "/mydb")
		}
	})

	t.Run("DSN with no dbname and no params", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		if !strings.HasSuffix(dsn, "/mydb") {
			t.Errorf("DSN %q does not end with %q", dsn, "/mydb")
		}
	})

	t.Run("env var not set", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "")
		_, err := LoadDSN("mydb")
		if err == nil {
			t.Fatal("LoadDSN expected error when env var not set, got nil")
		}
	})
}
