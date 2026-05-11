package micro

import (
	"context"
	"errors"
	"fmt"

	"github.com/afteracademy/goserve/v2/network"
)

func RespondNatsMessage[T any](req NatsRequest, data *T) {
	requestID := RequestIDFromNatsRequest(req)
	d, err := network.ValidateDto(data)
	if err != nil {
		req.RespondJSON(encodeMessage(d, err, requestID))
		return
	}
	req.RespondJSON(encodeMessage(d, nil, requestID))
}

func RespondNatsMessageWithContext[T any](ctx context.Context, req NatsRequest, data *T) {
	requestID := network.RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = RequestIDFromNatsRequest(req)
	}
	d, err := network.ValidateDto(data)
	if err != nil {
		req.RespondJSON(encodeMessage(d, err, requestID))
		return
	}
	req.RespondJSON(encodeMessage(d, nil, requestID))
}

func RespondNatsError(req NatsRequest, err error) {
	requestID := RequestIDFromNatsRequest(req)
	if apiError, ok := err.(network.ApiError); ok {
		msg := fmt.Sprintf("%d:%s", apiError.GetCode(), apiError.GetMessage())
		req.RespondJSON(encodeMessage[any](nil, errors.New(msg), requestID))
		return
	}
	req.RespondJSON(encodeMessage[any](nil, err, requestID))
}

func RespondNatsErrorWithContext(ctx context.Context, req NatsRequest, err error) {
	requestID := network.RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = RequestIDFromNatsRequest(req)
	}
	if apiError, ok := err.(network.ApiError); ok {
		msg := fmt.Sprintf("%d:%s", apiError.GetCode(), apiError.GetMessage())
		req.RespondJSON(encodeMessage[any](nil, errors.New(msg), requestID))
		return
	}
	req.RespondJSON(encodeMessage[any](nil, err, requestID))
}

func RequestIDFromNatsRequest(req NatsRequest) string {
	return extractRequestID(req.Data())
}

func ContextFromNatsRequest(req NatsRequest) context.Context {
	requestID := RequestIDFromNatsRequest(req)
	return network.WithRequestID(context.Background(), requestID)
}
