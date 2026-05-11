package mongo

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearMongoEnv() {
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

func TestMongo_OldConfigInterface_BackwardCompatibility(t *testing.T) {
	clearMongoEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	defer clearMongoEnv()

	oldConfig := DbConfig{
		User:        "custom-user",
		Pwd:         "custom-pwd",
		Host:        "custom-host",
		Port:        27018,
		Name:        "custom-db",
		MinPoolSize: 3,
		MaxPoolSize: 50,
		Timeout:     15 * time.Second,
	}

	ctx := context.Background()
	db := NewDatabase(ctx, oldConfig)

	require.NotNil(t, db)
	instance := db.GetInstance()
	require.NotNil(t, instance)
}

func TestMongo_NewConfigFromEnv(t *testing.T) {
	clearMongoEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "test")
	os.Setenv("GOSERVE_MONGO_HOST", "mongo.example.com")
	os.Setenv("GOSERVE_MONGO_PORT", "27018")
	os.Setenv("GOSERVE_MONGO_NAME", "my_test_db")
	os.Setenv("GOSERVE_MONGO_TIMEOUT", "30s")
	defer clearMongoEnv()

	cfg, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, "mongo.example.com", cfg.Host)
	assert.Equal(t, uint16(27018), cfg.Port)
	assert.Equal(t, "my_test_db", cfg.Name)
	assert.Equal(t, 30*time.Second, cfg.Timeout)
}

func TestMongo_DefaultConfig_WithoutEnv(t *testing.T) {
	clearMongoEnv()
	defer clearMongoEnv()

	cfg := DefaultConfig()

	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, uint16(27017), cfg.Port)
	assert.Equal(t, "goserve", cfg.Name)
}

func TestMongo_InvalidConfig_MissingFields(t *testing.T) {
	clearMongoEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_MONGO_HOST", "")
	os.Setenv("GOSERVE_MONGO_PORT", "0")
	os.Setenv("GOSERVE_MONGO_NAME", "")
	defer clearMongoEnv()

	_, err := LoadConfig()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestMongo_NewDatabaseFromEnv(t *testing.T) {
	clearMongoEnv()
	os.Setenv("GOSERVE_ENVIRONMENT", "development")
	os.Setenv("GOSERVE_MONGO_HOST", "env-mongo-host")
	os.Setenv("GOSERVE_MONGO_PORT", "27020")
	os.Setenv("GOSERVE_MONGO_NAME", "env-mongo-db")
	defer clearMongoEnv()

	ctx := context.Background()
	db, err := NewDatabaseFromEnv(ctx)
	require.NoError(t, err)
	require.NotNil(t, db)
}

func TestMongo_EnvironmentSpecificDefaults(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected struct {
			Name string
		}
	}{
		{
			name: "development defaults",
			env:  "development",
			expected: struct {
				Name string
			}{Name: "goserve"},
		},
		{
			name: "test defaults",
			env:  "test",
			expected: struct {
				Name string
			}{Name: "goserve_test"},
		},
		{
			name: "production defaults",
			env:  "production",
			expected: struct {
				Name string
			}{Name: "goserve"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearMongoEnv()
			os.Setenv("GOSERVE_ENVIRONMENT", tt.env)
			defer clearMongoEnv()

			cfg := DefaultConfig()
			assert.Equal(t, tt.expected.Name, cfg.Name)
		})
	}
}
