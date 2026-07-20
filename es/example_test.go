package es

func ExampleLoadConfig() {
	// Load elasticsearch config from environment variables (typically set
	// via testutil.LoadEnv from .env.test).
	cfg, err := LoadConfig()
	if err != nil {
		// handle error (e.g. skip test or fail)
		return
	}
	_ = cfg
	// Use cfg.Address, cfg.Username, cfg.Password to build an ES client.
}
