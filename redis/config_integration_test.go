package redis

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearRedisEnv() {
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

func TestRedis_OldConfigInterface_BackwardCompatibility(t *testing.T) {
	clearRedisEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	defer clearRedisEnv()

	oldConfig := &Config{
		Host: "custom-host",
		Port: 6380,
		Pwd:  "custom-pwd",
		DB:   5,
	}

	ctx := context.Background()
	store := NewStore(ctx, oldConfig)

	require.NotNil(t, store)

	client := store.GetInstance().Client
	require.NotNil(t, client)

	options := client.Options()
	assert.Equal(t, "custom-host:6380", options.Addr)
	assert.Equal(t, "custom-pwd", options.Password)
	assert.Equal(t, 5, options.DB)
}

func TestRedis_NewConfigFromEnv(t *testing.T) {
	clearRedisEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_REDIS_HOST", "redis.example.com")
	os.Setenv("GOSERVE_REDIS_PORT", "6380")
	os.Setenv("GOSERVE_REDIS_PWD", "secret123")
	os.Setenv("GOSERVE_REDIS_DB", "3")
	defer clearRedisEnv()

	cfg := MustLoadConfig()

	assert.Equal(t, "redis.example.com", cfg.Host)
	assert.Equal(t, uint16(6380), cfg.Port)
	assert.Equal(t, "secret123", cfg.Pwd)
	assert.Equal(t, 3, cfg.DB)
}

func TestRedis_DefaultConfig_WithoutEnv(t *testing.T) {
	clearRedisEnv()
	defer clearRedisEnv()

	cfg := DefaultConfig()

	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, uint16(6379), cfg.Port)
	assert.Equal(t, 0, cfg.DB)
}

func TestRedis_InvalidConfig_Validation_Intercepted(t *testing.T) {
	clearRedisEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "invalid-env")
	os.Setenv("GOSERVE_APP_PORT", "0")
	os.Setenv("GOSERVE_APP_TIMEOUT", "-5s")
	defer clearRedisEnv()

	cfg, err := LoadConfig()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestRedis_MustLoad_PanicsOnInvalidConfig(t *testing.T) {
	clearRedisEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "invalid")
	os.Setenv("GOSERVE_APP_PORT", "0")
	defer clearRedisEnv()

	assert.Panics(t, func() {
		MustLoadConfig()
	})
}

func TestRedis_NewStoreFromEnv(t *testing.T) {
	clearRedisEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_REDIS_HOST", "env-redis-host")
	os.Setenv("GOSERVE_REDIS_PORT", "6390")
	os.Setenv("GOSERVE_REDIS_DB", "7")
	defer clearRedisEnv()

	ctx := context.Background()
	store, err := NewStoreFromEnv(ctx)
	require.NoError(t, err)
	require.NotNil(t, store)

	client := store.GetInstance().Client
	options := client.Options()
	assert.Equal(t, "env-redis-host:6390", options.Addr)
	assert.Equal(t, 7, options.DB)
}

func TestRedis_EnvironmentSpecificDefaults(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected struct {
			DB int
		}
	}{
		{
			name: "development defaults",
			env:  "development",
			expected: struct {
				DB int
			}{DB: 0},
		},
		{
			name: "test defaults",
			env:  "test",
			expected: struct {
				DB int
			}{DB: 1},
		},
		{
			name: "production defaults",
			env:  "production",
			expected: struct {
				DB int
			}{DB: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearRedisEnv()
			os.Setenv("GOSERVE_ENVIRONMENT", tt.env)
			defer clearRedisEnv()

			redisCfg := DefaultConfig()
			assert.Equal(t, tt.expected.DB, redisCfg.DB)
		})
	}
}
