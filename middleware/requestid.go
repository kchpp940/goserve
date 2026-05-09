package middleware

import (
	"github.com/afteracademy/goserve/v2/network"
)

func NewRequestID() network.RootMiddleware {
	return network.NewRequestID()
}
