package network

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/afteracademy/goserve/v2/utility"
)

type apiError struct {
	Code        int
	Message     string
	Err         error
	FieldErrors []utility.FieldError
}

func (e *apiError) GetCode() int {
	return e.Code
}

func (e *apiError) GetMessage() string {
	return e.Message
}

func (e *apiError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%d - %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%d - %s", e.Code, e.Message)
}

func (e *apiError) Unwrap() error {
	return e.Err
}

func (e *apiError) GetFieldErrors() []any {
	result := make([]any, len(e.FieldErrors))
	for i, fe := range e.FieldErrors {
		result[i] = fe
	}
	return result
}

func newApiError(code int, message string, err error) ApiError {
	apiError := apiError{
		Code:    code,
		Message: message,
		Err:     err,
	}

	var ve *utility.ValidationErrors
	if errors.As(err, &ve) {
		apiError.FieldErrors = ve.Errors
	}

	if err == nil {
		apiError.Err = errors.New(message)
	}
	return &apiError
}

func NewBadRequestError(message string, err error) ApiError {
	return newApiError(http.StatusBadRequest, message, err)
}

func NewForbiddenError(message string, err error) ApiError {
	return newApiError(http.StatusForbidden, message, err)
}

func NewUnauthorizedError(message string, err error) ApiError {
	return newApiError(http.StatusUnauthorized, message, err)
}

func NewNotFoundError(message string, err error) ApiError {
	return newApiError(http.StatusNotFound, message, err)
}

func NewInternalServerError(message string, err error) ApiError {
	return newApiError(http.StatusInternalServerError, message, err)
}
