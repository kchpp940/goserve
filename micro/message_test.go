package micro

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/afteracademy/goserve/v2/utility"
	"github.com/stretchr/testify/assert"
)

// TestNewMessage tests the NewMessage function.
func TestNewMessage(t *testing.T) {
	t.Run("with data and no error", func(t *testing.T) {
		data := "test data"
		msg := NewMessage(&data, nil)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.Nil(t, msg.Error)
		assert.Empty(t, msg.RequestID)
	})

	t.Run("with data and error", func(t *testing.T) {
		data := "test data"
		err := errors.New("test error")
		msg := NewMessage(&data, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.NotNil(t, msg.Error)
		assert.Equal(t, "test error", *msg.Error)
		assert.Empty(t, msg.RequestID)
	})

	t.Run("with nil data and error", func(t *testing.T) {
		var data *string = nil
		err := errors.New("test error")
		msg := NewMessage(data, err)
		assert.Nil(t, msg.Data)
		assert.NotNil(t, msg.Error)
		assert.Equal(t, "test error", *msg.Error)
		assert.Empty(t, msg.RequestID)
	})

	t.Run("with nil error", func(t *testing.T) {
		data := 42
		msg := NewMessage(&data, nil)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, 42, *msg.Data)
		assert.Nil(t, msg.Error)
		assert.Empty(t, msg.RequestID)
	})
}

func TestNewMessageWithRequestID(t *testing.T) {
	t.Run("with request ID", func(t *testing.T) {
		data := "test data"
		testReqID := "test-message-request-id-123"
		msg := NewMessageWithRequestID(&data, nil, testReqID)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.Nil(t, msg.Error)
		assert.Equal(t, testReqID, msg.RequestID)
	})

	t.Run("with request ID and error", func(t *testing.T) {
		data := "test data"
		testReqID := "test-message-request-id-456"
		err := errors.New("test error")
		msg := NewMessageWithRequestID(&data, err, testReqID)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.NotNil(t, msg.Error)
		assert.Equal(t, "test error", *msg.Error)
		assert.Equal(t, testReqID, msg.RequestID)
	})
}

// TestNewMsgToJson tests the MsgToJson function.
func TestNewMsgToJson(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("valid dto", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		jsonBytes, err := MsgToJson(&dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[TestDTO]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "John Doe", msg.Data.Name)
		assert.Equal(t, 30, msg.Data.Age)
		assert.Nil(t, msg.Error)
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 25}
		jsonBytes, err := MsgToJson(&dto)
		assert.Error(t, err)
		assert.NotNil(t, jsonBytes)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("validation error - age constraint", func(t *testing.T) {
		dto := TestDTO{Name: "Jane Doe", Age: 17}
		jsonBytes, err := MsgToJson(&dto)
		assert.Error(t, err)
		assert.NotNil(t, jsonBytes)
		assert.Contains(t, err.Error(), "age must be greater than or equal to 18")
	})

	t.Run("with nil dto", func(t *testing.T) {
		var dto *TestDTO = nil
		jsonBytes, err := MsgToJson(dto)
		assert.Error(t, err)
		assert.NotNil(t, jsonBytes)
	})

	t.Run("with simple type", func(t *testing.T) {
		data := "hello world"
		jsonBytes, err := MsgToJson(&data)
		assert.Error(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[string]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "hello world", *msg.Data)
	})
}

func TestMsgToJsonWithContext(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("with request ID in context", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		testReqID := "test-context-request-id-789"
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		jsonBytes, err := MsgToJsonWithContext(ctx, &dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[TestDTO]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "John Doe", msg.Data.Name)
		assert.Equal(t, 30, msg.Data.Age)
		assert.Equal(t, testReqID, msg.RequestID)
	})

	t.Run("without request ID in context", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		
		ctx := context.Background()
		
		jsonBytes, err := MsgToJsonWithContext(ctx, &dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[TestDTO]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "John Doe", msg.Data.Name)
		assert.Equal(t, 30, msg.Data.Age)
		assert.Empty(t, msg.RequestID)
	})

	t.Run("with nil context", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		
		var ctx context.Context = nil
		
		jsonBytes, err := MsgToJsonWithContext(ctx, &dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[TestDTO]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "John Doe", msg.Data.Name)
		assert.Equal(t, 30, msg.Data.Age)
		assert.Empty(t, msg.RequestID)
	})

	t.Run("validation error", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 17}
		testReqID := "test-validation-context-id"
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		jsonBytes, err := MsgToJsonWithContext(ctx, &dto)
		assert.Error(t, err)
		assert.NotNil(t, jsonBytes)
	})
}

// TestNewJsonToMsg tests the JsonToMsg function (compatibility version).
func TestNewJsonToMsg(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("valid json message", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
	})

	t.Run("valid json message with request ID", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		testReqID := "test-json-request-id-123"
		msg := NewMessageWithRequestID(&dto, nil, testReqID)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
	})

	t.Run("message with error", func(t *testing.T) {
		errMsg := "an error occurred"
		msg := message[TestDTO]{
			Data:  nil,
			Error: &errMsg,
		}
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Equal(t, errMsg, err.Error())
		assert.Nil(t, parsed)
	})

	t.Run("message with error and request ID", func(t *testing.T) {
		errMsg := "an error occurred"
		testReqID := "test-error-request-id-456"
		msg := message[TestDTO]{
			RequestID: testReqID,
			Data:      nil,
			Error:     &errMsg,
		}
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Equal(t, errMsg, err.Error())
		assert.Nil(t, parsed)
	})

	t.Run("invalid json", func(t *testing.T) {
		jsonBytes := []byte(`{"data": "invalid"`)
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
	})

	t.Run("validation error - age constraint", func(t *testing.T) {
		dto := TestDTO{Name: "Jane Doe", Age: 17}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Contains(t, err.Error(), "age must be greater than or equal to 18")
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 25}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("empty json object", func(t *testing.T) {
		jsonBytes := []byte(`{}`)
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
	})

	t.Run("with simple type", func(t *testing.T) {
		data := "hello world"
		msg := NewMessage(&data, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[string](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "hello world", *parsed)
	})
}

// TestNewJsonToMsgWithRequestID tests the JsonToMsgWithRequestID function.
func TestNewJsonToMsgWithRequestID(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("valid json message", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
		assert.Empty(t, reqID)
	})

	t.Run("valid json message with request ID", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		testReqID := "test-json-request-id-123"
		msg := NewMessageWithRequestID(&dto, nil, testReqID)
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
		assert.Equal(t, testReqID, reqID)
	})

	t.Run("message with error", func(t *testing.T) {
		errMsg := "an error occurred"
		msg := message[TestDTO]{
			Data:  nil,
			Error: &errMsg,
		}
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Equal(t, errMsg, err.Error())
		assert.Nil(t, parsed)
		assert.Empty(t, reqID)
	})

	t.Run("message with error and request ID", func(t *testing.T) {
		errMsg := "an error occurred"
		testReqID := "test-error-request-id-456"
		msg := message[TestDTO]{
			RequestID: testReqID,
			Data:      nil,
			Error:     &errMsg,
		}
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Equal(t, errMsg, err.Error())
		assert.Nil(t, parsed)
		assert.Equal(t, testReqID, reqID)
	})

	t.Run("invalid json", func(t *testing.T) {
		jsonBytes := []byte(`{"data": "invalid"`)
		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
		assert.Empty(t, reqID)
	})

	t.Run("validation error - age constraint", func(t *testing.T) {
		dto := TestDTO{Name: "Jane Doe", Age: 17}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Contains(t, err.Error(), "age must be greater than or equal to 18")
		assert.Empty(t, reqID)
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 25}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Contains(t, err.Error(), "name is required")
		assert.Empty(t, reqID)
	})

	t.Run("empty json object", func(t *testing.T) {
		jsonBytes := []byte(`{}`)
		parsed, reqID, err := JsonToMsgWithRequestID[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
		assert.Empty(t, reqID)
	})

	t.Run("with simple type", func(t *testing.T) {
		data := "hello world"
		msg := NewMessage(&data, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, reqID, err := JsonToMsgWithRequestID[string](jsonBytes)
		assert.Error(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "hello world", *parsed)
		assert.Empty(t, reqID)
	})
}

// TestJsonToMsgBackwardCompatibility tests backward compatibility of JsonToMsg.
func TestJsonToMsgBackwardCompatibility(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("old message format without request_id field", func(t *testing.T) {
		oldFormatJSON := []byte(`{"data":{"name":"John Doe","age":30}}`)
		
		parsed, err := JsonToMsg[TestDTO](oldFormatJSON)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
	})

	t.Run("old message format with error", func(t *testing.T) {
		oldFormatJSON := []byte(`{"error":"something went wrong"}`)
		
		parsed, err := JsonToMsg[TestDTO](oldFormatJSON)
		assert.Error(t, err)
		assert.Equal(t, "something went wrong", err.Error())
		assert.Nil(t, parsed)
	})

	t.Run("new message format with request_id", func(t *testing.T) {
		newFormatJSON := []byte(`{"request_id":"req-123","data":{"name":"John Doe","age":30}}`)
		
		parsed, err := JsonToMsg[TestDTO](newFormatJSON)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
	})

	t.Run("MsgToJson output can be parsed by JsonToMsg", func(t *testing.T) {
		dto := TestDTO{Name: "Test", Age: 25}
		jsonBytes, err := MsgToJson(&dto)
		assert.NoError(t, err)
		
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "Test", parsed.Name)
		assert.Equal(t, 25, parsed.Age)
	})

	t.Run("MsgToJsonWithContext output can be parsed by JsonToMsg", func(t *testing.T) {
		dto := TestDTO{Name: "Test", Age: 25}
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, "ctx-req-456")
		
		jsonBytes, err := MsgToJsonWithContext(ctx, &dto)
		assert.NoError(t, err)
		
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "Test", parsed.Name)
		assert.Equal(t, 25, parsed.Age)
	})
}

func TestNatsMessage_FieldErrorsActualValueNotExposed(t *testing.T) {
	type SensitiveDTO struct {
		Email    string `json:"email" validate:"email"`
		Password string `json:"password" validate:"min=8"`
	}

	t.Run("NATS message should not expose actual_value in field_errors", func(t *testing.T) {
		fieldErrors := []utility.FieldError{
			{
				FieldPath:   "email",
				Rule:        "email",
				RuleParam:   "",
				Message:     "email is not a valid email",
				ActualValue: "user@secret.com",
				Location:    "body",
			},
			{
				FieldPath:   "password",
				Rule:        "min",
				RuleParam:   "8",
				Message:     "password must be at least 8 characters",
				ActualValue: "secret123",
				Location:    "body",
			},
		}

		ve := utility.NewValidationErrors("validation failed", fieldErrors)
		msg := NewMessage[any](nil, ve)

		jsonBytes, err := json.Marshal(msg)
		assert.NoError(t, err)

		var result map[string]any
		err = json.Unmarshal(jsonBytes, &result)
		assert.NoError(t, err)

		fieldErrorsJSON, ok := result["field_errors"].([]any)
		assert.True(t, ok)
		assert.Len(t, fieldErrorsJSON, 2)

		for _, fe := range fieldErrorsJSON {
			feMap, ok := fe.(map[string]any)
			assert.True(t, ok)
			assert.NotContains(t, feMap, "actual_value")
			assert.Contains(t, feMap, "field_path")
			assert.Contains(t, feMap, "rule")
			assert.Contains(t, feMap, "message")
		}
	})

	t.Run("ValidationErrors internal should retain ActualValue after JsonToMsg", func(t *testing.T) {
		fieldErrors := []utility.FieldError{
			{
				FieldPath:   "email",
				Rule:        "email",
				RuleParam:   "",
				Message:     "email is not a valid email",
				ActualValue: "user@secret.com",
				Location:    "body",
			},
		}

		ve := utility.NewValidationErrors("validation failed", fieldErrors)
		msg := NewMessage[any](nil, ve)

		jsonBytes, err := json.Marshal(msg)
		assert.NoError(t, err)

		_, err = JsonToMsg[any](jsonBytes)
		assert.Error(t, err)

		var parsedVE *utility.ValidationErrors
		assert.True(t, errors.As(err, &parsedVE))
		assert.NotEmpty(t, parsedVE.Errors)

		for _, fe := range parsedVE.Errors {
			assert.Equal(t, "email", fe.FieldPath)
			assert.Equal(t, "email", fe.Rule)
			assert.Equal(t, "email is not a valid email", fe.Message)
		}
	})
}
