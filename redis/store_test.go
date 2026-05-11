package redis

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
)

func TestStore_BackwardCompatibility(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	config := getMiniredisConfig(mr)

	ctx := context.Background()
	store := NewStore(ctx, config)

	assert.NotNil(t, store)
	assert.NotNil(t, store.GetInstance())
	assert.NotNil(t, store.GetInstance().getAdapter())

	adapter := store.GetInstance().getAdapter()
	err = adapter.Set(ctx, "compat-key", "value", 0)
	assert.NoError(t, err)

	val, err := adapter.Get(ctx, "compat-key")
	assert.NoError(t, err)
	assert.Equal(t, "value", val)
}

func TestStore_GetInstance_BackwardCompatibility(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	config := getMiniredisConfig(mr)

	ctx := context.Background()
	store := NewStore(ctx, config)

	instance := store.GetInstance()
	assert.NotNil(t, instance)

	err = instance.Set(ctx, "direct-key", "direct-value", 0).Err()
	assert.NoError(t, err)

	val, err := instance.Get(ctx, "direct-key").Result()
	assert.NoError(t, err)
	assert.Equal(t, "direct-value", val)
}

func TestConfig_BackwardCompatibility(t *testing.T) {
	config := &Config{
		Host: "localhost",
		Port: 6379,
		Pwd:  "password",
		DB:   1,
	}

	assert.Equal(t, "localhost", config.Host)
	assert.Equal(t, uint16(6379), config.Port)
	assert.Equal(t, "password", config.Pwd)
	assert.Equal(t, 1, config.DB)
}

func TestStore_Interface_Unchanged(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	config := getMiniredisConfig(mr)

	ctx := context.Background()
	s := NewStore(ctx, config)

	_ = s.GetInstance()

	type expectedInterface interface {
		GetInstance() *store
		Connect()
		Disconnect()
	}

	var _ expectedInterface = s
}
