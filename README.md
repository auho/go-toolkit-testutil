# go-toolkit-testutil

Testing utilities for Go: load environment variables from `.env.test` and build
DB/ES/Redis/Kafka/RabbitMQ connection configs for integration tests.

## Features

- **Env loading**: walk up from the working directory to find the project root
  (via `go.mod`), then load `.env.test` with godotenv. CI-friendly: externally
  set environment variables still apply when `.env.test` is absent.
- **Elasticsearch config**: read `TEST_ES_*` env vars into an `es.Config`.
- **MySQL config**: build a MySQL DSN from `TEST_MYSQL_DSN` for a given database
  name; generate a Gorm `*gorm.DB` together with a `*simpledb.SimpleDB`.
- **Redis config**: read `TEST_REDIS_*` env vars into a `redis.Config`.
- **Kafka config**: read `TEST_KAFKA_*` env vars into a `kafka.Config` (brokers
  list + optional SASL).
- **RabbitMQ config**: read `TEST_RABBITMQ_*` env vars into a `rabbitmq.Config`.

## Installation

```bash
go get github.com/auho/go-toolkit-testutil
```

## Environment variables

Create a `.env.test` at the project root (do not commit it to git). Each tool
reads its own variables; missing variables are reported with a clear error.

### Elasticsearch

```
TEST_ES_ADDRESS=http://localhost:9200
TEST_ES_USERNAME=elastic
TEST_ES_PASSWORD=secret
```

### MySQL

```
TEST_MYSQL_DSN=root:pass@tcp(localhost:3306)/
```

The DSN may omit the trailing `/`; `LoadDSN` inserts it after the address
part for MySQL driver compatibility and replaces the DBName with the value
passed to `LoadDSN` / `GenGorm`. The following formats are all supported:

    root:pass@tcp(host:port)/db?charset=utf8mb4&parseTime=True&loc=Local
    root:pass@tcp(host:port)/?charset=utf8mb4&parseTime=True&loc=Local
    root:pass@tcp(host:port)/db
    root:pass@tcp(host:port)

### Redis

```
TEST_REDIS_ADDR=localhost:6379
TEST_REDIS_PASSWORD=secret
TEST_REDIS_DB=0
```

### Kafka

```
TEST_KAFKA_BROKERS=localhost:9092,localhost:9093
TEST_KAFKA_USERNAME=elastic
TEST_KAFKA_PASSWORD=secret
```

`TEST_KAFKA_BROKERS` is a comma-separated list. Whitespace around each broker
is trimmed. `USERNAME` and `PASSWORD` are optional; when set, they enable SASL
authentication.

### RabbitMQ

```
TEST_RABBITMQ_ADDR=localhost:5672
TEST_RABBITMQ_USERNAME=user
TEST_RABBITMQ_PASSWORD=secret
TEST_RABBITMQ_VHOST=vhost
TEST_RABBITMQ_TLS=false
```

`TEST_RABBITMQ_ADDR` is required. `USERNAME`, `PASSWORD` and `VHOST` are
optional. `TLS` defaults to false; set it to `true` to use `amqps://`. Use
`cfg.URL()` to get a connection URL, or `cfg.URLWithVhost(name)` to specify
a vhost at runtime.

## Usage

### Load env vars

```go
package main_test

import (
    "testing"

    "github.com/auho/go-toolkit-testutil"
)

func TestExample(t *testing.T) {
    if err := testutil.LoadEnv(); err != nil {
        t.Fatal(err)
    }
    // env vars from .env.test are now visible to os.Getenv
}
```

`LoadEnv` is a no-op when `.env.test` does not exist, so it is safe to call in
every test. `LoadEnvFromFile` accepts a custom file path relative to the project
root.

### Elasticsearch

```go
cfg, err := es.LoadConfig()
if err != nil {
    panic(err)
}
// use cfg.Address, cfg.Username, cfg.Password to build an ES client
```

### MySQL (Gorm)

```go
gormDB, simpleDB, err := mysql.GenGorm("test_db")
if err != nil {
    panic(err)
}
// gormDB: *gorm.DB configured with a connection pool
// simpleDB: *simpledb.SimpleDB wrapping the same gorm.DB
```

`GenGorm` tunes the connection pool (`MaxOpenConns=20`, `MaxIdleConns=20`,
`ConnMaxLifetime=5m`) and logs only errors to stdout.

### Redis

```go
cfg, err := redis.LoadConfig()
if err != nil {
    panic(err)
}
// use cfg.Addr, cfg.Password, cfg.DB to build a redis client
```

### Kafka

```go
cfg, err := kafka.LoadConfig()
if err != nil {
    panic(err)
}
// use cfg.Brokers, cfg.Username, cfg.Password to build a kafka client
```

### RabbitMQ

```go
cfg, err := rabbitmq.LoadConfig()
if err != nil {
    panic(err)
}
// use cfg.URL() to dial an AMQP connection, or cfg.URLWithVhost(name)
// to connect to a specific vhost at runtime
```

## License

See [LICENSE](LICENSE).
