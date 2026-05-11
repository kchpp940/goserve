package config

import "time"

type OldRedisConfig struct {
	Host string
	Port uint16
	Pwd  string
	DB   int
}

type OldMongoConfig struct {
	User        string
	Pwd         string
	Host        string
	Port        uint16
	Name        string
	MinPoolSize uint16
	MaxPoolSize uint16
	Timeout     time.Duration
}

type OldPostgresConfig struct {
	User        string
	Pwd         string
	Host        string
	Port        uint16
	Name        string
	MinPoolSize uint16
	MaxPoolSize uint16
	Timeout     time.Duration
	SSLMode     string
}

type OldNatsConfig struct {
	NatsUrl            string
	NatsServiceName    string
	NatsServiceVersion string
	Timeout            time.Duration
}

func (c *Config) ToOldRedisConfig() OldRedisConfig {
	return OldRedisConfig{
		Host: c.Redis.Host,
		Port: c.Redis.Port,
		Pwd:  c.Redis.Pwd,
		DB:   c.Redis.DB,
	}
}

func (c *Config) ToOldMongoConfig() OldMongoConfig {
	return OldMongoConfig{
		User:        c.Mongo.User,
		Pwd:         c.Mongo.Pwd,
		Host:        c.Mongo.Host,
		Port:        c.Mongo.Port,
		Name:        c.Mongo.Name,
		MinPoolSize: c.Mongo.MinPoolSize,
		MaxPoolSize: c.Mongo.MaxPoolSize,
		Timeout:     c.Mongo.Timeout,
	}
}

func (c *Config) ToOldPostgresConfig() OldPostgresConfig {
	return OldPostgresConfig{
		User:        c.Postgres.User,
		Pwd:         c.Postgres.Pwd,
		Host:        c.Postgres.Host,
		Port:        c.Postgres.Port,
		Name:        c.Postgres.Name,
		MinPoolSize: c.Postgres.MinPoolSize,
		MaxPoolSize: c.Postgres.MaxPoolSize,
		Timeout:     c.Postgres.Timeout,
		SSLMode:     c.Postgres.SSLMode,
	}
}

func (c *Config) ToOldNatsConfig() OldNatsConfig {
	return OldNatsConfig{
		NatsUrl:            c.Nats.Url,
		NatsServiceName:    c.Nats.ServiceName,
		NatsServiceVersion: c.Nats.ServiceVersion,
		Timeout:            c.Nats.Timeout,
	}
}

func LoadRedisConfig() (*OldRedisConfig, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	oldCfg := cfg.ToOldRedisConfig()
	return &oldCfg, nil
}

func MustLoadRedisConfig() *OldRedisConfig {
	cfg, err := LoadRedisConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadMongoConfig() (*OldMongoConfig, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	oldCfg := cfg.ToOldMongoConfig()
	return &oldCfg, nil
}

func MustLoadMongoConfig() *OldMongoConfig {
	cfg, err := LoadMongoConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadPostgresConfig() (*OldPostgresConfig, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	oldCfg := cfg.ToOldPostgresConfig()
	return &oldCfg, nil
}

func MustLoadPostgresConfig() *OldPostgresConfig {
	cfg, err := LoadPostgresConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadNatsConfig() (*OldNatsConfig, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	oldCfg := cfg.ToOldNatsConfig()
	return &oldCfg, nil
}

func MustLoadNatsConfig() *OldNatsConfig {
	cfg, err := LoadNatsConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}
