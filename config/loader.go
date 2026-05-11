package config

import "os"

type LoaderOption func(*Loader)

type Loader struct {
	envLoader    *envLoader
	validateFlag bool
}

func WithValidation(enabled bool) LoaderOption {
	return func(l *Loader) {
		l.validateFlag = enabled
	}
}

func NewLoader(options ...LoaderOption) *Loader {
	l := &Loader{
		envLoader:    newEnvLoader(),
		validateFlag: true,
	}
	for _, opt := range options {
		opt(l)
	}
	return l
}

func (l *Loader) Load() (*Config, error) {
	env := l.envLoader.getEnvironment("ENVIRONMENT", Development)
	cfg := getDefaultConfig(env)
	l.loadFromEnv(&cfg)
	if l.validateFlag {
		if err := Validate(&cfg); err != nil {
			return nil, err
		}
	}
	return &cfg, nil
}

func (l *Loader) loadFromEnv(cfg *Config) {
	if env, ok := l.envLoader.lookupEnvironment("ENVIRONMENT"); ok {
		cfg.App.Environment = env
	}
	if value, ok := l.envLoader.lookupString("APP_NAME"); ok {
		cfg.App.Name = value
	}
	if value, ok := l.envLoader.lookupString("APP_VERSION"); ok {
		cfg.App.Version = value
	}
	if value, ok := l.envLoader.lookupUint16("APP_PORT"); ok {
		cfg.App.Port = value
	}
	if value, ok := l.envLoader.lookupDuration("APP_TIMEOUT"); ok {
		cfg.App.Timeout = value
	}

	if value, ok := l.envLoader.lookupString("REDIS_HOST"); ok {
		cfg.Redis.Host = value
	}
	if value, ok := l.envLoader.lookupUint16("REDIS_PORT"); ok {
		cfg.Redis.Port = value
	}
	if value, ok := l.envLoader.lookupString("REDIS_PWD"); ok {
		cfg.Redis.Pwd = value
	}
	if value, ok := l.envLoader.lookupInt("REDIS_DB"); ok {
		cfg.Redis.DB = value
	}

	if value, ok := l.envLoader.lookupString("MONGO_USER"); ok {
		cfg.Mongo.User = value
	}
	if value, ok := l.envLoader.lookupString("MONGO_PWD"); ok {
		cfg.Mongo.Pwd = value
	}
	if value, ok := l.envLoader.lookupString("MONGO_HOST"); ok {
		cfg.Mongo.Host = value
	}
	if value, ok := l.envLoader.lookupUint16("MONGO_PORT"); ok {
		cfg.Mongo.Port = value
	}
	if value, ok := l.envLoader.lookupString("MONGO_NAME"); ok {
		cfg.Mongo.Name = value
	}
	if value, ok := l.envLoader.lookupUint16("MONGO_MIN_POOL_SIZE"); ok {
		cfg.Mongo.MinPoolSize = value
	}
	if value, ok := l.envLoader.lookupUint16("MONGO_MAX_POOL_SIZE"); ok {
		cfg.Mongo.MaxPoolSize = value
	}
	if value, ok := l.envLoader.lookupDuration("MONGO_TIMEOUT"); ok {
		cfg.Mongo.Timeout = value
	}

	if value, ok := l.envLoader.lookupString("POSTGRES_USER"); ok {
		cfg.Postgres.User = value
	}
	if value, ok := l.envLoader.lookupString("POSTGRES_PWD"); ok {
		cfg.Postgres.Pwd = value
	}
	if value, ok := l.envLoader.lookupString("POSTGRES_HOST"); ok {
		cfg.Postgres.Host = value
	}
	if value, ok := l.envLoader.lookupUint16("POSTGRES_PORT"); ok {
		cfg.Postgres.Port = value
	}
	if value, ok := l.envLoader.lookupString("POSTGRES_NAME"); ok {
		cfg.Postgres.Name = value
	}
	if value, ok := l.envLoader.lookupUint16("POSTGRES_MIN_POOL_SIZE"); ok {
		cfg.Postgres.MinPoolSize = value
	}
	if value, ok := l.envLoader.lookupUint16("POSTGRES_MAX_POOL_SIZE"); ok {
		cfg.Postgres.MaxPoolSize = value
	}
	if value, ok := l.envLoader.lookupDuration("POSTGRES_TIMEOUT"); ok {
		cfg.Postgres.Timeout = value
	}
	if value, ok := l.envLoader.lookupString("POSTGRES_SSL_MODE"); ok {
		cfg.Postgres.SSLMode = value
	}

	if value, ok := l.envLoader.lookupString("NATS_URL"); ok {
		cfg.Nats.Url = value
	}
	if value, ok := l.envLoader.lookupString("NATS_SERVICE_NAME"); ok {
		cfg.Nats.ServiceName = value
	}
	if value, ok := l.envLoader.lookupString("NATS_SERVICE_VERSION"); ok {
		cfg.Nats.ServiceVersion = value
	}
	if value, ok := l.envLoader.lookupDuration("NATS_TIMEOUT"); ok {
		cfg.Nats.Timeout = value
	}
}

func Load() (*Config, error) {
	return NewLoader().Load()
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

func Getenv(key string) string {
	return os.Getenv(key)
}
