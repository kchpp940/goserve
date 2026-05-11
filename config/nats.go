package config

import "time"

type NatsConfig struct {
	Url            string
	ServiceName    string
	ServiceVersion string
	Timeout        time.Duration
}
