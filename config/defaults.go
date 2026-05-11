package config

import "time"

func getDefaultConfig(env Environment) Config {
	return Config{
		App:      getDefaultAppConfig(env),
		Redis:    getDefaultRedisConfig(env),
		Mongo:    getDefaultMongoConfig(env),
		Postgres: getDefaultPostgresConfig(env),
		Nats:     getDefaultNatsConfig(env),
	}
}

func getDefaultAppConfig(env Environment) AppConfig {
	defaults := map[Environment]AppConfig{
		Development: {
			Environment: Development,
			Name:        "goserve",
			Version:     "1.0.0",
			Port:        8080,
			Timeout:     30 * time.Second,
		},
		Test: {
			Environment: Test,
			Name:        "goserve-test",
			Version:     "1.0.0",
			Port:        8080,
			Timeout:     10 * time.Second,
		},
		Production: {
			Environment: Production,
			Name:        "goserve",
			Version:     "1.0.0",
			Port:        80,
			Timeout:     60 * time.Second,
		},
	}

	if cfg, ok := defaults[env]; ok {
		return cfg
	}
	return defaults[Development]
}

func getDefaultRedisConfig(env Environment) RedisConfig {
	defaults := map[Environment]RedisConfig{
		Development: {
			Host: "localhost",
			Port: 6379,
			Pwd:  "",
			DB:   0,
		},
		Test: {
			Host: "localhost",
			Port: 6379,
			Pwd:  "",
			DB:   1,
		},
		Production: {
			Host: "localhost",
			Port: 6379,
			Pwd:  "",
			DB:   0,
		},
	}

	if cfg, ok := defaults[env]; ok {
		return cfg
	}
	return defaults[Development]
}

func getDefaultMongoConfig(env Environment) MongoConfig {
	defaults := map[Environment]MongoConfig{
		Development: {
			User:        "mongo",
			Pwd:         "mongo",
			Host:        "localhost",
			Port:        27017,
			Name:        "goserve",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
		},
		Test: {
			User:        "mongo",
			Pwd:         "mongo",
			Host:        "localhost",
			Port:        27017,
			Name:        "goserve_test",
			MinPoolSize: 2,
			MaxPoolSize: 10,
			Timeout:     5 * time.Second,
		},
		Production: {
			User:        "mongo",
			Pwd:         "mongo",
			Host:        "localhost",
			Port:        27017,
			Name:        "goserve",
			MinPoolSize: 10,
			MaxPoolSize: 200,
			Timeout:     30 * time.Second,
		},
	}

	if cfg, ok := defaults[env]; ok {
		return cfg
	}
	return defaults[Development]
}

func getDefaultPostgresConfig(env Environment) PostgresConfig {
	defaults := map[Environment]PostgresConfig{
		Development: {
			User:        "postgres",
			Pwd:         "postgres",
			Host:        "localhost",
			Port:        5432,
			Name:        "goserve",
			MinPoolSize: 5,
			MaxPoolSize: 100,
			Timeout:     10 * time.Second,
			SSLMode:     "disable",
		},
		Test: {
			User:        "postgres",
			Pwd:         "postgres",
			Host:        "localhost",
			Port:        5432,
			Name:        "goserve_test",
			MinPoolSize: 2,
			MaxPoolSize: 10,
			Timeout:     5 * time.Second,
			SSLMode:     "disable",
		},
		Production: {
			User:        "postgres",
			Pwd:         "postgres",
			Host:        "localhost",
			Port:        5432,
			Name:        "goserve",
			MinPoolSize: 10,
			MaxPoolSize: 200,
			Timeout:     30 * time.Second,
			SSLMode:     "require",
		},
	}

	if cfg, ok := defaults[env]; ok {
		return cfg
	}
	return defaults[Development]
}

func getDefaultNatsConfig(env Environment) NatsConfig {
	defaults := map[Environment]NatsConfig{
		Development: {
			Url:            "nats://localhost:4222",
			ServiceName:    "goserve",
			ServiceVersion: "1.0.0",
			Timeout:        30 * time.Second,
		},
		Test: {
			Url:            "nats://localhost:4222",
			ServiceName:    "goserve-test",
			ServiceVersion: "1.0.0",
			Timeout:        10 * time.Second,
		},
		Production: {
			Url:            "nats://localhost:4222",
			ServiceName:    "goserve",
			ServiceVersion: "1.0.0",
			Timeout:        60 * time.Second,
		},
	}

	if cfg, ok := defaults[env]; ok {
		return cfg
	}
	return defaults[Development]
}
