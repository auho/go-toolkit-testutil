package mysql

import (
	"fmt"
	"strings"

	testutil "github.com/auho/go-toolkit-testutil"
	gosqlmysql "github.com/go-sql-driver/mysql"
)

const envMysqlDSN = "TEST_MYSQL_DSN"

// LoadDSN builds a MySQL DSN for the given database name by parsing the raw
// DSN from the TEST_MYSQL_DSN environment variable and replacing the DBName
// field. It ensures the raw DSN has "/" after the address part for MySQL
// driver compatibility.
//
// The following DSN formats are all supported:
//   root:pass@tcp(host:port)/db?charset=utf8mb4&parseTime=True&loc=Local
//   root:pass@tcp(host:port)/?charset=utf8mb4&parseTime=True&loc=Local
//   root:pass@tcp(host:port)/db
//   root:pass@tcp(host:port)
//
// Example environment variable (typically set via testutil.LoadEnv from .env.test):
//   TEST_MYSQL_DSN=root:pass@tcp(localhost:3306)/
func LoadDSN(dbName string) (string, error) {
	rawDsn, err := loadDSN()
	if err != nil {
		return "", fmt.Errorf("mysql: load DSN: %w", err)
	}

	cfg, err := gosqlmysql.ParseDSN(rawDsn)
	if err != nil {
		return "", fmt.Errorf("mysql: parse DSN: %w", err)
	}

	cfg.DBName = dbName
	return cfg.FormatDSN(), nil
}

// loadDSN reads the raw MySQL DSN from the TEST_MYSQL_DSN environment variable
// and ensures it ends with "/" for MySQL driver compatibility.
func loadDSN() (string, error) {
	rawDsn, err := testutil.GetEnv(envMysqlDSN)
	if err != nil {
		return "", fmt.Errorf("mysql: %w", err)
	}

	// Ensure DSN has "/" after the address part for MySQL driver compatibility.
	// Handles "root:pass@tcp(host:port)" -> "root:pass@tcp(host:port)/"
	// while leaving "root:pass@tcp(host:port)/db?params" unchanged.
	if idx := strings.LastIndex(rawDsn, ")"); idx >= 0 {
		if !strings.HasPrefix(rawDsn[idx+1:], "/") {
			rawDsn = rawDsn[:idx+1] + "/" + rawDsn[idx+1:]
		}
	}

	return rawDsn, nil
}
