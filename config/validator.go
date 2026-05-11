package config

import (
	"fmt"
	"strings"
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Reason)
}

type ValidationErrors struct {
	Errors []*ValidationError
}

func (e *ValidationErrors) Error() string {
	if len(e.Errors) == 0 {
		return ""
	}
	var msgs []string
	for _, err := range e.Errors {
		msgs = append(msgs, err.Error())
	}
	return "validation failed: " + strings.Join(msgs, "; ")
}

func (e *ValidationErrors) Add(field, reason string) {
	e.Errors = append(e.Errors, &ValidationError{Field: field, Reason: reason})
}

func (e *ValidationErrors) HasErrors() bool {
	return len(e.Errors) > 0
}

func Validate(cfg *Config) error {
	errs := &ValidationErrors{}

	validateApp(&cfg.App, errs)
	validateRedis(&cfg.Redis, errs)
	validateMongo(&cfg.Mongo, errs)
	validatePostgres(&cfg.Postgres, errs)
	validateNats(&cfg.Nats, errs)

	if errs.HasErrors() {
		return errs
	}
	return nil
}

func validateApp(cfg *AppConfig, errs *ValidationErrors) {
	if !cfg.Environment.IsValid() {
		errs.Add("app.environment", "must be one of: development, test, production")
	}
	if cfg.Port == 0 {
		errs.Add("app.port", "must be greater than 0")
	}
	if cfg.Timeout <= 0 {
		errs.Add("app.timeout", "must be greater than 0")
	}
}

func validateRedis(cfg *RedisConfig, errs *ValidationErrors) {
	if cfg.Host == "" {
		errs.Add("redis.host", "must not be empty")
	}
	if cfg.Port == 0 {
		errs.Add("redis.port", "must be greater than 0")
	}
	if cfg.DB < 0 {
		errs.Add("redis.db", "must be greater than or equal to 0")
	}
}

func validateMongo(cfg *MongoConfig, errs *ValidationErrors) {
	if cfg.Host == "" {
		errs.Add("mongo.host", "must not be empty")
	}
	if cfg.Port == 0 {
		errs.Add("mongo.port", "must be greater than 0")
	}
	if cfg.Name == "" {
		errs.Add("mongo.name", "must not be empty")
	}
	if cfg.MinPoolSize > cfg.MaxPoolSize {
		errs.Add("mongo.min_pool_size", "must be less than or equal to max_pool_size")
	}
	if cfg.Timeout <= 0 {
		errs.Add("mongo.timeout", "must be greater than 0")
	}
}

func validatePostgres(cfg *PostgresConfig, errs *ValidationErrors) {
	if cfg.Host == "" {
		errs.Add("postgres.host", "must not be empty")
	}
	if cfg.Port == 0 {
		errs.Add("postgres.port", "must be greater than 0")
	}
	if cfg.Name == "" {
		errs.Add("postgres.name", "must not be empty")
	}
	if cfg.MinPoolSize > cfg.MaxPoolSize {
		errs.Add("postgres.min_pool_size", "must be less than or equal to max_pool_size")
	}
	if cfg.Timeout <= 0 {
		errs.Add("postgres.timeout", "must be greater than 0")
	}
	validSSLModes := map[string]bool{
		"disable":     true,
		"require":     true,
		"verify-ca":   true,
		"verify-full": true,
	}
	if cfg.SSLMode != "" && !validSSLModes[cfg.SSLMode] {
		errs.Add("postgres.ssl_mode", "must be one of: disable, require, verify-ca, verify-full")
	}
}

func validateNats(cfg *NatsConfig, errs *ValidationErrors) {
	if cfg.Url == "" {
		errs.Add("nats.url", "must not be empty")
	}
	if cfg.ServiceName == "" {
		errs.Add("nats.service_name", "must not be empty")
	}
	if cfg.Timeout <= 0 {
		errs.Add("nats.timeout", "must be greater than 0")
	}
}
