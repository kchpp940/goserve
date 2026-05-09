package network

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSend_MixedError_Nil(t *testing.T) {
	gin.SetMode(gin.TestMode)

	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	SendMixedError(ctx, nil)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"something went wrong"`)
}

func TestSend_MixedError_Err(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	err := errors.New("test error")
	SendMixedError(ctx, err)
	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, err.Error()))
}

func TestSend_MixedError_UnauthorizedError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	err := NewUnauthorizedError("test message", nil)
	SendMixedError(ctx, err)
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
}

func TestSend_SuccessMsgResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	SendSuccessMsgResponse(ctx, "test message")

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, success_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
}

func TestSend_SuccessDataResponse_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	data := &MockPayload{
		Field: "t",
	}

	SendSuccessDataResponse(ctx, "test message", data)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "field must be at least 2 characters"))
	assert.NotContains(t, resp.Body.String(), fmt.Sprintf(`"data":%s`, `{"field":"test data"}`))
}

func TestSend_SuccessDataResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	data := struct {
		Field string `json:"field"`
	}{
		Field: "test data",
	}

	SendSuccessDataResponse(ctx, "test message", &data)

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, success_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"data":%s`, `{"field":"test data"}`))
}

func TestSend_SuccessMsgResponse_WithRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	testReqID := "test-request-id-resp-123"
	SetRequestID(ctx, testReqID)

	SendSuccessMsgResponse(ctx, "test message")

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, success_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
	
	respReqID := resp.Header().Get(RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestSend_ErrorResponse_WithRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	testReqID := "test-request-id-error-456"
	SetRequestID(ctx, testReqID)

	SendBadRequestError(ctx, "bad request error", nil)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"bad request error"`)
	
	respReqID := resp.Header().Get(RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestSend_MixedError_WithRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	testReqID := "test-request-id-mixed-789"
	SetRequestID(ctx, testReqID)

	err := NewUnauthorizedError("unauthorized test", nil)
	SendMixedError(ctx, err)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), `"message":"unauthorized test"`)
	
	respReqID := resp.Header().Get(RequestIDHeader)
	assert.Equal(t, testReqID, respReqID)
}

func TestRouter_DefaultRequestIDMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("NewRouter should have RequestID middleware by default", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		mockHandler := func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.NotEmpty(t, reqID, "Request ID should be set by default middleware")
			SendSuccessMsgResponse(ctx, "success")
		}

		engine.GET("/test", mockHandler)

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		respReqID := rr.Header().Get(RequestIDHeader)
		assert.NotEmpty(t, respReqID, "Response should contain request ID")
	})

	t.Run("Request ID from request header should be preserved", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		testReqID := "preserved-request-id-12345"

		mockHandler := func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.Equal(t, testReqID, reqID, "Request ID from header should be preserved")
			SendSuccessMsgResponse(ctx, "success")
		}

		engine.GET("/test", mockHandler)

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set(RequestIDHeader, testReqID)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		respReqID := rr.Header().Get(RequestIDHeader)
		assert.Equal(t, testReqID, respReqID, "Response should contain the same request ID from request")
	})
}

func TestRouter_DuplicateRequestIDMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("manually mounting RequestID middleware again should not override existing request ID", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		router.LoadRootMiddlewares([]RootMiddleware{
			NewRequestID(),
		})

		testReqID := "original-request-id-67890"

		mockHandler := func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.Equal(t, testReqID, reqID, "Request ID should not be overwritten by duplicate middleware")
			SendSuccessMsgResponse(ctx, "success")
		}

		engine.GET("/test", mockHandler)

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set(RequestIDHeader, testReqID)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		respReqID := rr.Header().Get(RequestIDHeader)
		assert.Equal(t, testReqID, respReqID, "Response header should contain the original request ID")
	})

	t.Run("duplicate middleware should not cause unstable response headers", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		router.LoadRootMiddlewares([]RootMiddleware{
			NewRequestID(),
			NewRequestID(),
			NewRequestID(),
		})

		testReqID := "stable-request-id-55555"

		mockHandler := func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.Equal(t, testReqID, reqID, "Request ID should remain stable with multiple middleware mounts")
			SendSuccessMsgResponse(ctx, "success")
		}

		engine.GET("/test", mockHandler)

		for i := 0; i < 5; i++ {
			rr := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/test", nil)
			req.Header.Set(RequestIDHeader, testReqID)
			engine.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code)
			respReqID := rr.Header().Get(RequestIDHeader)
			assert.Equal(t, testReqID, respReqID, "Response header should be consistent across multiple requests")
		}
	})

	t.Run("duplicate middleware without incoming request ID should generate stable IDs", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		router.LoadRootMiddlewares([]RootMiddleware{
			NewRequestID(),
		})

		var firstReqID string
		mockHandler := func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			if firstReqID == "" {
				firstReqID = reqID
			}
			assert.NotEmpty(t, reqID, "Request ID should be generated")
			SendSuccessMsgResponse(ctx, "success")
		}

		engine.GET("/test", mockHandler)

		for i := 0; i < 3; i++ {
			rr := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/test", nil)
			engine.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code)
			respReqID := rr.Header().Get(RequestIDHeader)
			assert.NotEmpty(t, respReqID, "Response should contain a generated request ID")
		}
	})
}
