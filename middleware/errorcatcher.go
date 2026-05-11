package middleware

import (
	"log/slog"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/gin-gonic/gin"
)

type errorCatcher struct {
}

func NewErrorCatcher() network.RootMiddleware {
	return &errorCatcher{}
}

func (m *errorCatcher) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *errorCatcher) Handler(ctx *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			reqID := network.GetRequestID(ctx)
			if reqID == "" {
				reqID = network.GenerateRequestID()
				network.SetRequestID(ctx, reqID)
			}
			ctx.Header(network.RequestIDHeader, reqID)

			var err error
			var message string
			if e, ok := r.(error); ok {
				err = e
				message = e.Error()
			} else {
				message = "something went wrong"
			}

			slog.Error(
				"panic recovered",
				"request_id", reqID,
				"method", ctx.Request.Method,
				"path", ctx.Request.URL.Path,
				"panic_value", r,
			)

			network.SendInternalServerError(ctx, message, err)
			ctx.Abort()
		}
	}()
	ctx.Next()
}
