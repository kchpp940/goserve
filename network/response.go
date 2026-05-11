package network

import (
	"net/http"
)

type ResCode string

const (
	success_code ResCode = "10000"
	failue_code  ResCode = "10001"
)

type response[T any] struct {
	ResCode ResCode `json:"code" binding:"required"`
	Status  int     `json:"status" binding:"required"`
	Message string  `json:"message" binding:"required"`
	Data    *T      `json:"data,omitempty" binding:"required,omitempty"`
}

func (r *response[T]) GetResCode() ResCode {
	return r.ResCode
}

func (r *response[T]) GetStatus() int {
	return r.Status
}

func (r *response[T]) GetMessage() string {
	return r.Message
}

func (r *response[T]) GetData() *T {
	return r.Data
}

type ResponseBuilder[T any] interface {
	SetCode(code ResCode) ResponseBuilder[T]
	SetStatus(status int) ResponseBuilder[T]
	SetMessage(message string) ResponseBuilder[T]
	SetData(data *T) ResponseBuilder[T]
	Build() Response[T]
}

type responseBuilder[T any] struct {
	code    ResCode
	status  int
	message string
	data    *T
}

func NewResponseBuilder[T any]() ResponseBuilder[T] {
	return &responseBuilder[T]{
		code:    success_code,
		status:  http.StatusOK,
		message: "",
		data:    nil,
	}
}

func (b *responseBuilder[T]) SetCode(code ResCode) ResponseBuilder[T] {
	b.code = code
	return b
}

func (b *responseBuilder[T]) SetStatus(status int) ResponseBuilder[T] {
	b.status = status
	return b
}

func (b *responseBuilder[T]) SetMessage(message string) ResponseBuilder[T] {
	b.message = message
	return b
}

func (b *responseBuilder[T]) SetData(data *T) ResponseBuilder[T] {
	b.data = data
	return b
}

func (b *responseBuilder[T]) Build() Response[T] {
	return &response[T]{
		ResCode: b.code,
		Status:  b.status,
		Message: b.message,
		Data:    b.data,
	}
}

func NewCustomResponse[T any](rescode ResCode, status int, message string, data *T) Response[T] {
	return NewResponseBuilder[T]().
		SetCode(rescode).
		SetStatus(status).
		SetMessage(message).
		SetData(data).
		Build()
}

func NewSuccessDataResponse[T any](message string, data *T) Response[T] {
	return NewResponseBuilder[T]().
		SetCode(success_code).
		SetStatus(http.StatusOK).
		SetMessage(message).
		SetData(data).
		Build()
}

func NewSuccessMsgResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(success_code).
		SetStatus(http.StatusOK).
		SetMessage(message).
		Build()
}

func NewBadRequestResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(failue_code).
		SetStatus(http.StatusBadRequest).
		SetMessage(message).
		Build()
}

func NewForbiddenResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(failue_code).
		SetStatus(http.StatusForbidden).
		SetMessage(message).
		Build()
}

func NewUnauthorizedResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(failue_code).
		SetStatus(http.StatusUnauthorized).
		SetMessage(message).
		Build()
}

func NewNotFoundResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(failue_code).
		SetStatus(http.StatusNotFound).
		SetMessage(message).
		Build()
}

func NewInternalServerErrorResponse(message string) Response[any] {
	return NewResponseBuilder[any]().
		SetCode(failue_code).
		SetStatus(http.StatusInternalServerError).
		SetMessage(message).
		Build()
}
