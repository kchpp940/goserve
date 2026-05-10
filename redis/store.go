package redis

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Host string
	Port uint16
	Pwd  string
	DB   int
}

type Store interface {
	GetInstance() *store
	Connect()
	Disconnect()
}

type RedisHealthProbe struct {
	store Store
	ready bool
}

func NewRedisHealthProbe(store Store) *RedisHealthProbe {
	return &RedisHealthProbe{
		store: store,
		ready: store != nil,
	}
}

func (p *RedisHealthProbe) Name() string {
	return "redis"
}

func (p *RedisHealthProbe) IsConfigured() bool {
	return p.ready && p.store != nil
}

func (p *RedisHealthProbe) Probe(ctx context.Context) error {
	if p.store == nil {
		return nil
	}

	instance := p.store.GetInstance()
	if instance == nil {
		return nil
	}

	if instance.Client == nil {
		return nil
	}

	_, err := instance.Ping(ctx).Result()
	if err != nil {
		return err
	}
	return nil
}

type store struct {
	*redis.Client
	context context.Context
}

func NewStore(context context.Context, config *Config) Store {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Host, config.Port),
		Password: config.Pwd,
		DB:       config.DB,
	})
	return &store{
		context: context,
		Client:  client,
	}
}

func (r *store) GetInstance() *store {
	return r
}

func (r *store) Connect() {
	fmt.Println("connecting to redis")
	pong, err := r.Ping(r.context).Result()
	if err != nil {
		panic(fmt.Errorf("could not connect to redis: %v", err))
	}
	fmt.Println("connected to Redis:", pong)
}

func (r *store) Disconnect() {
	fmt.Println("disconnecting redis...")
	err := r.Close()
	if err != nil {
		log.Panic(err)
	}
	fmt.Println("disconnected redis")
}
