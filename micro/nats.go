package micro

import (
	"fmt"
	"time"

	"github.com/afteracademy/goserve/v2/config"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"
)

type Config struct {
	NatsUrl            string
	NatsServiceName    string
	NatsServiceVersion string
	Timeout            time.Duration
}

func LoadConfig() (*Config, error) {
	oldCfg, err := config.LoadNatsConfig()
	if err != nil {
		return nil, err
	}
	return &Config{
		NatsUrl:            oldCfg.NatsUrl,
		NatsServiceName:    oldCfg.NatsServiceName,
		NatsServiceVersion: oldCfg.NatsServiceVersion,
		Timeout:            oldCfg.Timeout,
	}, nil
}

func MustLoadConfig() *Config {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

func DefaultConfig() *Config {
	return MustLoadConfig()
}

func NewNatsClientFromEnv() (NatsClient, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	return NewNatsClient(cfg), nil
}

func MustNewNatsClientFromEnv() NatsClient {
	client, err := NewNatsClientFromEnv()
	if err != nil {
		panic(err)
	}
	return client
}

type NatsClient interface {
	GetInstance() *natsClient
	Disconnect()
}

type natsClient struct {
	Conn    *nats.Conn
	Service micro.Service
	Timeout time.Duration
}

func (n *natsClient) GetInstance() *natsClient {
	return n
}

func (n *natsClient) Disconnect() {
	fmt.Println("disconnecting nats..")
	n.Conn.Close()
	fmt.Println("disconnected nats")
}

func NewNatsClient(config *Config) NatsClient {
	fmt.Println("connecting to nats..")

	nc, err := nats.Connect(config.NatsUrl)
	if err != nil {
		panic(err)
	}

	srv, err := micro.AddService(nc, micro.Config{
		Name:    config.NatsServiceName,
		Version: config.NatsServiceVersion,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("connected to nats")

	return &natsClient{
		Conn:    nc,
		Service: srv,
		Timeout: config.Timeout,
	}
}
