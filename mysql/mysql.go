package mysql

import (
	"fmt"
	"strings"

	testutil "github.com/auho/go-toolkit-testutil"
	gosqlmysql "github.com/go-sql-driver/mysql"
)

func LoadDSN(dbName string) (string, error) {
	rawDsn, err := loadDSN()
	if err != nil {
		return "", fmt.Errorf("loadDSN: %w", err)
	}

	cfg, err := gosqlmysql.ParseDSN(rawDsn)
	if err != nil {
		return "", fmt.Errorf("ParseDSN: %w", err)
	}

	cfg.DBName = dbName
	return cfg.FormatDSN(), nil
}

func loadDSN() (string, error) {
	rawDsn, err := testutil.MustGetEnv("TEST_MYSQL_DSN")
	if err != nil {
		return "", fmt.Errorf("please configure MySQL DSN, e.g.: export TEST_MYSQL_DSN='root:pass@tcp(host:port)': %w", err)
	}

	// Ensure rawDsn ends with "/" for MySQL driver compatibility.
	if !strings.HasSuffix(rawDsn, "/") {
		rawDsn += "/"
	}

	return rawDsn, nil
}
