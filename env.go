package testutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const envFile = ".env.test"

var projectRoot string

// ProjectRoot walks up from the current working directory to find the
// directory containing go.mod. It returns the absolute path, or "" if
// not found.
func ProjectRoot() string {
	if projectRoot != "" {
		return projectRoot
	}

	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}

	for {
		if _, err := os.Stat(filepath.Join(cwd, "go.mod")); err == nil {
			projectRoot = cwd
			return cwd
		}

		parent := filepath.Dir(cwd)
		if parent == cwd {
			return ""
		}
		cwd = parent
	}
}

// LoadEnv loads environment variables from .env.test at the project root.
// It is a no-op if .env.test does not exist; externally set environment
// variables still apply (CI-friendly). It returns an error only when the
// file exists but fails to parse, or when the project root cannot be found.
func LoadEnv() error {
	return LoadEnvFromFile(envFile)
}

func LoadEnvFromFile(filePath string) error {
	root := ProjectRoot()
	if root == "" {
		return errors.New("testutil: project root not found")
	}

	path := filepath.Join(root, filePath)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("testutil: stat %s: %w", filePath, err)
	}

	if err := godotenv.Load(path); err != nil {
		return fmt.Errorf("testutil: load %s: %w", filePath, err)
	}

	return nil
}

func MustGetEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("env var %s not set", key)
	}

	return v, nil
}
