package testutil

func ExampleProjectRoot() {
	// ProjectRoot walks up from the working directory to find the directory
	// containing go.mod. It is useful for locating test fixtures relative
	// to the project root.
	root := ProjectRoot()
	_ = root
	// Use root to build paths to test fixtures, e.g.:
	//   fixturePath := filepath.Join(root, "testdata", "fixture.json")
}

func ExampleLoadEnv() {
	// LoadEnv loads environment variables from .env.test at the project
	// root. It is a no-op if the file does not exist, so tests can rely
	// on externally set env vars in CI.
	if err := LoadEnv(); err != nil {
		// handle error (e.g. skip the test)
		return
	}
	// Env vars from .env.test are now available via os.Getenv or GetEnv.
}

func ExampleGetEnv() {
	// GetEnv returns the value of an environment variable, or an error
	// if the variable is not set or empty.
	addr, err := GetEnv("TEST_ES_ADDRESS")
	if err != nil {
		// handle missing env var (e.g. skip the test)
		return
	}
	_ = addr
	// Use addr to connect to the service under test.
}
