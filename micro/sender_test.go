package micro

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/nats-io/nats.go/micro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockNatsRequest is a mock implementation of NatsRequest interface
type MockNatsRequest struct {
	mock.Mock
}

func (m *MockNatsRequest) Respond(data []byte, opts ...micro.RespondOpt) error {
	args := m.Called(data, opts)
	return args.Error(0)
}

func (m *MockNatsRequest) RespondJSON(v any, opts ...micro.RespondOpt) error {
	args := m.Called(v, opts)
	return args.Error(0)
}

func (m *MockNatsRequest) Data() []byte {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).([]byte)
}

func (m *MockNatsRequest) Subject() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockNatsRequest) Headers() micro.Headers {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(micro.Headers)
}

func (m *MockNatsRequest) Error(code, description string, data []byte, opts ...micro.RespondOpt) error {
	args := m.Called(code, description, data, opts)
	return args.Error(0)
}

func (m *MockNatsRequest) Reply() string {
	args := m.Called()
	return args.String(0)
}

func TestRespond_Message(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("should respond with data when validation passes", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "John", Age: 30}

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should automatically carry request ID from request to response", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "John", Age: 30}
		testReqID := "auto-carry-req-id-111"

		requestMsg := NewMessageWithRequestID(&TestDTO{Name: "Request", Age: 25}, nil, testReqID)
		requestData, _ := json.Marshal(requestMsg)

		mockNatsRequest.On("Data").Return(requestData)

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)

		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)

		type jsonMessage struct {
			RequestID string   `json:"request_id"`
			Data      *TestDTO `json:"data"`
			Error     *string  `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)

		assert.Equal(t, testReqID, parsedMsg.RequestID, "Response should carry the same request ID from request")
		assert.NotNil(t, parsedMsg.Data)
		assert.Equal(t, "John", parsedMsg.Data.Name)
		assert.Equal(t, 30, parsedMsg.Data.Age)
	})

	t.Run("should respond with error when validation fails", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "", Age: 17} // Both fields fail validation

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should carry request ID even when validation fails", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "", Age: 17} // Both fields fail validation
		testReqID := "validation-error-req-id-222"

		requestMsg := NewMessageWithRequestID(&TestDTO{Name: "Request", Age: 25}, nil, testReqID)
		requestData, _ := json.Marshal(requestMsg)

		mockNatsRequest.On("Data").Return(requestData)

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)

		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)

		type jsonMessage struct {
			RequestID string   `json:"request_id"`
			Data      *TestDTO `json:"data"`
			Error     *string  `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)

		assert.Equal(t, testReqID, parsedMsg.RequestID, "Error response should carry the same request ID from request")
		assert.NotNil(t, parsedMsg.Error)
	})

	t.Run("should respond with validated data with error for simple types", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := "simple string"

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should carry request ID for simple types", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := "simple string"
		testReqID := "simple-type-req-id-333"
		reqData := "request data"

		requestMsg := NewMessageWithRequestID[string](&reqData, nil, testReqID)
		requestData, _ := json.Marshal(requestMsg)

		mockNatsRequest.On("Data").Return(requestData)

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		RespondNatsMessage(mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)

		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)

		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      *string `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)

		assert.Equal(t, testReqID, parsedMsg.RequestID, "Simple type response should carry the same request ID from request")
	})
}

func TestRespond_Error(t *testing.T) {
	t.Run("should respond with standard error", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		err := errors.New("standard error")

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsError(mockNatsRequest, err)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should automatically carry request ID from request to error response", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		testErr := errors.New("test error with auto request id")
		testReqID := "error-auto-carry-req-id-444"
		reqData := "request data"

		requestMsg := NewMessageWithRequestID[string](&reqData, nil, testReqID)
		requestData, _ := json.Marshal(requestMsg)

		mockNatsRequest.On("Data").Return(requestData)

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		RespondNatsError(mockNatsRequest, testErr)

		mockNatsRequest.AssertExpectations(t)

		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)

		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      any     `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)

		assert.Equal(t, testReqID, parsedMsg.RequestID, "Error response should carry the same request ID from request")
		assert.NotNil(t, parsedMsg.Error)
		assert.Equal(t, "test error with auto request id", *parsedMsg.Error)
	})

	t.Run("should respond with ApiError formatted as code:message", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewNotFoundError("resource not found", nil)

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsError(mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should carry request ID with ApiError", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewNotFoundError("resource not found", nil)
		testReqID := "api-error-req-id-555"
		reqData := "request data"

		requestMsg := NewMessageWithRequestID[string](&reqData, nil, testReqID)
		requestData, _ := json.Marshal(requestMsg)

		mockNatsRequest.On("Data").Return(requestData)

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		RespondNatsError(mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)

		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)

		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      any     `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)

		assert.Equal(t, testReqID, parsedMsg.RequestID, "ApiError response should carry the same request ID from request")
	})

	t.Run("should respond with BadRequestError", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewBadRequestError("invalid input", nil)

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsError(mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should respond with UnauthorizedError", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewUnauthorizedError("unauthorized access", nil)

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsError(mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)
	})

	t.Run("should respond with InternalServerError", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewInternalServerError("internal error", nil)

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Return(nil).Once()

		RespondNatsError(mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)
	})
}

func TestRespondNatsMessageWithContext(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("should respond with request ID from context", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "John", Age: 30}
		testReqID := "test-context-req-id-123"

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)

		RespondNatsMessageWithContext(ctx, mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string   `json:"request_id"`
			Data      *TestDTO `json:"data"`
			Error     *string  `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Equal(t, testReqID, parsedMsg.RequestID)
		assert.NotNil(t, parsedMsg.Data)
		assert.Equal(t, "John", parsedMsg.Data.Name)
		assert.Equal(t, 30, parsedMsg.Data.Age)
	})

	t.Run("should respond with validation error and request ID", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "", Age: 17}
		testReqID := "test-validation-req-id-456"

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)

		RespondNatsMessageWithContext(ctx, mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string   `json:"request_id"`
			Data      *TestDTO `json:"data"`
			Error     *string  `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Equal(t, testReqID, parsedMsg.RequestID)
	})

	t.Run("should respond with empty request ID if context and request have none", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		data := TestDTO{Name: "John", Age: 30}

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()

		RespondNatsMessageWithContext(ctx, mockNatsRequest, &data)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string   `json:"request_id"`
			Data      *TestDTO `json:"data"`
			Error     *string  `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Empty(t, parsedMsg.RequestID)
	})
}

func TestRespondNatsErrorWithContext(t *testing.T) {
	t.Run("should respond with error and request ID from context", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		testErr := errors.New("test error with request id")
		testReqID := "test-error-context-id-789"

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)

		RespondNatsErrorWithContext(ctx, mockNatsRequest, testErr)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      any     `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Equal(t, testReqID, parsedMsg.RequestID)
		assert.NotNil(t, parsedMsg.Error)
		assert.Equal(t, "test error with request id", *parsedMsg.Error)
	})

	t.Run("should respond with ApiError and request ID", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		apiErr := network.NewNotFoundError("not found", nil)
		testReqID := "test-api-error-context-id"

		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)

		RespondNatsErrorWithContext(ctx, mockNatsRequest, apiErr)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      any     `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Equal(t, testReqID, parsedMsg.RequestID)
	})

	t.Run("should respond with empty request ID if context and request have none", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		testErr := errors.New("test error without request id")

		mockNatsRequest.On("Data").Return([]byte(`{}`))
		var capturedData any
		mockNatsRequest.On("RespondJSON", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			capturedData = args.Get(0)
		}).Return(nil).Once()

		ctx := context.Background()

		RespondNatsErrorWithContext(ctx, mockNatsRequest, testErr)

		mockNatsRequest.AssertExpectations(t)
		
		capturedJSON, err := json.Marshal(capturedData)
		assert.NoError(t, err)
		
		type jsonMessage struct {
			RequestID string  `json:"request_id"`
			Data      any     `json:"data"`
			Error     *string `json:"error"`
		}
		var parsedMsg jsonMessage
		err = json.Unmarshal(capturedJSON, &parsedMsg)
		assert.NoError(t, err)
		
		assert.Empty(t, parsedMsg.RequestID)
	})
}

func TestRequestIDFromNatsRequest(t *testing.T) {
	type TestRequest struct {
		Action string `json:"action"`
	}

	t.Run("should extract request ID from NATS request", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		testReqID := "extract-request-id-12345"

		msg := NewMessageWithRequestID(&TestRequest{Action: "test"}, nil, testReqID)
		rawData, _ := json.Marshal(msg)

		mockNatsRequest.On("Data").Return(rawData)

		extractedReqID := RequestIDFromNatsRequest(mockNatsRequest)

		assert.Equal(t, testReqID, extractedReqID)
	})

	t.Run("should return empty string if no request ID in message", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)

		msg := NewMessage(&TestRequest{Action: "test"}, nil)
		rawData, _ := json.Marshal(msg)

		mockNatsRequest.On("Data").Return(rawData)

		extractedReqID := RequestIDFromNatsRequest(mockNatsRequest)

		assert.Empty(t, extractedReqID)
	})

	t.Run("should return empty string for invalid JSON", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)

		mockNatsRequest.On("Data").Return([]byte(`invalid json`))

		extractedReqID := RequestIDFromNatsRequest(mockNatsRequest)

		assert.Empty(t, extractedReqID)
	})
}

func TestContextFromNatsRequest(t *testing.T) {
	type TestRequest struct {
		Action string `json:"action"`
	}

	t.Run("should create context with request ID from NATS request", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)
		testReqID := "context-from-request-id-67890"

		msg := NewMessageWithRequestID(&TestRequest{Action: "test"}, nil, testReqID)
		rawData, _ := json.Marshal(msg)

		mockNatsRequest.On("Data").Return(rawData)

		ctx := ContextFromNatsRequest(mockNatsRequest)
		extractedReqID := network.RequestIDFromContext(ctx)

		assert.Equal(t, testReqID, extractedReqID)
	})

	t.Run("should create context with empty request ID if none in message", func(t *testing.T) {
		mockNatsRequest := new(MockNatsRequest)

		msg := NewMessage(&TestRequest{Action: "test"}, nil)
		rawData, _ := json.Marshal(msg)

		mockNatsRequest.On("Data").Return(rawData)

		ctx := ContextFromNatsRequest(mockNatsRequest)
		extractedReqID := network.RequestIDFromContext(ctx)

		assert.Empty(t, extractedReqID)
	})
}
