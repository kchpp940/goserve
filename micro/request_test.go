package micro

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
)

func TestRequestNats(t *testing.T) {
	s := RunNatsServerOnPort(t, -1)
	defer s.Shutdown()

	nc, err := nats.Connect(s.ClientURL())
	assert.NoError(t, err)
	defer nc.Close()

	mockNatsClient := &natsClient{
		Conn:    nc,
		Timeout: 2 * time.Second,
	}

	type TestRequest struct {
		Action string `json:"action" validate:"required"`
	}

	type TestResponse struct {
		Message string `json:"message" validate:"required"`
		Status  string `json:"status" validate:"required"`
	}

	t.Run("should send request and receive successful response", func(t *testing.T) {
		subject := "test.success"

		// Mock subscriber responding with success
		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)

			respData := TestResponse{Message: "success", Status: "ok"}
			resp := NewMessage(&respData, nil)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "test"}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "success", resp.Message)
		assert.Equal(t, "ok", resp.Status)
	})

	t.Run("should handle timeout when no subscriber", func(t *testing.T) {
		subject := "test.timeout"

		mockClientTimeout := &natsClient{
			Conn:    nc,
			Timeout: 0 * time.Second,
		}

		reqData := TestRequest{Action: "timeout"}
		resp, err := RequestNats[TestRequest, TestResponse](mockClientTimeout, subject, &reqData)
		assert.Error(t, err)
		assert.ErrorIs(t, err, nats.ErrTimeout)
		assert.Nil(t, resp)
	})

	t.Run("should handle error in response message", func(t *testing.T) {
		subject := "test.error"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			errMsg := "service error occurred"
			resp := NewMessage[TestResponse](nil, errors.New(errMsg))
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "error"}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Equal(t, "service error occurred", err.Error())
		assert.Nil(t, resp)
	})

	t.Run("should handle invalid JSON response", func(t *testing.T) {
		subject := "test.invalid.json"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			m.Respond([]byte(`{invalid json}`))
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "invalid"}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("should handle response with data and error", func(t *testing.T) {
		subject := "test.data.error"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			data := TestResponse{Message: "partial", Status: "error"}
			resp := NewMessage(&data, errors.New("partial error"))
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "partial"}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Equal(t, "partial error", err.Error())
		assert.NotNil(t, resp)
		assert.Equal(t, "partial", resp.Message)
	})

	t.Run("should not handle string types", func(t *testing.T) {
		subject := "test.string"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			data := "simple string response"
			resp := NewMessage(&data, nil)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := "request"
		resp, err := RequestNats[string, string](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "only struct payloads are valid for validation", err.Error())
	})

	t.Run("should handle validation error on request", func(t *testing.T) {
		subject := "test.validation"

		// Request with missing required field
		reqData := TestRequest{Action: ""}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "action is required")
	})

	t.Run("should handle validation error on response", func(t *testing.T) {
		subject := "test.response.validation"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			// Response with missing required field
			data := TestResponse{Message: "incomplete", Status: ""}
			resp := NewMessage(&data, nil)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "validate"}
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.Contains(t, err.Error(), "status is required")
	})

	t.Run("should handle nil request data", func(t *testing.T) {
		subject := "test.nil.request"

		var reqData *TestRequest = nil
		resp, err := RequestNats[TestRequest, TestResponse](mockNatsClient, subject, reqData)
		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("should pass request ID through context", func(t *testing.T) {
		subject := "test.request.id.context"
		testReqID := "test-nats-request-id-12345"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.Equal(t, testReqID, receivedMsg.RequestID)

			respData := TestResponse{Message: "success with request id", Status: "ok"}
			resp := NewMessageWithRequestID(&respData, nil, testReqID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "test"}
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		resp, err := RequestNatsWithContext[TestRequest, TestResponse](ctx, mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "success with request id", resp.Message)
		assert.Equal(t, "ok", resp.Status)
	})

	t.Run("should handle request ID propagation with empty context", func(t *testing.T) {
		subject := "test.request.id.empty"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.Empty(t, receivedMsg.RequestID)

			respData := TestResponse{Message: "success empty", Status: "ok"}
			resp := NewMessage(&respData, nil)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "test"}
		
		ctx := context.Background()
		
		resp, err := RequestNatsWithContext[TestRequest, TestResponse](ctx, mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "success empty", resp.Message)
		assert.Equal(t, "ok", resp.Status)
	})

	t.Run("end-to-end request ID propagation: client -> server -> client with same request ID", func(t *testing.T) {
		subject := "test.request.id.e2e"
		testReqID := "e2e-test-request-id-99999"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.Equal(t, testReqID, receivedMsg.RequestID, "Server should receive the same request ID from client")

			respData := TestResponse{Message: "e2e success", Status: "ok"}
			resp := NewMessageWithRequestID(&respData, nil, receivedMsg.RequestID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "e2e test"}
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		resp, err := RequestNatsWithContext[TestRequest, TestResponse](ctx, mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "e2e success", resp.Message)
		assert.Equal(t, "ok", resp.Status)
		
		rawMsg, err := json.Marshal(NewMessageWithRequestID(resp, nil, testReqID))
		assert.NoError(t, err)
		
		var respMsg message[TestResponse]
		err = json.Unmarshal(rawMsg, &respMsg)
		assert.NoError(t, err)
		assert.Equal(t, testReqID, respMsg.RequestID, "Response should contain the same request ID")
	})

	t.Run("end-to-end request ID propagation: response should not generate new request ID", func(t *testing.T) {
		subject := "test.request.id.no.new"
		testReqID := "test-no-new-id-77777"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			respData := TestResponse{Message: "no new id", Status: "ok"}
			resp := NewMessage(&respData, nil)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "no new id test"}
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		_, rawMsg, err := RequestNatsRaw[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, rawMsg)
		
		var respMsg message[TestResponse]
		err = json.Unmarshal(rawMsg.Data, &respMsg)
		assert.NoError(t, err)
		assert.Empty(t, respMsg.RequestID, "Response should not generate a new request ID if server didn't set one")
		assert.Equal(t, "no new id", respMsg.Data.Message)
	})

	t.Run("end-to-end request ID propagation: request ID should not be lost during transmission", func(t *testing.T) {
		subject := "test.request.id.not.lost"
		testReqID := "id-should-not-be-lost-55555"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[TestRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.NotEmpty(t, receivedMsg.RequestID, "Request ID should not be lost when received by server")
			assert.Equal(t, testReqID, receivedMsg.RequestID)

			respData := TestResponse{Message: "id preserved", Status: "ok"}
			resp := NewMessageWithRequestID(&respData, nil, receivedMsg.RequestID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "preserve id test"}
		
		ctx := context.Background()
		ctx = network.WithRequestID(ctx, testReqID)
		
		resp, err := RequestNatsWithContext[TestRequest, TestResponse](ctx, mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "id preserved", resp.Message)
		assert.Equal(t, "ok", resp.Status)
		
		respMsgJson, err := MsgToJsonWithContext(ctx, resp)
		assert.NoError(t, err)
		
		var respMsg message[TestResponse]
		err = json.Unmarshal(respMsgJson, &respMsg)
		assert.NoError(t, err)
		assert.NotEmpty(t, respMsg.RequestID, "Request ID should not be lost in response")
		assert.Equal(t, testReqID, respMsg.RequestID)
	})
}

func TestRequestNatsRaw(t *testing.T) {
	s := RunNatsServerOnPort(t, -1)
	defer s.Shutdown()

	nc, err := nats.Connect(s.ClientURL())
	assert.NoError(t, err)
	defer nc.Close()

	mockNatsClient := &natsClient{
		Conn:    nc,
		Timeout: 2 * time.Second,
	}

	type TestRequest struct {
		Action string `json:"action"`
	}

	type TestResponse struct {
		Message string `json:"message"`
		Status  string `json:"status"`
	}

	t.Run("should send raw request and receive response", func(t *testing.T) {
		subject := "test.raw.success"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedReq TestRequest
			json.Unmarshal(m.Data, &receivedReq)

			respData := TestResponse{Message: "raw success", Status: "ok"}
			rawResp, _ := json.Marshal(respData)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "test"}
		resp, msg, err := RequestNatsRaw[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotNil(t, msg)
		assert.Equal(t, "raw success", resp.Message)
		assert.Equal(t, "ok", resp.Status)
	})

	t.Run("should handle timeout", func(t *testing.T) {
		subject := "test.raw.timeout"

		mockClientTimeout := &natsClient{
			Conn:    nc,
			Timeout: 0 * time.Second,
		}

		reqData := TestRequest{Action: "timeout"}
		resp, msg, err := RequestNatsRaw[TestRequest, TestResponse](mockClientTimeout, subject, &reqData)
		assert.Error(t, err)
		assert.ErrorIs(t, err, nats.ErrTimeout)
		assert.Nil(t, resp)
		assert.Nil(t, msg)
	})

	t.Run("should handle invalid JSON response", func(t *testing.T) {
		subject := "test.raw.invalid.json"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			m.Respond([]byte(`{invalid json}`))
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "invalid"}
		resp, msg, err := RequestNatsRaw[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.NotNil(t, msg)
	})

	t.Run("should handle marshal error on request", func(t *testing.T) {
		subject := "test.raw.marshal.error"

		// Using a channel which cannot be marshaled to JSON
		type InvalidRequest struct {
			Ch chan int `json:"ch"`
		}

		reqData := InvalidRequest{Ch: make(chan int)}
		resp, msg, err := RequestNatsRaw[InvalidRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Nil(t, msg)
	})

	t.Run("should return raw message for further inspection", func(t *testing.T) {
		subject := "test.raw.inspect"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			respData := TestResponse{Message: "inspect", Status: "ok"}
			rawResp, _ := json.Marshal(respData)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := TestRequest{Action: "inspect"}
		resp, msg, err := RequestNatsRaw[TestRequest, TestResponse](mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotNil(t, msg)
		assert.NotEmpty(t, msg.Data)
	})

	t.Run("should handle different data types", func(t *testing.T) {
		subject := "test.raw.types"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			resp := 42
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		reqData := 10
		resp, msg, err := RequestNatsRaw[int, int](mockNatsClient, subject, &reqData)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotNil(t, msg)
		assert.Equal(t, 42, *resp)
	})
}

func TestHttpToNatsToResponse(t *testing.T) {
	s := RunNatsServerOnPort(t, -1)
	defer s.Shutdown()

	nc, err := nats.Connect(s.ClientURL())
	assert.NoError(t, err)
	defer nc.Close()

	mockNatsClient := &natsClient{
		Conn:    nc,
		Timeout: 2 * time.Second,
	}

	type NatsRequest struct {
		Action string `json:"action" validate:"required"`
	}

	type NatsResponse struct {
		Message string `json:"message" validate:"required"`
		Status  string `json:"status" validate:"required"`
	}

	t.Run("HTTP request with X-Request-ID → NATS → HTTP success response preserves request ID", func(t *testing.T) {
		subject := "test.http.nats.success"
		testReqID := "http-nats-req-id-11111"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[NatsRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.Equal(t, testReqID, receivedMsg.RequestID)

			respData := NatsResponse{Message: "success from nats", Status: "ok"}
			resp := NewMessageWithRequestID(&respData, nil, receivedMsg.RequestID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		gin.SetMode(gin.TestMode)
		router := network.NewRouter(gin.TestMode)
		engine := router.GetEngine()
		engine.Use(network.NewRequestID().Handler)

		engine.GET("/test", func(ctx *gin.Context) {
			httpReqID := network.GetRequestID(ctx)
			assert.Equal(t, testReqID, httpReqID)

			reqData := NatsRequest{Action: "test"}
			natsCtx := network.WithRequestID(ctx, httpReqID)
			
			resp, err := RequestNatsWithContext[NatsRequest, NatsResponse](natsCtx, mockNatsClient, subject, &reqData)
			assert.NoError(t, err)
			assert.NotNil(t, resp)
			assert.Equal(t, "success from nats", resp.Message)

			network.SendSuccessDataResponse(ctx, "success", resp)
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set(network.RequestIDHeader, testReqID)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		respReqID := rr.Header().Get(network.RequestIDHeader)
		assert.Equal(t, testReqID, respReqID)
		assert.Contains(t, rr.Body.String(), `"message":"success"`)
		assert.Contains(t, rr.Body.String(), `"success from nats"`)
	})

	t.Run("HTTP request with X-Request-ID → NATS → HTTP error response preserves request ID", func(t *testing.T) {
		subject := "test.http.nats.error"
		testReqID := "http-nats-error-id-22222"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[NatsRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.Equal(t, testReqID, receivedMsg.RequestID)

			resp := NewMessageWithRequestID[NatsResponse](nil, errors.New("nats service error"), receivedMsg.RequestID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		gin.SetMode(gin.TestMode)
		router := network.NewRouter(gin.TestMode)
		engine := router.GetEngine()
		engine.Use(network.NewRequestID().Handler)

		engine.GET("/test-error", func(ctx *gin.Context) {
			httpReqID := network.GetRequestID(ctx)
			assert.Equal(t, testReqID, httpReqID)

			reqData := NatsRequest{Action: "test"}
			natsCtx := network.WithRequestID(ctx, httpReqID)
			
			_, err := RequestNatsWithContext[NatsRequest, NatsResponse](natsCtx, mockNatsClient, subject, &reqData)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "nats service error")

			network.SendInternalServerError(ctx, "failed to call nats service", err)
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test-error", nil)
		req.Header.Set(network.RequestIDHeader, testReqID)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		respReqID := rr.Header().Get(network.RequestIDHeader)
		assert.Equal(t, testReqID, respReqID)
	})

	t.Run("HTTP request without X-Request-ID → NATS → HTTP response generates new request ID", func(t *testing.T) {
		subject := "test.http.nats.generate"

		_, err := nc.Subscribe(subject, func(m *nats.Msg) {
			var receivedMsg message[NatsRequest]
			json.Unmarshal(m.Data, &receivedMsg)
			
			assert.NotEmpty(t, receivedMsg.RequestID)

			respData := NatsResponse{Message: "generated id", Status: "ok"}
			resp := NewMessageWithRequestID(&respData, nil, receivedMsg.RequestID)
			rawResp, _ := json.Marshal(resp)
			m.Respond(rawResp)
		})
		assert.NoError(t, err)

		gin.SetMode(gin.TestMode)
		router := network.NewRouter(gin.TestMode)
		engine := router.GetEngine()
		engine.Use(network.NewRequestID().Handler)

		var generatedReqID string
		engine.GET("/test-generate", func(ctx *gin.Context) {
			httpReqID := network.GetRequestID(ctx)
			assert.NotEmpty(t, httpReqID)
			generatedReqID = httpReqID

			reqData := NatsRequest{Action: "test"}
			natsCtx := network.WithRequestID(ctx, httpReqID)
			
			resp, err := RequestNatsWithContext[NatsRequest, NatsResponse](natsCtx, mockNatsClient, subject, &reqData)
			assert.NoError(t, err)
			assert.NotNil(t, resp)

			network.SendSuccessMsgResponse(ctx, "success")
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test-generate", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		respReqID := rr.Header().Get(network.RequestIDHeader)
		assert.NotEmpty(t, respReqID)
		assert.Equal(t, generatedReqID, respReqID)
	})
}
