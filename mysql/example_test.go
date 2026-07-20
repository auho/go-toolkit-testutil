package mysql

func ExampleLoadDSN() {
	// Build a MySQL DSN for the "mydb" database from the TEST_MYSQL_DSN
	// environment variable (typically set via testutil.LoadEnv from .env.test).
	dsn, err := LoadDSN("mydb")
	if err != nil {
		// handle error (e.g. skip test or fail)
		return
	}
	_ = dsn
	// Use dsn with gorm.Open or sql.Open to connect to MySQL.
}
