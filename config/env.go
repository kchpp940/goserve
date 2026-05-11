package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	envPrefix = "GOSERVE"
)

type envLoader struct {
	prefix string
}

func newEnvLoader() *envLoader {
	return &envLoader{prefix: envPrefix}
}

func (l *envLoader) getKey(name string) string {
	if l.prefix == "" {
		return name
	}
	return fmt.Sprintf("%s_%s", l.prefix, name)
}

func (l *envLoader) getString(name string, defaultValue string) string {
	value, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return defaultValue
	}
	return value
}

func (l *envLoader) getInt(name string, defaultValue int) int {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func (l *envLoader) getUint16(name string, defaultValue uint16) uint16 {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return defaultValue
	}
	value, err := strconv.ParseUint(valueStr, 10, 16)
	if err != nil {
		return defaultValue
	}
	return uint16(value)
}

func (l *envLoader) getDuration(name string, defaultValue time.Duration) time.Duration {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func (l *envLoader) getEnvironment(name string, defaultValue Environment) Environment {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return defaultValue
	}
	env := Environment(valueStr)
	if !env.IsValid() {
		return defaultValue
	}
	return env
}

func (l *envLoader) lookupString(name string) (string, bool) {
	return os.LookupEnv(l.getKey(name))
}

func (l *envLoader) lookupInt(name string) (int, bool) {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return 0, false
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, false
	}
	return value, true
}

func (l *envLoader) lookupUint16(name string) (uint16, bool) {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return 0, false
	}
	value, err := strconv.ParseUint(valueStr, 10, 16)
	if err != nil {
		return 0, false
	}
	return uint16(value), true
}

func (l *envLoader) lookupDuration(name string) (time.Duration, bool) {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return 0, false
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return 0, false
	}
	return value, true
}

func (l *envLoader) lookupEnvironment(name string) (Environment, bool) {
	valueStr, exists := os.LookupEnv(l.getKey(name))
	if !exists {
		return "", false
	}
	env := Environment(valueStr)
	if !env.IsValid() {
		return "", false
	}
	return env, true
}
