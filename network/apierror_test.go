package network

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBadRequestError(t *testing.T) {
	message := "Bad request"
	err := errors.New("underlying error")
	apiErr := NewBadRequestError(message, err)

	assert.Equal(t, http.StatusBadRequest, apiErr.GetCode())
	assert.Equal(t, message, apiErr.GetMessage())
	assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", http.StatusBadRequest, message, err))
	assert.ErrorIs(t, apiErr, err)
}

func TestNewForbiddenError(t *testing.T) {
	message := "Forbidden"
	err := errors.New("access denied")
	apiErr := NewForbiddenError(message, err)

	assert.Equal(t, http.StatusForbidden, apiErr.GetCode())
	assert.Equal(t, message, apiErr.GetMessage())
	assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", http.StatusForbidden, message, err))
	assert.ErrorIs(t, apiErr, err)
}

func TestNewUnauthorizedError(t *testing.T) {
	message := "Unauthorized"
	err := errors.New("authentication failed")
	apiErr := NewUnauthorizedError(message, err)

	assert.Equal(t, http.StatusUnauthorized, apiErr.GetCode())
	assert.Equal(t, message, apiErr.GetMessage())
	assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", http.StatusUnauthorized, message, err))
	assert.ErrorIs(t, apiErr, err)
}

func TestNewNotFoundError(t *testing.T) {
	message := "Not found"
	err := errors.New("resource not found")
	apiErr := NewNotFoundError(message, err)

	assert.Equal(t, http.StatusNotFound, apiErr.GetCode())
	assert.Equal(t, message, apiErr.GetMessage())
	assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", http.StatusNotFound, message, err))
	assert.ErrorIs(t, apiErr, err)
}

func TestNewInternalServerError(t *testing.T) {
	message := "Internal server error"
	err := errors.New("server crashed")
	apiErr := NewInternalServerError(message, err)

	assert.Equal(t, http.StatusInternalServerError, apiErr.GetCode())
	assert.Equal(t, message, apiErr.GetMessage())
	assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", http.StatusInternalServerError, message, err))
	assert.ErrorIs(t, apiErr, err)
}

func TestNewError_CustomStatusCodes(t *testing.T) {
	tests := []struct {
		name    string
		code    int
		message string
	}{
		{"Conflict", http.StatusConflict, "Resource conflict"},
		{"UnprocessableEntity", http.StatusUnprocessableEntity, "Validation failed"},
		{"TooManyRequests", http.StatusTooManyRequests, "Rate limit exceeded"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := errors.New("underlying error")
			apiErr := NewError(tt.code, tt.message, err)

			assert.Equal(t, tt.code, apiErr.GetCode())
			assert.Equal(t, tt.message, apiErr.GetMessage())
			assert.EqualError(t, apiErr, fmt.Sprintf("%d - %s: %v", tt.code, tt.message, err))
			assert.ErrorIs(t, apiErr, err)
		})
	}
}
