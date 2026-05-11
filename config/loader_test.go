package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearEnv() {
	envVars := []string{
		"GOSERVE_ENVIRONMENT",
		"GOSERVE_APP_NAME",
		"GOSERVE_APP_VERSION",
		"GOSERVE_APP_PORT",
		"GOSERVE_APP_TIMEOUT",
		"GOSERVE_REDIS_HOST",
		"GOSERVE_REDIS_PORT",
		"GOSERVE_REDIS_PWD",
		"GOSERVE_REDIS_DB",
		"GOSERVE_MONGO_USER",
		"GOSERVE_MONGO_PWD",
		"GOSERVE_MONGO_HOST",
		"GOSERVE_MONGO_PORT",
		"GOSERVE_MONGO_NAME",
		"GOSERVE_MONGO_MIN_POOL_SIZE",
		"GOSERVE_MONGO_MAX_POOL_SIZE",
		"GOSERVE_MONGO_TIMEOUT",
		"GOSERVE_POSTGRES_USER",
		"GOSERVE_POSTGRES_PWD",
		"GOSERVE_POSTGRES_HOST",
		"GOSERVE_POSTGRES_PORT",
		"GOSERVE_POSTGRES_NAME",
		"GOSERVE_POSTGRES_MIN_POOL_SIZE",
		"GOSERVE_POSTGRES_MAX_POOL_SIZE",
		"GOSERVE_POSTGRES_TIMEOUT",
		"GOSERVE_POSTGRES_SSL_MODE",
		"GOSERVE_NATS_URL",
		"GOSERVE_NATS_SERVICE_NAME",
		"GOSERVE_NATS_SERVICE_VERSION",
		"GOSERVE_NATS_TIMEOUT",
	}
	for _, v := range envVars {
		os.Unsetenv(v)
	}
}

func TestLoader_Load_DefaultDevelopment(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	defer clearEnv()

	loader := NewLoader(WithValidation(false))
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, Development, cfg.App.Environment)
	assert.Equal(t, "goserve", cfg.App.Name)
	assert.Equal(t, uint16(8080), cfg.App.Port)
	assert.Equal(t, 30*time.Second, cfg.App.Timeout)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, uint16(6379), cfg.Redis.Port)
	assert.Equal(t, 0, cfg.Redis.DB)

	assert.Equal(t, "mongo", cfg.Mongo.User)
	assert.Equal(t, "localhost", cfg.Mongo.Host)
	assert.Equal(t, uint16(27017), cfg.Mongo.Port)
	assert.Equal(t, "goserve", cfg.Mongo.Name)

	assert.Equal(t, "postgres", cfg.Postgres.User)
	assert.Equal(t, "localhost", cfg.Postgres.Host)
	assert.Equal(t, uint16(5432), cfg.Postgres.Port)
	assert.Equal(t, "goserve", cfg.Postgres.Name)
	assert.Equal(t, "disable", cfg.Postgres.SSLMode)

	assert.Equal(t, "nats://localhost:4222", cfg.Nats.Url)
	assert.Equal(t, "goserve", cfg.Nats.ServiceName)
}

func TestLoader_Load_DefaultTest(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "test")
	defer clearEnv()

	loader := NewLoader(WithValidation(false))
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, Test, cfg.App.Environment)
	assert.Equal(t, "goserve-test", cfg.App.Name)
	assert.Equal(t, uint16(8080), cfg.App.Port)
	assert.Equal(t, 10*time.Second, cfg.App.Timeout)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 1, cfg.Redis.DB)

	assert.Equal(t, "goserve_test", cfg.Mongo.Name)
	assert.Equal(t, uint16(2), cfg.Mongo.MinPoolSize)
	assert.Equal(t, 5*time.Second, cfg.Mongo.Timeout)

	assert.Equal(t, "goserve_test", cfg.Postgres.Name)
	assert.Equal(t, "disable", cfg.Postgres.SSLMode)

	assert.Equal(t, "goserve-test", cfg.Nats.ServiceName)
}

func TestLoader_Load_DefaultProduction(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "production")
	defer clearEnv()

	loader := NewLoader(WithValidation(false))
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, Production, cfg.App.Environment)
	assert.Equal(t, "goserve", cfg.App.Name)
	assert.Equal(t, uint16(80), cfg.App.Port)
	assert.Equal(t, 60*time.Second, cfg.App.Timeout)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 0, cfg.Redis.DB)

	assert.Equal(t, "goserve", cfg.Mongo.Name)
	assert.Equal(t, uint16(10), cfg.Mongo.MinPoolSize)
	assert.Equal(t, uint16(200), cfg.Mongo.MaxPoolSize)
	assert.Equal(t, 30*time.Second, cfg.Mongo.Timeout)

	assert.Equal(t, "goserve", cfg.Postgres.Name)
	assert.Equal(t, "require", cfg.Postgres.SSLMode)

	assert.Equal(t, "goserve", cfg.Nats.ServiceName)
	assert.Equal(t, 60*time.Second, cfg.Nats.Timeout)
}

func TestLoader_Load_EnvOverride(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_APP_NAME", "myapp")
	os.Setenv("GOSERVE_APP_PORT", "9090")
	os.Setenv("GOSERVE_APP_TIMEOUT", "15s")
	os.Setenv("GOSERVE_REDIS_HOST", "redis.example.com")
	os.Setenv("GOSERVE_REDIS_PORT", "6380")
	os.Setenv("GOSERVE_REDIS_PWD", "secret")
	os.Setenv("GOSERVE_REDIS_DB", "5")
	os.Setenv("GOSERVE_MONGO_HOST", "mongo.example.com")
	os.Setenv("GOSERVE_MONGO_NAME", "mydb")
	os.Setenv("GOSERVE_POSTGRES_HOST", "postgres.example.com")
	os.Setenv("GOSERVE_POSTGRES_NAME", "mypgdb")
	os.Setenv("GOSERVE_POSTGRES_SSL_MODE", "verify-full")
	os.Setenv("GOSERVE_NATS_URL", "nats://nats.example.com:4222")
	os.Setenv("GOSERVE_NATS_SERVICE_NAME", "my-service")
	defer clearEnv()

	loader := NewLoader(WithValidation(false))
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, "myapp", cfg.App.Name)
	assert.Equal(t, uint16(9090), cfg.App.Port)
	assert.Equal(t, 15*time.Second, cfg.App.Timeout)

	assert.Equal(t, "redis.example.com", cfg.Redis.Host)
	assert.Equal(t, uint16(6380), cfg.Redis.Port)
	assert.Equal(t, "secret", cfg.Redis.Pwd)
	assert.Equal(t, 5, cfg.Redis.DB)

	assert.Equal(t, "mongo.example.com", cfg.Mongo.Host)
	assert.Equal(t, "mydb", cfg.Mongo.Name)

	assert.Equal(t, "postgres.example.com", cfg.Postgres.Host)
	assert.Equal(t, "mypgdb", cfg.Postgres.Name)
	assert.Equal(t, "verify-full", cfg.Postgres.SSLMode)

	assert.Equal(t, "nats://nats.example.com:4222", cfg.Nats.Url)
	assert.Equal(t, "my-service", cfg.Nats.ServiceName)
}

func TestValidate_ValidConfig(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Environment: Development,
			Name:        "test",
			Port:        8080,
			Timeout:     30 * time.Second,
		},
		Redis: RedisConfig{
			Host: "localhost",
			Port: 6379,
			DB:   0,
		},
		Mongo: MongoConfig{
			Host:        "localhost",
			Port:        27017,
			Name:        "test",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
		},
		Postgres: PostgresConfig{
			Host:        "localhost",
			Port:        5432,
			Name:        "test",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
			SSLMode:     "disable",
		},
		Nats: NatsConfig{
			Url:         "nats://localhost:4222",
			ServiceName: "test",
			Timeout:     30 * time.Second,
		},
	}

	err := Validate(cfg)
	assert.NoError(t, err)
}

func TestValidate_InvalidEnvironment(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Environment: "invalid",
			Name:        "test",
			Port:        8080,
			Timeout:     30 * time.Second,
		},
		Redis: RedisConfig{
			Host: "localhost",
			Port: 6379,
			DB:   0,
		},
		Mongo: MongoConfig{
			Host:        "localhost",
			Port:        27017,
			Name:        "test",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
		},
		Postgres: PostgresConfig{
			Host:        "localhost",
			Port:        5432,
			Name:        "test",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
			SSLMode:     "disable",
		},
		Nats: NatsConfig{
			Url:         "nats://localhost:4222",
			ServiceName: "test",
			Timeout:     30 * time.Second,
		},
	}

	err := Validate(cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "app.environment")
}

func TestValidate_MissingFields(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Environment: Development,
			Name:        "test",
			Port:        0,
			Timeout:     0,
		},
		Redis: RedisConfig{
			Host: "",
			Port: 0,
			DB:   -1,
		},
		Mongo: MongoConfig{
			Host:        "",
			Port:        0,
			Name:        "",
			MinPoolSize: 100,
			MaxPoolSize: 50,
			Timeout:     0,
		},
		Postgres: PostgresConfig{
			Host:        "",
			Port:        0,
			Name:        "",
			MinPoolSize: 100,
			MaxPoolSize: 50,
			Timeout:     0,
			SSLMode:     "invalid",
		},
		Nats: NatsConfig{
			Url:         "",
			ServiceName: "",
			Timeout:     0,
		},
	}

	err := Validate(cfg)
	require.Error(t, err)

	errs, ok := err.(*ValidationErrors)
	require.True(t, ok)

	fields := make(map[string]bool)
	for _, e := range errs.Errors {
		fields[e.Field] = true
	}

	assert.True(t, fields["app.port"])
	assert.True(t, fields["app.timeout"])
	assert.True(t, fields["redis.host"])
	assert.True(t, fields["redis.port"])
	assert.True(t, fields["redis.db"])
	assert.True(t, fields["mongo.host"])
	assert.True(t, fields["mongo.port"])
	assert.True(t, fields["mongo.name"])
	assert.True(t, fields["mongo.min_pool_size"])
	assert.True(t, fields["mongo.timeout"])
	assert.True(t, fields["postgres.host"])
	assert.True(t, fields["postgres.port"])
	assert.True(t, fields["postgres.name"])
	assert.True(t, fields["postgres.min_pool_size"])
	assert.True(t, fields["postgres.timeout"])
	assert.True(t, fields["postgres.ssl_mode"])
	assert.True(t, fields["nats.url"])
	assert.True(t, fields["nats.service_name"])
	assert.True(t, fields["nats.timeout"])
}

func TestLoader_Load_WithValidationEnabled(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_APP_PORT", "0")
	os.Setenv("GOSERVE_APP_TIMEOUT", "-1s")
	defer clearEnv()

	loader := NewLoader(WithValidation(true))
	_, err := loader.Load()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "app.port")
	assert.Contains(t, err.Error(), "app.timeout")
}

func TestEnvironment_IsValid(t *testing.T) {
	assert.True(t, Development.IsValid())
	assert.True(t, Test.IsValid())
	assert.True(t, Production.IsValid())
	assert.False(t, Environment("invalid").IsValid())
	assert.False(t, Environment("").IsValid())
}

func TestEnvironment_String(t *testing.T) {
	assert.Equal(t, "development", Development.String())
	assert.Equal(t, "test", Test.String())
	assert.Equal(t, "production", Production.String())
}

func TestLoad_MustLoad_Panic(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "invalid")
	os.Setenv("GOSERVE_APP_PORT", "0")
	defer clearEnv()

	assert.Panics(t, func() {
		MustLoad()
	})
}

func TestLoad_ShortcutFunctions(t *testing.T) {
	clearEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "test")
	os.Setenv("GOSERVE_APP_NAME", "shortcut-test")
	defer clearEnv()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, Test, cfg.App.Environment)
	assert.Equal(t, "shortcut-test", cfg.App.Name)
}
