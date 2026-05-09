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
	assert.Contains(t, rr.Body.String(), `"message":"something went wrong"`)
}

func TestErrorCatcherMiddleware_WithRequestID(t *testing.T) {
	testReqID := "test-request-id-panic-123"
	
	mockHandler := func(ctx *gin.Context) {
		network.SetRequestID(ctx, testReqID)
		panic(errors.New("panic with request id"))
	}

	rr := network.MockTestRootMiddleware(t, NewErrorCatcher(), mockHandler, nil)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"panic with request id"`)
	
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestErrorCatcherMiddleware_CombinedWithRequestIDMiddleware(t *testing.T) {
	testReqID := "test-request-id-combined-456"
	
	mockHandler := func(ctx *gin.Context) {
		panic(errors.New("combined middleware panic"))
	}

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	engine := gin.New()
	
	NewRequestID().Attach(engine)
	NewErrorCatcher().Attach(engine)
	engine.GET("/", mockHandler)
	
	req, err := http.NewRequest("GET", "/", nil)
	assert.NoError(t, err)
	req.Header.Set(network.RequestIDHeader, testReqID)
	
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"combined middleware panic"`)
	
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}
