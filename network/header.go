package network

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ApiKeyHeader        = "x-api-key"
	AuthorizationHeader = "Authorization"
	RequestIDHeader     = "x-request-id"
)

type requestIDKey struct{}

func GenerateRequestID() string {
	return uuid.New().String()
}

func GetRequestID(ctx *gin.Context) string {
	if reqID, exists := ctx.Get(RequestIDHeader); exists {
		if str, ok := reqID.(string); ok {
			return str
		}
	}
	return ""
}

func SetRequestID(ctx *gin.Context, id string) {
	ctx.Set(RequestIDHeader, id)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}
