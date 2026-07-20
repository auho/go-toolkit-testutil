package mysql

import (
	"fmt"
	"log"
	"os"
	"time"

	simpledb "github.com/auho/go-simple-db/v3"
	mysqlgorm "github.com/auho/go-simple-db/v3/driver/mysql/gorm"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// GenGorm creates a Gorm DB and SimpleDB for the given database name using the
// DSN from LoadDSN. The returned *gorm.DB is configured with a logger that
// writes to stdout at Error level, and a connection pool with MaxOpenConns=20,
// MaxIdleConns=20, and ConnMaxLifetime=5m.
func GenGorm(dbName string) (*gorm.DB, *simpledb.SimpleDB, error) {
	dsn, err := LoadDSN(dbName)
	if err != nil {
		return nil, nil, fmt.Errorf("mysql: load DSN: %w", err)
	}

	dbc := &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer (log output target, prefix and log content)
			logger.Config{
				SlowThreshold:             time.Second,  // slow SQL threshold
				LogLevel:                  logger.Error, // log level
				IgnoreRecordNotFoundError: true,         // ignore ErrRecordNotFound (record not found) error
			},
		),
	}

	mysqlDB, err := mysqlgorm.NewMySQL(dsn, dbc)
	if err != nil {
		return nil, nil, fmt.Errorf("mysql: new gorm mysql: %w", err)
	}

	gormDB := mysqlDB.GormDB()
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("mysql: get sql.DB: %w", err)
	}
	// Connection pool tuning: the default MaxIdleConns=2 is too low for concurrent
	// test scenarios, causing frequent connection creation/destruction. Set to 20 to
	// cover typical concurrent test workloads.
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return gormDB, simpledb.NewSimple(mysqlDB), nil
}
