package redis

func ExampleLoadConfig() {
	// Load redis config from environment variables (typically set
	// via testutil.LoadEnv from .env.test).
	cfg, err := LoadConfig()
	if err != nil {
		// handle error (e.g. skip test or fail)
		return
	}
	_ = cfg
	// Use cfg.Addr, cfg.Password, cfg.DB to build a redis client.
}
