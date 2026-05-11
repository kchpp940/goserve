package micro

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/afteracademy/goserve/v2/network"
)

type message[T any] struct {
	RequestID string  `json:"request_id,omitempty"`
	Data      *T      `json:"data,omitempty"`
	Error     *string `json:"error,omitempty"`
}

func encodeMessage[T any](data *T, err error, requestID string) *message[T] {
	var e *string
	if err != nil {
		er := err.Error()
		e = &er
	}

	return &message[T]{
		RequestID: requestID,
		Data:      data,
		Error:     e,
	}
}

func marshalMessage[T any](data *T, requestID string) ([]byte, *message[T], error) {
	msg := encodeMessage(data, nil, requestID)

	jsonMsg, err := json.Marshal(msg)
	if err != nil {
		return jsonMsg, msg, err
	}

	_, err = network.ValidateDto(data)
	if err != nil {
		return jsonMsg, msg, err
	}

	return jsonMsg, msg, nil
}

func unmarshalMessage[T any](data []byte) (*T, string, error) {
	var msg message[T]
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, "", err
	}

	if msg.Error != nil {
		err = errors.New(*msg.Error)
		return msg.Data, msg.RequestID, err
	}

	_, err = network.ValidateDto(msg.Data)
	if err != nil {
		return msg.Data, msg.RequestID, err
	}

	return msg.Data, msg.RequestID, err
}

func extractRequestID(data []byte) string {
	var msg message[any]
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return ""
	}
	return msg.RequestID
}

func NewMessage[T any](data *T, err error) *message[T] {
	return encodeMessage(data, err, "")
}

func MsgToJson[T any](data *T) ([]byte, error) {
	jsonMsg, _, err := marshalMessage(data, "")
	return jsonMsg, err
}

func JsonToMsg[T any](data []byte) (*T, error) {
	parsed, _, err := unmarshalMessage[T](data)
	return parsed, err
}

func NewMessageWithRequestID[T any](data *T, err error, requestID string) *message[T] {
	return encodeMessage(data, err, requestID)
}

func MsgToJsonWithContext[T any](ctx context.Context, data *T) ([]byte, error) {
	requestID := network.RequestIDFromContext(ctx)
	jsonMsg, _, err := marshalMessage(data, requestID)
	return jsonMsg, err
}

func JsonToMsgWithRequestID[T any](data []byte) (*T, string, error) {
	return unmarshalMessage[T](data)
}
