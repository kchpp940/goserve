package middleware

import (
	"github.com/afteracademy/goserve/v2/network"
	"github.com/redis/go-redis/v9"
)

func NewIdempotency(redisClient *redis.Client) network.RootMiddleware {
	config := network.IdempotencyConfig{
		RedisClient: redisClient,
	}
	return network.NewIdempotency(config)
}

func NewIdempotencyWithConfig(config network.IdempotencyConfig) network.RootMiddleware {
	return network.NewIdempotency(config)
}
