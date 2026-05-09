package middleware

import (
	"fmt"
	"log"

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
			if ctx.Writer.Written() {
				log.Printf("[ERROR] panic occurred but response already written: %v", r)
				ctx.Abort()
				return
			}

			var err error
			var message string

			switch v := r.(type) {
			case error:
				err = v
				message = v.Error()
			case string:
				err = fmt.Errorf("%s", v)
				message = v
			default:
				err = fmt.Errorf("%v", v)
				message = fmt.Sprintf("%v", v)
			}

			network.SendInternalServerError(ctx, message, err)
			ctx.Abort()
		}
	}()
	ctx.Next()
}
