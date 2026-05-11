package config

type RedisConfig struct {
	Host string
	Port uint16
	Pwd  string
	DB   int
}
