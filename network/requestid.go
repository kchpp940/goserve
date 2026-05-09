package network

import (
	"github.com/gin-gonic/gin"
)

type requestID struct {
}

func NewRequestID() RootMiddleware {
	return &requestID{}
}

func (m *requestID) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *requestID) Handler(ctx *gin.Context) {
	reqID := GetRequestID(ctx)
	if reqID == "" {
		reqID = ctx.GetHeader(RequestIDHeader)
	}
	if reqID == "" {
		reqID = GenerateRequestID()
	}

	SetRequestID(ctx, reqID)

	ctx.Next()

	ctx.Header(RequestIDHeader, reqID)
}
