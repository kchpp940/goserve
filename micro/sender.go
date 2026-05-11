package micro

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/afteracademy/goserve/v2/network"
)

func RespondNatsMessage[T any](req NatsRequest, data *T) {
	requestID := RequestIDFromNatsRequest(req)
	d, err := network.ValidateDto(data)
	if err != nil {
		req.RespondJSON(NewMessageWithRequestID(d, err, requestID))
		return
	}
	req.RespondJSON(NewMessageWithRequestID(d, nil, requestID))
}

func RespondNatsMessageWithContext[T any](ctx context.Context, req NatsRequest, data *T) {
	requestID := network.RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = RequestIDFromNatsRequest(req)
	}
	d, err := network.ValidateDto(data)
	if err != nil {
		req.RespondJSON(NewMessageWithRequestID(d, err, requestID))
		return
	}
	req.RespondJSON(NewMessageWithRequestID(d, nil, requestID))
}

func RespondNatsError(req NatsRequest, err error) {
	requestID := RequestIDFromNatsRequest(req)
	if apiError, ok := err.(network.ApiError); ok {
		msg := fmt.Sprintf("%d:%s", apiError.GetCode(), apiError.GetMessage())
		req.RespondJSON(NewMessageWithRequestID[any](nil, errors.New(msg), requestID))
		return
	}
	req.RespondJSON(NewMessageWithRequestID[any](nil, err, requestID))
}

func RespondNatsErrorWithContext(ctx context.Context, req NatsRequest, err error) {
	requestID := network.RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = RequestIDFromNatsRequest(req)
	}
	if apiError, ok := err.(network.ApiError); ok {
		msg := fmt.Sprintf("%d:%s", apiError.GetCode(), apiError.GetMessage())
		req.RespondJSON(NewMessageWithRequestID[any](nil, errors.New(msg), requestID))
		return
	}
	req.RespondJSON(NewMessageWithRequestID[any](nil, err, requestID))
}

func RequestIDFromNatsRequest(req NatsRequest) string {
	data := req.Data()
	var msg message[any]
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return ""
	}
	return msg.RequestID
}

func ContextFromNatsRequest(req NatsRequest) context.Context {
	requestID := RequestIDFromNatsRequest(req)
	return network.WithRequestID(context.Background(), requestID)
}
