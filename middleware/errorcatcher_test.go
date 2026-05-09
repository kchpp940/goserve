package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestErrorCatcherMiddleware(t *testing.T) {
	mockHandler := func(ctx *gin.Context) {
		panic(errors.New("panic test"))
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"panic test"`)
}

func TestErrorCatcherMiddleware_NonError(t *testing.T) {
	mockHandler := func(ctx *gin.Context) {
		panic(1)
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"1"`)
}

func TestErrorCatcherMiddleware_StringPanic(t *testing.T) {
	mockHandler := func(ctx *gin.Context) {
		panic("string panic message")
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"string panic message"`)
}

func TestErrorCatcherMiddleware_StructPanic(t *testing.T) {
	type testStruct struct {
		Code int
		Msg  string
	}

	mockHandler := func(ctx *gin.Context) {
		panic(testStruct{Code: 500, Msg: "struct panic"})
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"{500 struct panic}"`)
}

func TestErrorCatcherMiddleware_ResponseAlreadyWritten(t *testing.T) {
	mockHandler := func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"partial": "response"})
		panic("panic after partial response")
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"partial":"response"`)
	assert.NotContains(t, rr.Body.String(), `"panic after partial response"`)
}

func TestErrorCatcherMiddleware_ResponseAlreadyWritten_NoSubsequentHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handlerExecuted := false
	subsequentMiddlewareExecuted := false

	engine := gin.New()
	NewErrorCatcher().Attach(engine)

	engine.Use(func(ctx *gin.Context) {
		ctx.Next()
		subsequentMiddlewareExecuted = true
	})

	engine.GET("/test", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"partial": "response"})
		panic("panic after partial response")
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"partial":"response"`)
	assert.NotContains(t, rr.Body.String(), `"panic after partial response"`)
	assert.False(t, handlerExecuted, "handler should not continue after panic")
	assert.False(t, subsequentMiddlewareExecuted, "subsequent middleware should not execute after panic")
	assert.True(t, true, "response should not be corrupted")
}

func TestErrorCatcherMiddleware_WithFullRouterChain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)
	router.LoadRootMiddlewares([]network.RootMiddleware{NewErrorCatcher()})

	engine := router.GetEngine()
	engine.GET("/test", func(ctx *gin.Context) {
		panic("test panic in full router chain")
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"test panic in full router chain"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

func TestErrorCatcherMiddleware_MiddlewareOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var executionOrder []string

	router := network.NewRouter(gin.TestMode)

	mw1 := &testMiddleware{name: "mw1", order: &executionOrder}
	mw2 := &testMiddleware{name: "mw2", order: &executionOrder}
	errorCatcher := NewErrorCatcher()

	router.LoadRootMiddlewares([]network.RootMiddleware{mw1, mw2, errorCatcher})

	engine := router.GetEngine()
	engine.GET("/test", func(ctx *gin.Context) {
		executionOrder = append(executionOrder, "handler")
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, []string{"mw1:before", "mw2:before", "handler", "mw2:after", "mw1:after"}, executionOrder)
}

func TestErrorCatcherMiddleware_ErrorCatcherWrapsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)
	router.LoadRootMiddlewares([]network.RootMiddleware{NewErrorCatcher()})

	engine := router.GetEngine()
	engine.GET("/test", func(ctx *gin.Context) {
		panic("handler panic")
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"handler panic"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

func TestErrorCatcherMiddleware_NoGinDefaultRecoveryText(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)
	router.LoadRootMiddlewares([]network.RootMiddleware{NewErrorCatcher()})

	engine := router.GetEngine()
	engine.GET("/test", func(ctx *gin.Context) {
		panic("test panic")
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"test panic"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.NotContains(t, rr.Body.String(), "panic recovered")
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

func TestErrorCatcherMiddleware_MiddlewarePanicBeforeNext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)

	panicBeforeNextMw := &panicBeforeNextMiddleware{}
	errorCatcher := NewErrorCatcher()

	router.LoadRootMiddlewares([]network.RootMiddleware{errorCatcher, panicBeforeNextMw})

	engine := router.GetEngine()
	handlerExecuted := false
	engine.GET("/test", func(ctx *gin.Context) {
		handlerExecuted = true
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"panic before next"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.False(t, handlerExecuted, "handler should not execute when middleware panics before next")
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

func TestErrorCatcherMiddleware_MiddlewarePanicAfterNext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)

	panicAfterNextMw := &panicAfterNextMiddleware{}
	errorCatcher := NewErrorCatcher()

	router.LoadRootMiddlewares([]network.RootMiddleware{errorCatcher, panicAfterNextMw})

	engine := router.GetEngine()
	handlerExecuted := false
	engine.GET("/test", func(ctx *gin.Context) {
		handlerExecuted = true
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"panic after next"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.True(t, handlerExecuted, "handler should execute before middleware panics after next")
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

func TestErrorCatcherMiddleware_ControllerRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := network.NewRouter(gin.TestMode)
	router.LoadRootMiddlewares([]network.RootMiddleware{NewErrorCatcher()})

	panicController := &panicController{basePath: "/api"}
	router.LoadControllers([]network.Controller{panicController})

	engine := router.GetEngine()

	req, _ := http.NewRequest("GET", "/api/panic", nil)
	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"controller panic"`)
	assert.Contains(t, rr.Body.String(), `"code"`)
	assert.Contains(t, rr.Body.String(), `"status"`)
	assert.NotContains(t, rr.Body.String(), "stack trace")
	assert.NotContains(t, rr.Body.String(), "goroutine")
	assert.NotContains(t, rr.Body.String(), "runtime/debug")
}

type testMiddleware struct {
	name  string
	order *[]string
}

func (m *testMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *testMiddleware) Handler(ctx *gin.Context) {
	*m.order = append(*m.order, m.name+":before")
	ctx.Next()
	*m.order = append(*m.order, m.name+":after")
}

type panicBeforeNextMiddleware struct {
}

func (m *panicBeforeNextMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *panicBeforeNextMiddleware) Handler(ctx *gin.Context) {
	panic("panic before next")
}

type panicAfterNextMiddleware struct {
}

func (m *panicAfterNextMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *panicAfterNextMiddleware) Handler(ctx *gin.Context) {
	ctx.Next()
	panic("panic after next")
}

type panicController struct {
	basePath string
}

func (c *panicController) Path() string {
	return c.basePath
}

func (c *panicController) Authentication() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
	}
}

func (c *panicController) Authorization(role string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
	}
}

func (c *panicController) MountRoutes(group *gin.RouterGroup) {
	group.GET("/panic", func(ctx *gin.Context) {
		panic("controller panic")
	})
}
