package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectRoot(t *testing.T) {
	root := ProjectRoot()
	if root == "" {
		t.Fatal("ProjectRoot returned empty string")
	}
	info, err := os.Stat(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("go.mod not found in ProjectRoot %q: %v", root, err)
	}
	if info.IsDir() {
		t.Errorf("go.mod in ProjectRoot %q is a directory", root)
	}
}

func TestGetEnv(t *testing.T) {
	key := "TESTUTIL_GET_ENV_TEST"

	t.Run("set", func(t *testing.T) {
		t.Setenv(key, "somevalue")
		v, err := GetEnv(key)
		if err != nil {
			t.Fatalf("GetEnv returned error for set var: %v", err)
		}
		if v != "somevalue" {
			t.Errorf("expected %q, got %q", "somevalue", v)
		}
	})

	t.Run("unset", func(t *testing.T) {
		orig, hadOrig := os.LookupEnv(key)
		os.Unsetenv(key)
		t.Cleanup(func() {
			if hadOrig {
				os.Setenv(key, orig)
			}
		})
		_, err := GetEnv(key)
		if err == nil {
			t.Errorf("expected error for unset var, got nil")
		}
	})
}

func TestMustGetEnv(t *testing.T) {
	key := "TESTUTIL_MUST_GET_ENV_TEST"

	t.Run("set", func(t *testing.T) {
		t.Setenv(key, "somevalue")
		v := MustGetEnv(key)
		if v != "somevalue" {
			t.Errorf("expected %q, got %q", "somevalue", v)
		}
	})

	t.Run("unset_panics", func(t *testing.T) {
		orig, hadOrig := os.LookupEnv(key)
		os.Unsetenv(key)
		t.Cleanup(func() {
			if hadOrig {
				os.Setenv(key, orig)
			}
		})
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic for unset var, got none")
			}
		}()
		_ = MustGetEnv(key)
	})
}

func TestLoadEnvFromFile(t *testing.T) {
	// Non-existent file returns nil (no-op).
	if err := LoadEnvFromFile("non-existent-file-xyz.env"); err != nil {
		t.Fatalf("expected nil for non-existent file, got %v", err)
	}

	// Existing file loads vars.
	key := "TESTUTIL_LOAD_ENV_FROM_FILE_TEST"
	orig, hadOrig := os.LookupEnv(key)
	os.Unsetenv(key)
	t.Cleanup(func() {
		if hadOrig {
			os.Setenv(key, orig)
		} else {
			os.Unsetenv(key)
		}
	})

	root := ProjectRoot()
	if root == "" {
		t.Fatal("ProjectRoot returned empty string")
	}

	tmpDir, err := os.MkdirTemp(root, "envtest")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	envPath := filepath.Join(tmpDir, "test.env")
	content := []byte(key + "=loaded_value\n")
	if err := os.WriteFile(envPath, content, 0o644); err != nil {
		t.Fatalf("failed to write env file: %v", err)
	}

	relPath, err := filepath.Rel(root, envPath)
	if err != nil {
		t.Fatalf("failed to compute relative path: %v", err)
	}

	if err := LoadEnvFromFile(relPath); err != nil {
		t.Fatalf("LoadEnvFromFile failed: %v", err)
	}

	if got := os.Getenv(key); got != "loaded_value" {
		t.Errorf("expected %q, got %q", "loaded_value", got)
	}
}
