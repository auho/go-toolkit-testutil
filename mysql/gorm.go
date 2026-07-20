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

func GenGorm(dbName string) (*gorm.DB, *simpledb.SimpleDB, error) {
	dsn, err := LoadDSN(dbName)
	if err != nil {
		return nil, nil, fmt.Errorf("LoadDSN: %w", err)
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

	_mysql, err := mysqlgorm.NewMySQL(dsn, dbc)
	if err != nil {
		return nil, nil, fmt.Errorf("NewMySQL: %w", err)
	}

	gormDB := _mysql.GormDB()
	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Fatal("get sql.DB: ", err)
	}
	// Connection pool tuning: the default MaxIdleConns=2 does not match the number of
	// concurrent scan workers (runtime.NumCPU()), causing frequent connection creation/destruction
	// and stale connections triggering retries. Set to 20 to cover typical concurrent scenarios.
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return gormDB, simpledb.NewSimple(_mysql), nil
}
