package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestIsValidObjectID(t *testing.T) {
	validID := primitive.NewObjectID().Hex()
	invalidID := "invalid"

	assert.True(t, IsValidObjectID(validID))
	assert.False(t, IsValidObjectID(invalidID))
}

func TestNewClientOptionsConfigFromDbConfig(t *testing.T) {
	config := DbConfig{
		User:        "myuser",
		Pwd:         "mypassword123",
		Host:        "mongo.example.com",
		Port:        27018,
		Name:        "mydatabase",
		MinPoolSize: 3,
		MaxPoolSize: 50,
		Timeout:     30 * time.Second,
	}

	db := &database{
		context: context.Background(),
		config:  config,
	}

	opts := db.newClientOptions()

	assert.NotNil(t, opts)
	assert.Equal(t, "mongodb://myuser:mypassword123@mongo.example.com:27018/mydatabase", opts.GetURI())

	assert.NotNil(t, opts.Auth)
	assert.Equal(t, "myuser", opts.Auth.Username)
	assert.Equal(t, "mypassword123", opts.Auth.Password)
	assert.True(t, opts.Auth.PasswordSet)
	assert.Equal(t, "mydatabase", opts.Auth.AuthSource)

	assert.NotNil(t, opts.MinPoolSize)
	assert.Equal(t, uint64(3), *opts.MinPoolSize)

	assert.NotNil(t, opts.MaxPoolSize)
	assert.Equal(t, uint64(50), *opts.MaxPoolSize)
}

func TestPoolConfigMinMaxNotOverwritten(t *testing.T) {
	config := DbConfig{
		User:        "testuser",
		Pwd:         "testpwd",
		Host:        "localhost",
		Port:        27017,
		Name:        "testdb",
		MinPoolSize: 2,
		MaxPoolSize: 100,
		Timeout:     10 * time.Second,
	}

	db := &database{
		context: context.Background(),
		config:  config,
	}

	opts := db.newClientOptions()

	assert.NotNil(t, opts.MaxPoolSize)
	assert.Equal(t, uint64(100), *opts.MaxPoolSize, "MaxPoolSize should equal the configured max value")

	assert.NotNil(t, opts.MinPoolSize)
	assert.Equal(t, uint64(2), *opts.MinPoolSize, "MinPoolSize should equal the configured min value")

	assert.NotEqual(t, *opts.MinPoolSize, *opts.MaxPoolSize,
		"MinPoolSize and MaxPoolSize should not be equal after configuration")
}

func TestPoolConfigVariations(t *testing.T) {
	tests := []struct {
		name        string
		minPoolSize uint16
		maxPoolSize uint16
	}{
		{
			name:        "MinPoolSize < MaxPoolSize",
			minPoolSize: 5,
			maxPoolSize: 20,
		},
		{
			name:        "MinPoolSize = 0",
			minPoolSize: 0,
			maxPoolSize: 10,
		},
		{
			name:        "MaxPoolSize = 0",
			minPoolSize: 3,
			maxPoolSize: 0,
		},
		{
			name:        "Both set to zero",
			minPoolSize: 0,
			maxPoolSize: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DbConfig{
				User:        "testuser",
				Pwd:         "testpwd",
				Host:        "localhost",
				Port:        27017,
				Name:        "testdb",
				MinPoolSize: tt.minPoolSize,
				MaxPoolSize: tt.maxPoolSize,
				Timeout:     10 * time.Second,
			}

			db := &database{
				context: context.Background(),
				config:  config,
			}

			opts := db.newClientOptions()

			assert.NotNil(t, opts.MinPoolSize)
			assert.Equal(t, uint64(tt.minPoolSize), *opts.MinPoolSize)

			assert.NotNil(t, opts.MaxPoolSize)
			assert.Equal(t, uint64(tt.maxPoolSize), *opts.MaxPoolSize)
		})
	}
}
