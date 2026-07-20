package mysql

import (
	"strings"
	"testing"
)

func TestLoadDSN(t *testing.T) {
	t.Run("valid DSN with trailing slash", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)/")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		if !strings.HasSuffix(dsn, "mydb") {
			t.Errorf("DSN %q does not end with %q", dsn, "mydb")
		}
	})

	t.Run("valid DSN without trailing slash", func(t *testing.T) {
		t.Setenv(envMysqlDSN, "root:pass@tcp(localhost:3306)")
		dsn, err := LoadDSN("mydb")
		if err != nil {
			t.Fatalf("LoadDSN returned error: %v", err)
		}
		// Verify slash was inserted before dbName.
		if !strings.Contains(dsn, "/mydb") {
			t.Errorf("DSN %q does not contain %q", dsn, "/mydb")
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
