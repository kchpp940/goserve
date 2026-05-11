package config

import "time"

type AppConfig struct {
	Environment Environment
	Name        string
	Version     string
	Port        uint16
	Timeout     time.Duration
}

type Config struct {
	App      AppConfig
	Redis    RedisConfig
	Mongo    MongoConfig
	Postgres PostgresConfig
	Nats     NatsConfig
}
