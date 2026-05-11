package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

type TestData struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	t.Cleanup(func() {
		client.Close()
		mr.Close()
	})

	return mr, client
}

func TestAdapter_SetGet(t *testing.T) {
	_, client := setupTestRedis(t)
	adapter := newAdapter(client)

	ctx := context.Background()

	err := adapter.Set(ctx, "key1", "value1", 0)
	assert.NoError(t, err)

	val, err := adapter.Get(ctx, "key1")
	assert.NoError(t, err)
	assert.Equal(t, "value1", val)
}

func TestAdapter_SetJSONGetJSON(t *testing.T) {
	_, client := setupTestRedis(t)
	adapter := newAdapter(client)

	ctx := context.Background()
	testData := &TestData{Name: "test", Value: 42}

	err := adapter.SetJSON(ctx, "json-key", testData, 0)
	assert.NoError(t, err)

	var result TestData
	err = adapter.GetJSON(ctx, "json-key", &result)
	assert.NoError(t, err)
	assert.Equal(t, "test", result.Name)
	assert.Equal(t, 42, result.Value)
}

func TestAdapter_SetNX_IdempotentLock(t *testing.T) {
	_, client := setupTestRedis(t)
	adapter := newAdapter(client)

	ctx := context.Background()

	ok, err := adapter.SetNX(ctx, "lock-key", "value", 10*time.Second)
	assert.NoError(t, err)
	assert.True(t, ok, "first SetNX should succeed")

	ok, err = adapter.SetNX(ctx, "lock-key", "another-value", 10*time.Second)
	assert.NoError(t, err)
	assert.False(t, ok, "second SetNX should fail (idempotent lock)")
}

func TestAdapter_ExpireAndTTL(t *testing.T) {
	mr, client := setupTestRedis(t)
	adapter := newAdapter(client)

	ctx := context.Background()

	err := adapter.Set(ctx, "ttl-key", "value", 0)
	assert.NoError(t, err)

	ok, err := adapter.Expire(ctx, "ttl-key", 30*time.Second)
	assert.NoError(t, err)
	assert.True(t, ok)

	ttl, err := adapter.TTL(ctx, "ttl-key")
	assert.NoError(t, err)
	assert.Greater(t, ttl, 0*time.Second)
	assert.LessOrEqual(t, ttl, 30*time.Second)

	mr.FastForward(35 * time.Second)

	ttl, err = adapter.TTL(ctx, "ttl-key")
	assert.NoError(t, err)
	assert.Less(t, ttl, 0*time.Second, "TTL should be negative after expiration")
}

func TestAdapter_KeyPrefix(t *testing.T) {
	mr, client := setupTestRedis(t)
	baseAdapter := newAdapter(client)
	adapter := baseAdapter.WithPrefix("myapp")

	ctx := context.Background()

	err := adapter.Set(ctx, "prefixed-key", "value", 0)
	assert.NoError(t, err)

	rawVal, err := mr.Get("myapp:prefixed-key")
	assert.NoError(t, err)
	assert.Equal(t, "value", rawVal)

	val, err := adapter.Get(ctx, "prefixed-key")
	assert.NoError(t, err)
	assert.Equal(t, "value", val)

	noPrefixAdapter := baseAdapter.WithPrefix("")
	err = noPrefixAdapter.Set(ctx, "no-prefix-key", "value2", 0)
	assert.NoError(t, err)

	rawVal2, err := mr.Get("no-prefix-key")
	assert.NoError(t, err)
	assert.Equal(t, "value2", rawVal2)
}

func TestAdapter_WithContext(t *testing.T) {
	_, client := setupTestRedis(t)

	ctx, cancel := context.WithCancel(context.Background())
	adapter := newAdapter(client).WithContext(ctx)

	err := adapter.Set(nil, "ctx-key", "value", 0)
	assert.NoError(t, err)

	val, err := adapter.Get(nil, "ctx-key")
	assert.NoError(t, err)
	assert.Equal(t, "value", val)

	cancel()

	_, err = adapter.Get(nil, "ctx-key")
	assert.Error(t, err, "should fail with canceled context")
}

func TestAdapter_ExistsAndDel(t *testing.T) {
	_, client := setupTestRedis(t)
	adapter := newAdapter(client)

	ctx := context.Background()

	count, err := adapter.Exists(ctx, "non-existent")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)

	err = adapter.Set(ctx, "exists-key", "value", 0)
	assert.NoError(t, err)

	count, err = adapter.Exists(ctx, "exists-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), count)

	delCount, err := adapter.Del(ctx, "exists-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), delCount)

	count, err = adapter.Exists(ctx, "exists-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
