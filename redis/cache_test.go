package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
)

type CacheTestData struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func TestCache_SetJSONGetJSON(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	ctx := context.Background()
	config := getMiniredisConfig(mr)

	store := NewStore(ctx, config)
	cache := NewCache[CacheTestData](store)

	testData := &CacheTestData{Name: "test", Value: 42}

	err = cache.SetJSON("cache-key", testData, 0)
	assert.NoError(t, err)

	result, err := cache.GetJSON("cache-key")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test", result.Name)
	assert.Equal(t, 42, result.Value)
}

func TestCache_SetJSONListGetJSONList(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	ctx := context.Background()
	config := getMiniredisConfig(mr)

	store := NewStore(ctx, config)
	cache := NewCache[CacheTestData](store)

	testData := []*CacheTestData{
		{Name: "test1", Value: 1},
		{Name: "test2", Value: 2},
		{Name: "test3", Value: 3},
	}

	err = cache.SetJSONList("cache-list-key", testData, 0)
	assert.NoError(t, err)

	result, err := cache.GetJSONList("cache-list-key")
	assert.NoError(t, err)
	assert.Len(t, result, 3)
	assert.Equal(t, "test1", result[0].Name)
	assert.Equal(t, 1, result[0].Value)
	assert.Equal(t, "test2", result[1].Name)
	assert.Equal(t, 2, result[1].Value)
	assert.Equal(t, "test3", result[2].Name)
	assert.Equal(t, 3, result[2].Value)
}

func TestCache_WithExpiration(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	ctx := context.Background()
	config := getMiniredisConfig(mr)

	store := NewStore(ctx, config)
	cache := NewCache[CacheTestData](store)

	testData := &CacheTestData{Name: "expiring", Value: 100}

	err = cache.SetJSON("expiring-key", testData, 5*time.Second)
	assert.NoError(t, err)

	result, err := cache.GetJSON("expiring-key")
	assert.NoError(t, err)
	assert.NotNil(t, result)

	mr.FastForward(10 * time.Second)

	_, err = cache.GetJSON("expiring-key")
	assert.Error(t, err, "should fail after expiration")
}
