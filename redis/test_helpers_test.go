package redis

import (
	"net"

	"github.com/alicebob/miniredis/v2"
)

func getMiniredisConfig(mr *miniredis.Miniredis) *Config {
	addr := mr.Addr()
	host, portStr, _ := net.SplitHostPort(addr)
	var port uint16
	if p, err := net.LookupPort("tcp", portStr); err == nil {
		port = uint16(p)
	}

	return &Config{
		Host: host,
		Port: port,
		Pwd:  "",
		DB:   0,
	}
}
