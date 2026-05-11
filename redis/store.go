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

type store struct {
	*redis.Client
	ctx     context.Context
	adapter adapter
}

func NewStore(ctx context.Context, config *Config) Store {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Host, config.Port),
		Password: config.Pwd,
		DB:       config.DB,
	})

	return &store{
		Client:  client,
		ctx:     ctx,
		adapter: newAdapter(client).WithContext(ctx),
	}
}

func (r *store) GetInstance() *store {
	return r
}

func (r *store) getAdapter() adapter {
	return r.adapter
}

func (r *store) Connect() {
	fmt.Println("connecting to redis")
	pong, err := r.Ping(r.ctx).Result()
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
