package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type adapter interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	GetBytes(ctx context.Context, key string) ([]byte, error)
	Exists(ctx context.Context, key string) (int64, error)
	Del(ctx context.Context, keys ...string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) (bool, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	GetJSON(ctx context.Context, key string, dest interface{}) error
	WithPrefix(prefix string) adapter
	WithContext(ctx context.Context) adapter
	getClient() *redis.Client
}

type redisAdapter struct {
	client *redis.Client
	prefix string
	ctx    context.Context
}

func newAdapter(client *redis.Client) adapter {
	return &redisAdapter{
		client: client,
		ctx:    context.Background(),
	}
}

func (a *redisAdapter) buildKey(key string) string {
	if a.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", a.prefix, key)
}

func (a *redisAdapter) getCtx(ctx context.Context) context.Context {
	if ctx != nil {
		return ctx
	}
	return a.ctx
}

func (a *redisAdapter) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return a.client.Set(a.getCtx(ctx), a.buildKey(key), value, expiration).Err()
}

func (a *redisAdapter) Get(ctx context.Context, key string) (string, error) {
	return a.client.Get(a.getCtx(ctx), a.buildKey(key)).Result()
}

func (a *redisAdapter) GetBytes(ctx context.Context, key string) ([]byte, error) {
	return a.client.Get(a.getCtx(ctx), a.buildKey(key)).Bytes()
}

func (a *redisAdapter) Exists(ctx context.Context, key string) (int64, error) {
	return a.client.Exists(a.getCtx(ctx), a.buildKey(key)).Result()
}

func (a *redisAdapter) Del(ctx context.Context, keys ...string) (int64, error) {
	buildedKeys := make([]string, len(keys))
	for i, key := range keys {
		buildedKeys[i] = a.buildKey(key)
	}
	return a.client.Del(a.getCtx(ctx), buildedKeys...).Result()
}

func (a *redisAdapter) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return a.client.Expire(a.getCtx(ctx), a.buildKey(key), expiration).Result()
}

func (a *redisAdapter) TTL(ctx context.Context, key string) (time.Duration, error) {
	return a.client.TTL(a.getCtx(ctx), a.buildKey(key)).Result()
}

func (a *redisAdapter) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return a.client.SetNX(a.getCtx(ctx), a.buildKey(key), value, expiration).Result()
}

func (a *redisAdapter) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return a.Set(ctx, key, data, expiration)
}

func (a *redisAdapter) GetJSON(ctx context.Context, key string, dest interface{}) error {
	data, err := a.GetBytes(ctx, key)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}
	return nil
}

func (a *redisAdapter) WithPrefix(prefix string) adapter {
	return &redisAdapter{
		client: a.client,
		prefix: prefix,
		ctx:    a.ctx,
	}
}

func (a *redisAdapter) WithContext(ctx context.Context) adapter {
	return &redisAdapter{
		client: a.client,
		prefix: a.prefix,
		ctx:    ctx,
	}
}

func (a *redisAdapter) getClient() *redis.Client {
	return a.client
}
