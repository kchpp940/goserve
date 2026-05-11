package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/afteracademy/goserve/v2/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearPostgresEnv() {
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

func TestPostgres_OldConfigInterface_BackwardCompatibility(t *testing.T) {
	clearPostgresEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	defer clearPostgresEnv()

	oldConfig := DbConfig{
		User:        "custom-user",
		Pwd:         "custom-pwd",
		Host:        "custom-host",
		Port:        5433,
		Name:        "custom-db",
		MinPoolSize: 3,
		MaxPoolSize: 50,
		Timeout:     15 * time.Second,
		SSLMode:     "verify-ca",
	}

	ctx := context.Background()
	db := NewDatabase(ctx, oldConfig)

	require.NotNil(t, db)
	instance := db.GetInstance()
	require.NotNil(t, instance)
}

func TestPostgres_NewConfigFromEnv(t *testing.T) {
	clearPostgresEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "production")
	os.Setenv("GOSERVE_POSTGRES_HOST", "pg.example.com")
	os.Setenv("GOSERVE_POSTGRES_PORT", "5434")
	os.Setenv("GOSERVE_POSTGRES_NAME", "prod_db")
	os.Setenv("GOSERVE_POSTGRES_SSL_MODE", "require")
	defer clearPostgresEnv()

	cfg, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, "pg.example.com", cfg.Host)
	assert.Equal(t, uint16(5434), cfg.Port)
	assert.Equal(t, "prod_db", cfg.Name)
	assert.Equal(t, "require", cfg.SSLMode)
}

func TestPostgres_DefaultConfig_WithoutEnv(t *testing.T) {
	clearPostgresEnv()
	defer clearPostgresEnv()

	cfg := DefaultConfig()

	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, uint16(5432), cfg.Port)
	assert.Equal(t, "goserve", cfg.Name)
	assert.Equal(t, "disable", cfg.SSLMode)
}

func TestPostgres_InvalidConfig_InvalidSSLMode(t *testing.T) {
	clearPostgresEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_POSTGRES_SSL_MODE", "invalid-mode")
	defer clearPostgresEnv()

	_, err := LoadConfig()
	require.Error(t, err)

	errs, ok := err.(*config.ValidationErrors)
	require.True(t, ok)

	found := false
	for _, e := range errs.Errors {
		if e.Field == "postgres.ssl_mode" {
			found = true
			assert.Contains(t, e.Reason, "must be one of")
		}
	}
	assert.True(t, found)
}

func TestPostgres_NewDatabaseFromEnv(t *testing.T) {
	clearPostgresEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_POSTGRES_HOST", "env-pg-host")
	os.Setenv("GOSERVE_POSTGRES_PORT", "5440")
	os.Setenv("GOSERVE_POSTGRES_NAME", "env-pg-db")
	defer clearPostgresEnv()

	ctx := context.Background()
	db, err := NewDatabaseFromEnv(ctx)
	require.NoError(t, err)
	require.NotNil(t, db)
}

func TestPostgres_EnvironmentSpecificDefaults(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected struct {
			Name    string
			SSLMode string
		}
	}{
		{
			name: "development defaults",
			env:  "development",
			expected: struct {
				Name    string
				SSLMode string
			}{Name: "goserve", SSLMode: "disable"},
		},
		{
			name: "test defaults",
			env:  "test",
			expected: struct {
				Name    string
				SSLMode string
			}{Name: "goserve_test", SSLMode: "disable"},
		},
		{
			name: "production defaults",
			env:  "production",
			expected: struct {
				Name    string
				SSLMode string
			}{Name: "goserve", SSLMode: "require"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearPostgresEnv()
			os.Setenv("GOSERVE_ENVIRONMENT", tt.env)
			defer clearPostgresEnv()

			cfg := DefaultConfig()
			assert.Equal(t, tt.expected.Name, cfg.Name)
			assert.Equal(t, tt.expected.SSLMode, cfg.SSLMode)
		})
	}
}
