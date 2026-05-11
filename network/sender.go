package network

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SendCustomResponse[T any](ctx *gin.Context, rescode ResCode, status int, message string, data *T) {
	sendResponse(ctx, NewCustomResponse(rescode, status, message, data))
}

func SendSuccessMsgResponse(ctx *gin.Context, message string) {
	sendResponse(ctx, NewSuccessMsgResponse(message))
}

func SendSuccessDataResponse[T any](ctx *gin.Context, message string, data *T) {
	sendResponse(ctx, NewSuccessDataResponse(message, data))
}

func SendBadRequestError(ctx *gin.Context, message string, err error) {
	sendError(ctx, NewBadRequestError(message, err))
}

func SendForbiddenError(ctx *gin.Context, message string, err error) {
	sendError(ctx, NewForbiddenError(message, err))
}

func SendUnauthorizedError(ctx *gin.Context, message string, err error) {
	sendError(ctx, NewUnauthorizedError(message, err))
}

func SendNotFoundError(ctx *gin.Context, message string, err error) {
	sendError(ctx, NewNotFoundError(message, err))
}

func SendInternalServerError(ctx *gin.Context, message string, err error) {
	sendError(ctx, NewInternalServerError(message, err))
}

func SendMixedError(ctx *gin.Context, err error) {
	if err == nil {
		SendInternalServerError(ctx, "something went wrong", err)
		return
	}

	var apiError ApiError
	if errors.As(err, &apiError) {
		sendError(ctx, apiError)
		return
	}

	SendInternalServerError(ctx, err.Error(), err)
}

func logResponse[T any](ctx *gin.Context, response Response[T]) {
	reqID := GetRequestID(ctx)
	slog.Info(
		"response sent",
		"request_id", reqID,
		"http_status", response.GetStatus(),
		"res_code", string(response.GetResCode()),
		"message", response.GetMessage(),
		"method", ctx.Request.Method,
		"path", ctx.Request.URL.Path,
	)
}

func logError(ctx *gin.Context, err ApiError) {
	reqID := GetRequestID(ctx)
	httpStatus := err.GetCode()
	
	if httpStatus >= 500 {
		slog.Error(
			"error response sent",
			"request_id", reqID,
			"http_status", httpStatus,
			"res_code", string(failue_code),
			"message", err.GetMessage(),
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"error", err.Error(),
		)
	} else {
		slog.Warn(
			"error response sent",
			"request_id", reqID,
			"http_status", httpStatus,
			"res_code", string(failue_code),
			"message", err.GetMessage(),
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
		)
	}
}

func ensureRequestIDInHeader(ctx *gin.Context) {
	reqID := GetRequestID(ctx)
	if reqID == "" {
		reqID = GenerateRequestID()
		SetRequestID(ctx, reqID)
	}
	ctx.Header(RequestIDHeader, reqID)
}

func sendResponse[T any](ctx *gin.Context, response Response[T]) {
	ensureRequestIDInHeader(ctx)
	
	data := response.GetData()
	if data != nil {
		_, err := ValidateDto(data)
		if err != nil {
			res := NewInternalServerErrorResponse(err.Error())
			logResponse(ctx, res)
			ctx.JSON(int(res.GetStatus()), res)
			ctx.Abort()
			return
		}
	}

	logResponse(ctx, response)
	ctx.JSON(int(response.GetStatus()), response)
	ctx.Abort()
}

func buildErrorResponseFromApiError(err ApiError) Response[any] {
	var debug = gin.Mode() != gin.ReleaseMode

	switch err.GetCode() {
	case http.StatusBadRequest:
		return NewBadRequestResponse(err.GetMessage())
	case http.StatusForbidden:
		return NewForbiddenResponse(err.GetMessage())
	case http.StatusUnauthorized:
		return NewUnauthorizedResponse(err.GetMessage())
	case http.StatusNotFound:
		return NewNotFoundResponse(err.GetMessage())
	case http.StatusInternalServerError:
		if debug {
			return NewInternalServerErrorResponse(err.Unwrap().Error())
		}
	default:
		if debug {
			return NewInternalServerErrorResponse(err.Unwrap().Error())
		}
	}

	return NewInternalServerErrorResponse("An unexpected error occurred. Please try again later.")
}

func sendError(ctx *gin.Context, err ApiError) {
	ensureRequestIDInHeader(ctx)
	logError(ctx, err)
	
	res := buildErrorResponseFromApiError(err)
	sendResponse(ctx, res)
}
