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

func TestRequestIDMiddleware_GenerateNew(t *testing.T) {
	mockHandler := func(ctx *gin.Context) {
		reqID := network.GetRequestID(ctx)
		assert.NotEmpty(t, reqID)
		network.SendSuccessMsgResponse(ctx, "success")
	}

	rr := network.MockTestRootMiddleware(t, NewRequestID(), mockHandler, nil)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"success"`)
	
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.NotEmpty(t, respReqID)
}

func TestRequestIDMiddleware_PassThrough(t *testing.T) {
	testReqID := "test-request-id-12345"
	
	mockHandler := func(ctx *gin.Context) {
		reqID := network.GetRequestID(ctx)
		assert.Equal(t, testReqID, reqID)
		network.SendSuccessMsgResponse(ctx, "success")
	}

	headers := map[string]string{
		network.RequestIDHeader: testReqID,
	}

	rr := network.MockTestRootMiddleware(t, NewRequestID(), mockHandler, headers)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"success"`)
	
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestRequestIDMiddleware_WithErrorResponse(t *testing.T) {
	testReqID := "test-request-id-error"
	
	mockHandler := func(ctx *gin.Context) {
		reqID := network.GetRequestID(ctx)
		assert.Equal(t, testReqID, reqID)
		network.SendBadRequestError(ctx, "bad request", nil)
	}

	headers := map[string]string{
		network.RequestIDHeader: testReqID,
	}

	rr := network.MockTestRootMiddleware(t, NewRequestID(), mockHandler, headers)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"bad request"`)
	
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestRequestIDMiddleware_WithPanic(t *testing.T) {
	testReqID := "test-request-id-panic"
	
	mockHandler := func(ctx *gin.Context) {
		reqID := network.GetRequestID(ctx)
		assert.Equal(t, testReqID, reqID)
		panic(errors.New("panic test"))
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
	assert.Contains(t, rr.Body.String(), `"message":"panic test"`)
	respReqID := rr.Header().Get(network.RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}
