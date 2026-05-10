package micro

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/afteracademy/goserve/v2/utility"
)

type message[T any] struct {
	RequestID   string               `json:"request_id,omitempty"`
	Data        *T                   `json:"data,omitempty"`
	Error       *string              `json:"error,omitempty"`
	FieldErrors []utility.FieldError `json:"field_errors,omitempty"`
}

func NewMessage[T any](data *T, err error) *message[T] {
	var e *string
	var fieldErrors []utility.FieldError
	if err != nil {
		er := err.Error()
		e = &er

		var ve *utility.ValidationErrors
		if errors.As(err, &ve) {
			fieldErrors = ve.Errors
		}
	}

	return &message[T]{
		Data:        data,
		Error:       e,
		FieldErrors: fieldErrors,
	}
}

func NewMessageWithRequestID[T any](data *T, err error, requestID string) *message[T] {
	msg := NewMessage(data, err)
	msg.RequestID = requestID
	return msg
}

func MsgToJson[T any](data *T) ([]byte, error) {
	msg := NewMessage(data, nil)

	jsonMsg, err := json.Marshal(msg)
	if err != nil {
		return jsonMsg, err
	}

	_, err = network.ValidateDto(data)
	if err != nil {
		return jsonMsg, err
	}

	return jsonMsg, nil
}

func MsgToJsonWithContext[T any](ctx context.Context, data *T) ([]byte, error) {
	requestID := network.RequestIDFromContext(ctx)
	msg := NewMessageWithRequestID(data, nil, requestID)

	jsonMsg, err := json.Marshal(msg)
	if err != nil {
		return jsonMsg, err
	}

	_, err = network.ValidateDto(data)
	if err != nil {
		return jsonMsg, err
	}

	return jsonMsg, nil
}

func JsonToMsg[T any](jsonData []byte) (*T, error) {
	data, _, err := JsonToMsgWithRequestID[T](jsonData)
	return data, err
}

func JsonToMsgWithRequestID[T any](data []byte) (*T, string, error) {
	var msg message[T]
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, "", err
	}

	if msg.Error != nil {
		if len(msg.FieldErrors) > 0 {
			return msg.Data, msg.RequestID, utility.NewValidationErrors(*msg.Error, msg.FieldErrors)
		}
		err = errors.New(*msg.Error)
		return msg.Data, msg.RequestID, err
	}

	_, err = network.ValidateDto(msg.Data)
	if err != nil {
		return msg.Data, msg.RequestID, err
	}

	return msg.Data, msg.RequestID, err
}
