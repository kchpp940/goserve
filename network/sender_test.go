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
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	SendMixedError(ctx, nil)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"something went wrong"`)
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_MixedError_Err(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	err := errors.New("test error")
	SendMixedError(ctx, err)
	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, err.Error()))
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_MixedError_UnauthorizedError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	err := NewUnauthorizedError("test message", nil)
	SendMixedError(ctx, err)
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_SuccessMsgResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	SendSuccessMsgResponse(ctx, "test message")

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, success_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "test message"))
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_SuccessDataResponse_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("POST", "/test", nil)

	data := &MockPayload{
		Field: "t",
	}

	SendSuccessDataResponse(ctx, "test message", data)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"message":"%s"`, "field must be at least 2 characters"))
	assert.NotContains(t, resp.Body.String(), fmt.Sprintf(`"data":%s`, `{"field":"test data"}`))
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_SuccessDataResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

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
	assert.NotEmpty(t, resp.Header().Get(RequestIDHeader))
}

func TestSend_BadRequestError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("POST", "/test", nil)

	testReqID := "test-req-id-bad-request"
	SetRequestID(ctx, testReqID)
	SendBadRequestError(ctx, "invalid input", errors.New("validation failed"))

	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"invalid input"`)
	assert.Equal(t, testReqID, resp.Header().Get(RequestIDHeader))
}

func TestSend_ForbiddenError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	testReqID := "test-req-id-forbidden"
	SetRequestID(ctx, testReqID)
	SendForbiddenError(ctx, "access denied", errors.New("no permission"))

	assert.Equal(t, http.StatusForbidden, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"access denied"`)
	assert.Equal(t, testReqID, resp.Header().Get(RequestIDHeader))
}

func TestSend_NotFoundError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	testReqID := "test-req-id-notfound"
	SetRequestID(ctx, testReqID)
	SendNotFoundError(ctx, "resource not found", errors.New("not found"))

	assert.Equal(t, http.StatusNotFound, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"resource not found"`)
	assert.Equal(t, testReqID, resp.Header().Get(RequestIDHeader))
}

func TestSend_InternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)
	ctx.Request, _ = http.NewRequest("GET", "/test", nil)

	testReqID := "test-req-id-internal"
	SetRequestID(ctx, testReqID)
	SendInternalServerError(ctx, "server error", errors.New("db connection failed"))

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"db connection failed"`)
	assert.Equal(t, testReqID, resp.Header().Get(RequestIDHeader))
}
