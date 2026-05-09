package network

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type errorResponse struct {
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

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

func TestSend_MixedError_CustomStatusCodes_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	err := NewError(http.StatusConflict, "Resource conflict occurred", errors.New("conflict detail"))
	SendMixedError(ctx, err)

	assert.Equal(t, http.StatusConflict, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"conflict detail"`)
	assert.NotContains(t, resp.Body.String(), fmt.Sprintf(`"status":%d`, http.StatusInternalServerError))
}

func TestSend_MixedError_CustomStatusCodes_UnprocessableEntity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	err := NewError(http.StatusUnprocessableEntity, "Validation failed", errors.New("validation details"))
	SendMixedError(ctx, err)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"validation details"`)
	assert.NotContains(t, resp.Body.String(), fmt.Sprintf(`"status":%d`, http.StatusInternalServerError))
}

func TestSend_MixedError_CustomStatusCodes_TooManyRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resp := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(resp)

	err := NewError(http.StatusTooManyRequests, "Rate limit exceeded", nil)
	SendMixedError(ctx, err)

	assert.Equal(t, http.StatusTooManyRequests, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"message":"Rate limit exceeded"`)
	assert.NotContains(t, resp.Body.String(), fmt.Sprintf(`"status":%d`, http.StatusInternalServerError))
}

func TestGinHandler_CustomStatusCodes_Conflict(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusConflict, "Resource conflict", errors.New("detailed conflict error"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusConflict, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":409`)
	assert.Contains(t, resp.Body.String(), `"message":"detailed conflict error"`)
}

func TestGinHandler_CustomStatusCodes_UnprocessableEntity(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusUnprocessableEntity, "Validation failed", errors.New("field is required"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "POST", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":422`)
	assert.Contains(t, resp.Body.String(), `"message":"field is required"`)
}

func TestGinHandler_OriginalStatusCodes_BadRequest(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewBadRequestError("Invalid request", errors.New("bad request detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":400`)
	assert.Contains(t, resp.Body.String(), `"message":"Invalid request"`)
}

func TestGinHandler_OriginalStatusCodes_Unauthorized(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewUnauthorizedError("Not authenticated", errors.New("unauthorized detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":401`)
	assert.Contains(t, resp.Body.String(), `"message":"Not authenticated"`)
}

func TestGinHandler_OriginalStatusCodes_Forbidden(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewForbiddenError("Access denied", errors.New("forbidden detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusForbidden, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":403`)
	assert.Contains(t, resp.Body.String(), `"message":"Access denied"`)
}

func TestGinHandler_OriginalStatusCodes_NotFound(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewNotFoundError("Resource not found", errors.New("not found detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusNotFound, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":404`)
	assert.Contains(t, resp.Body.String(), `"message":"Resource not found"`)
}

func TestGinHandler_OriginalStatusCodes_InternalServerError(t *testing.T) {
	handler := func(ctx *gin.Context) {
		err := NewInternalServerError("Server error", errors.New("internal detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.Contains(t, resp.Body.String(), fmt.Sprintf(`"code":"%s"`, failue_code))
	assert.Contains(t, resp.Body.String(), `"status":500`)
	assert.Contains(t, resp.Body.String(), `"message":"internal detail"`)
}

func TestGinHandler_CustomStatusCodes_Conflict_NilErr_DebugMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusConflict, "Resource conflict", nil)
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusConflict, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusConflict, parsed.Status)
	assert.Equal(t, "Resource conflict", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_CustomStatusCodes_UnprocessableEntity_NilErr_DebugMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusUnprocessableEntity, "Validation failed", nil)
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "POST", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusUnprocessableEntity, parsed.Status)
	assert.Equal(t, "Validation failed", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_CustomStatusCodes_Conflict_WithErr_DebugMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusConflict, "Resource conflict", errors.New("detailed conflict info"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusConflict, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusConflict, parsed.Status)
	assert.Equal(t, "detailed conflict info", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_CustomStatusCodes_Conflict_ProductionMode(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusConflict, "Resource conflict", errors.New("detailed conflict info"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusConflict, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusConflict, parsed.Status)
	assert.Equal(t, "detailed conflict info", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_CustomStatusCodes_UnprocessableEntity_ProductionMode(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusUnprocessableEntity, "Validation failed", errors.New("field is required"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "POST", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusUnprocessableEntity, parsed.Status)
	assert.Equal(t, "field is required", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_CustomStatusCodes_Conflict_NilErr_ProductionMode(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewError(http.StatusConflict, "Resource conflict", nil)
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusConflict, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusConflict, parsed.Status)
	assert.Equal(t, "Resource conflict", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_OriginalStatusCodes_BadRequest_StructuralValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewBadRequestError("Invalid request", errors.New("bad request detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusBadRequest, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusBadRequest, parsed.Status)
	assert.Equal(t, "Invalid request", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_OriginalStatusCodes_Unauthorized_StructuralValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewUnauthorizedError("Not authenticated", errors.New("unauthorized detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusUnauthorized, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusUnauthorized, parsed.Status)
	assert.Equal(t, "Not authenticated", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_OriginalStatusCodes_Forbidden_StructuralValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewForbiddenError("Access denied", errors.New("forbidden detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusForbidden, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusForbidden, parsed.Status)
	assert.Equal(t, "Access denied", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_OriginalStatusCodes_NotFound_StructuralValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewNotFoundError("Resource not found", errors.New("not found detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusNotFound, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusNotFound, parsed.Status)
	assert.Equal(t, "Resource not found", parsed.Message)
	assert.Nil(t, parsed.Data)
}

func TestGinHandler_OriginalStatusCodes_InternalServerError_StructuralValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(gin.TestMode)

	handler := func(ctx *gin.Context) {
		err := NewInternalServerError("Server error", errors.New("internal detail"))
		SendMixedError(ctx, err)
	}

	resp := MockTestHandler(t, "GET", "/", "/", "", handler, nil)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)

	var parsed errorResponse
	err := json.Unmarshal(resp.Body.Bytes(), &parsed)
	assert.NoError(t, err)

	assert.Equal(t, string(failue_code), parsed.Code)
	assert.Equal(t, http.StatusInternalServerError, parsed.Status)
	assert.Equal(t, "internal detail", parsed.Message)
	assert.Nil(t, parsed.Data)
}
