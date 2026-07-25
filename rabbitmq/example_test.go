package rabbitmq

func ExampleLoadConfig() {
	// Load rabbitmq config from environment variables (typically set
	// via testutil.LoadEnv from .env.test).
	cfg, err := LoadConfig()
	if err != nil {
		// handle error (e.g. skip test or fail)
		return
	}
	_ = cfg
	// Use cfg.URL() to dial an AMQP connection, or cfg.URLWithVhost(name)
	// to connect to a specific vhost at runtime.
}
