package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestIdempotencyMiddleware_NoIdempotencyKey(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "success"})
	}

	rr := network.MockTestRootMiddleware(t, middleware, handler, nil)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"success"`)
}

func TestIdempotencyMiddleware_FirstRequest(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "first request"})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-1",
	}

	rr := network.MockTestRootMiddleware(t, middleware, handler, headers)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"message":"first request"`)
}

func TestIdempotencyMiddleware_DuplicateRequest_ReturnCached(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"message": "request", "count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-2",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"count":1`)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr2.Code)
	assert.Contains(t, rr2.Body.String(), `"count":1`)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
}

func TestIdempotencyMiddleware_DuplicateRequest_ConflictError(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = false
	config.ConflictMessage = "custom conflict message"
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"message": "request"})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-3",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr1.Code)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusConflict, rr2.Code)
	assert.Contains(t, rr2.Body.String(), "custom conflict message")

	assert.Equal(t, 1, requestCount)
}

func TestIdempotencyMiddleware_ProcessingRequest_WaitAndReturnCached(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	config.LockTimeout = 5 * time.Second
	middleware := NewIdempotency(config)

	var requestCount int32
	var firstRequestStarted sync.WaitGroup
	firstRequestStarted.Add(1)

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)

	engine.GET("/", func(ctx *gin.Context) {
		atomic.AddInt32(&requestCount, 1)
		firstRequestStarted.Done()
		time.Sleep(200 * time.Millisecond)
		ctx.JSON(http.StatusOK, gin.H{"count": atomic.LoadInt32(&requestCount)})
	})

	var rr1, rr2 *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		rr1 = httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set(IdempotencyKeyHeader, "test-concurrent-wait")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr1, req)
	}()

	go func() {
		defer wg.Done()
		firstRequestStarted.Wait()
		time.Sleep(50 * time.Millisecond)
		rr2 = httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set(IdempotencyKeyHeader, "test-concurrent-wait")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr2, req)
	}()

	wg.Wait()

	assert.Equal(t, int32(1), atomic.LoadInt32(&requestCount))
	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Equal(t, http.StatusOK, rr2.Code)
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
	assert.Contains(t, rr2.Body.String(), `"count":1`)
}

func TestIdempotencyMiddleware_ProcessingRequest_ConflictError(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = false
	config.LockTimeout = 5 * time.Second
	middleware := NewIdempotency(config)

	var requestCount int32
	var firstRequestStarted sync.WaitGroup
	firstRequestStarted.Add(1)

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)

	engine.GET("/", func(ctx *gin.Context) {
		atomic.AddInt32(&requestCount, 1)
		firstRequestStarted.Done()
		time.Sleep(200 * time.Millisecond)
		ctx.JSON(http.StatusOK, gin.H{"count": atomic.LoadInt32(&requestCount)})
	})

	var rr1, rr2 *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		rr1 = httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set(IdempotencyKeyHeader, "test-concurrent-conflict")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr1, req)
	}()

	go func() {
		defer wg.Done()
		firstRequestStarted.Wait()
		time.Sleep(50 * time.Millisecond)
		rr2 = httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set(IdempotencyKeyHeader, "test-concurrent-conflict")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr2, req)
	}()

	wg.Wait()

	assert.Equal(t, int32(1), atomic.LoadInt32(&requestCount))
	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Equal(t, http.StatusConflict, rr2.Code)
}

func TestIdempotencyMiddleware_DifferentKeys(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"message": "request", "count": requestCount})
	}

	headers1 := map[string]string{
		IdempotencyKeyHeader: "test-key-a",
	}
	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers1)
	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"count":1`)

	headers2 := map[string]string{
		IdempotencyKeyHeader: "test-key-b",
	}
	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers2)
	assert.Equal(t, http.StatusOK, rr2.Code)
	assert.Contains(t, rr2.Body.String(), `"count":2`)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_IncludeMethod(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.IncludeMethod = true
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	engine := gin.New()
	middleware.Attach(engine)

	requestCount := 0
	engine.GET("/test", func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"method": "GET", "count": requestCount})
	})
	engine.POST("/test", func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"method": "POST", "count": requestCount})
	})

	req1, _ := http.NewRequest("GET", "/test", nil)
	req1.Header.Set(IdempotencyKeyHeader, "test-key-method")
	req1.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr, req1)

	assert.Contains(t, rr.Body.String(), `"method":"GET"`)
	assert.Contains(t, rr.Body.String(), `"count":1`)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/test", nil)
	req2.Header.Set(IdempotencyKeyHeader, "test-key-method")
	req2.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr2, req2)

	assert.Contains(t, rr2.Body.String(), `"method":"POST"`)
	assert.Contains(t, rr2.Body.String(), `"count":2`)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_IncludePath(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.IncludePath = true
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	engine := gin.New()
	middleware.Attach(engine)

	requestCount := 0
	engine.GET("/path1", func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"path": "/path1", "count": requestCount})
	})
	engine.GET("/path2", func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"path": "/path2", "count": requestCount})
	})

	req1, _ := http.NewRequest("GET", "/path1", nil)
	req1.Header.Set(IdempotencyKeyHeader, "test-key-path")
	req1.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr, req1)

	assert.Contains(t, rr.Body.String(), `"path":"/path1"`)
	assert.Contains(t, rr.Body.String(), `"count":1`)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/path2", nil)
	req2.Header.Set(IdempotencyKeyHeader, "test-key-path")
	req2.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr2, req2)

	assert.Contains(t, rr2.Body.String(), `"path":"/path2"`)
	assert.Contains(t, rr2.Body.String(), `"count":2`)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_UserKeyFunc(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.IncludeUserKey = true
	config.UserKeyFunc = func(ctx *gin.Context) string {
		return ctx.GetHeader("X-User-ID")
	}
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	req1, _ := http.NewRequest("GET", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "test-key-user")
	req1.Header.Set("X-User-ID", "user1")
	req1.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr, req1)

	assert.Equal(t, 1, requestCount)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "test-key-user")
	req2.Header.Set("X-User-ID", "user2")
	req2.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_BusinessErrorResponse_Cached(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-400",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusBadRequest, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"count":1`)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusBadRequest, rr2.Code)
	assert.Contains(t, rr2.Body.String(), `"count":1`)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
}

func TestIdempotencyMiddleware_ServerErrorResponse_Cached(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "server error", "count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-500",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusInternalServerError, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"count":1`)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusInternalServerError, rr2.Code)
	assert.Contains(t, rr2.Body.String(), `"count":1`)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
}

func TestIdempotencyMiddleware_Panic_ReleaseLockAndNotCached(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	middleware := NewIdempotency(config)

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)

	var generatedKey string
	panicOccurred := false

	engine.GET("/panic", func(ctx *gin.Context) {
		idemKey := ctx.GetHeader(IdempotencyKeyHeader)
		rawKey := "idempotency:" + idemKey + ":GET:/panic"
		h := sha256.Sum256([]byte(rawKey))
		generatedKey = hex.EncodeToString(h[:])
		panicOccurred = true
		panic("test panic")
	})

	req, _ := http.NewRequest("GET", "/panic", nil)
	req.Header.Set(IdempotencyKeyHeader, "test-key-panic")
	req.Header.Set("Content-Type", "application/json")

	panicked := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicked = true
			}
		}()
		rr := httptest.NewRecorder()
		engine.ServeHTTP(rr, req)
	}()

	assert.True(t, panicked)
	assert.True(t, panicOccurred)
	assert.NotEmpty(t, generatedKey)
	assert.False(t, mockStore.HasRecord(generatedKey))
	assert.False(t, mockStore.IsLocked(generatedKey))
}

func TestIdempotencyMiddleware_RedisGetError_FallbackToNormal(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	mockStore.SetError("Get", errors.New("redis connection error"))
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-get-error",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr1.Code)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr2.Code)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_RedisSetError_FallbackToNormal(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		if requestCount == 1 {
			mockStore.SetError("Set", errors.New("redis set error"))
		}
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-set-error",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"count":1`)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr2.Code)
	assert.Contains(t, rr2.Body.String(), `"count":2`)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_RedisTryAcquireError_FallbackToNormal(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	mockStore.SetError("TryAcquire", errors.New("redis lock error"))
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	headers := map[string]string{
		IdempotencyKeyHeader: "test-key-lock-error",
	}

	rr1 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr1.Code)

	rr2 := network.MockTestRootMiddleware(t, middleware, handler, headers)
	assert.Equal(t, http.StatusOK, rr2.Code)

	assert.Equal(t, 2, requestCount)
}

func TestIdempotencyMiddleware_RealGinPostLink(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	config.IncludeMethod = true
	config.IncludePath = true
	middleware := NewIdempotency(config)

	var requestCount int32

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)

	engine.POST("/api/v1/resources", func(ctx *gin.Context) {
		count := atomic.AddInt32(&requestCount, 1)

		ctx.Header("X-Request-ID", "req-1")
		ctx.Header("X-Custom-Header", "custom-value")
		ctx.Header("Content-Type", "application/json")

		body := gin.H{
			"id":      100 + count,
			"name":    "test-resource",
			"status":  "created",
			"count":   count,
			"message": "resource created successfully",
		}

		ctx.JSON(http.StatusCreated, body)
	})

	idempotencyKey := "test-real-gin-link-post-key"

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/api/v1/resources", bytes.NewBuffer([]byte(`{"name":"test"}`)))
	req1.Header.Set(IdempotencyKeyHeader, idempotencyKey)
	req1.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr1, req1)

	firstResponseBody := rr1.Body.String()

	assert.Equal(t, http.StatusCreated, rr1.Code)
	assert.Equal(t, int32(1), atomic.LoadInt32(&requestCount))
	assert.Contains(t, firstResponseBody, `"count":1`)
	assert.Equal(t, "req-1", rr1.Header().Get("X-Request-ID"))

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/api/v1/resources", bytes.NewBuffer([]byte(`{"name":"test"}`)))
	req2.Header.Set(IdempotencyKeyHeader, idempotencyKey)
	req2.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, int32(1), atomic.LoadInt32(&requestCount))

	assert.Equal(t, rr1.Code, rr2.Code)
	assert.Equal(t, firstResponseBody, rr2.Body.String())
	assert.Equal(t, rr1.Header().Get("X-Request-ID"), rr2.Header().Get("X-Request-ID"))
	assert.Equal(t, rr1.Header().Get("X-Custom-Header"), rr2.Header().Get("X-Custom-Header"))
	assert.Equal(t, rr1.Header().Get("Content-Type"), rr2.Header().Get("Content-Type"))
	assert.Contains(t, rr2.Body.String(), `"count":1`)

	rr3 := httptest.NewRecorder()
	req3, _ := http.NewRequest("POST", "/api/v1/resources", bytes.NewBuffer([]byte(`{"name":"test"}`)))
	req3.Header.Set(IdempotencyKeyHeader, "different-key")
	req3.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr3, req3)

	assert.Equal(t, int32(2), atomic.LoadInt32(&requestCount))
	assert.Contains(t, rr3.Body.String(), `"count":2`)
}

func TestIdempotencyMiddleware_ResponseHeaders(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)

	engine.GET("/", func(ctx *gin.Context) {
		ctx.Header("X-Custom-Header", "custom-value")
		ctx.Header("X-Request-ID", "req-123")
		ctx.Header("Cache-Control", "no-cache")
		ctx.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	var rr1, rr2 *httptest.ResponseRecorder
	for i := 0; i < 2; i++ {
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set(IdempotencyKeyHeader, "test-headers")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr, req)

		if i == 0 {
			rr1 = rr
		} else {
			rr2 = rr
		}
	}

	assert.Equal(t, rr1.Header().Get("X-Custom-Header"), rr2.Header().Get("X-Custom-Header"))
	assert.Equal(t, rr1.Header().Get("X-Request-ID"), rr2.Header().Get("X-Request-ID"))
	assert.Equal(t, rr1.Header().Get("Cache-Control"), rr2.Header().Get("Cache-Control"))
}

func TestIdempotencyMiddleware_RecordSerialization(t *testing.T) {
	record := &IdempotencyRecord{
		Status:     StatusCompleted,
		StatusCode: http.StatusOK,
		Headers: http.Header{
			"Content-Type": []string{"application/json"},
			"X-Custom":     []string{"value"},
		},
		Body: []byte(`{"message":"success"}`),
	}

	data, err := json.Marshal(record)
	assert.NoError(t, err)

	var decoded IdempotencyRecord
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)

	assert.Equal(t, record.Status, decoded.Status)
	assert.Equal(t, record.StatusCode, decoded.StatusCode)
	assert.Equal(t, record.Body, decoded.Body)
}

func TestIdempotencyMiddleware_CustomHeader(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.KeyHeader = "X-Custom-Idempotency-Key"
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	for i := 0; i < 2; i++ {
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set("X-Custom-Idempotency-Key", "custom-header-key")
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	}

	assert.Equal(t, 1, requestCount)
}

func TestIdempotencyMiddleware_DisableIncludeMethodAndPath(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.IncludeMethod = false
	config.IncludePath = false
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusOK, gin.H{"count": requestCount})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/path1", handler)
	engine.POST("/path2", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/path1", nil)
	req1.Header.Set(IdempotencyKeyHeader, "same-key")
	req1.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr1, req1)

	assert.Contains(t, rr1.Body.String(), `"count":1`)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/path2", nil)
	req2.Header.Set(IdempotencyKeyHeader, "same-key")
	req2.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rr2, req2)

	assert.Contains(t, rr2.Body.String(), `"count":1`)

	assert.Equal(t, 1, requestCount)
}

func TestIdempotencyMiddleware_NilConfig(t *testing.T) {
	assert.Panics(t, func() {
		NewIdempotency(nil)
	})
}

func TestIdempotencyMiddleware_NilStore(t *testing.T) {
	assert.Panics(t, func() {
		NewIdempotency(&IdempotencyConfig{})
	})
}

func TestCaptureResponseWriter_MultipleWriteHeader(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.Writer.WriteHeader(http.StatusAccepted)
		ctx.Writer.WriteHeader(http.StatusNoContent)
		ctx.JSON(http.StatusOK, gin.H{"message": "success"})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "multi-write-header")
	engine.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusAccepted, rr1.Code)
	assert.Contains(t, rr1.Body.String(), `"message":"success"`)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "multi-write-header")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, http.StatusAccepted, rr2.Code)
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
}

func TestCaptureResponseWriter_OnlyHeaderNoBody(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.Header("X-Custom-Header", "custom-value")
		ctx.Writer.WriteHeader(http.StatusNoContent)
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "no-body")
	engine.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusNoContent, rr1.Code)
	assert.Equal(t, "", rr1.Body.String())
	assert.Equal(t, "custom-value", rr1.Header().Get("X-Custom-Header"))

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "no-body")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, http.StatusNoContent, rr2.Code)
	assert.Equal(t, "", rr2.Body.String())
	assert.Equal(t, "custom-value", rr2.Header().Get("X-Custom-Header"))
}

func TestCaptureResponseWriter_EmptyBody(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.Writer.Write([]byte{})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "empty-body")
	engine.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Equal(t, "", rr1.Body.String())

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "empty-body")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, http.StatusOK, rr2.Code)
	assert.Equal(t, "", rr2.Body.String())
}

func TestCaptureResponseWriter_DuplicateHeader(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.Writer.Header().Set("X-Single-Value", "value1")
		ctx.Writer.Header().Set("X-Single-Value", "value2")
		ctx.JSON(http.StatusOK, gin.H{"message": "success"})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "duplicate-header")
	engine.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusOK, rr1.Code)
	assert.Equal(t, "value2", rr1.Header().Get("X-Single-Value"))

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "duplicate-header")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, rr1.Header().Get("X-Single-Value"), rr2.Header().Get("X-Single-Value"))
}

func TestCaptureResponseWriter_JSONResponseHeader(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	requestCount := 0
	handler := func(ctx *gin.Context) {
		requestCount++
		ctx.JSON(http.StatusCreated, gin.H{"id": 1, "name": "test"})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.POST("/", handler)

	rr1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/", nil)
	req1.Header.Set(IdempotencyKeyHeader, "json-header")
	engine.ServeHTTP(rr1, req1)

	assert.Equal(t, http.StatusCreated, rr1.Code)
	assert.Equal(t, "application/json; charset=utf-8", rr1.Header().Get("Content-Type"))
	assert.Contains(t, rr1.Body.String(), `"id":1`)

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/", nil)
	req2.Header.Set(IdempotencyKeyHeader, "json-header")
	engine.ServeHTTP(rr2, req2)

	assert.Equal(t, 1, requestCount)
	assert.Equal(t, rr1.Code, rr2.Code)
	assert.Equal(t, rr1.Header().Get("Content-Type"), rr2.Header().Get("Content-Type"))
	assert.Equal(t, rr1.Body.String(), rr2.Body.String())
}

func TestCaptureResponseWriter_HandlerCallsFlush(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		ctx.Writer.Write([]byte("partial"))
		ctx.Writer.Flush()
		ctx.Writer.Write([]byte("-complete"))
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set(IdempotencyKeyHeader, "flush-test")
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "partial-complete", rr.Body.String())
}

func TestCaptureResponseWriter_HandlerCallsWriteHeaderNow(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		ctx.Writer.WriteHeader(http.StatusAccepted)
		ctx.Writer.WriteHeaderNow()
		ctx.Writer.Write([]byte("after-write-header-now"))
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set(IdempotencyKeyHeader, "write-header-now")
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
	assert.Equal(t, "after-write-header-now", rr.Body.String())
}

func TestCaptureResponseWriter_HandlerCallsCloseNotify(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		notifyCh := ctx.Writer.CloseNotify()
		ctx.Set("close-notify-called", true)
		ctx.JSON(http.StatusOK, gin.H{"close_notify_nil": notifyCh == nil})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set(IdempotencyKeyHeader, "close-notify")
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"close_notify_nil":true`)
}

func TestCaptureResponseWriter_HandlerCallsPusher(t *testing.T) {
	mockStore := NewMockIdempotencyStore()
	config := DefaultIdempotencyConfig(mockStore)
	config.OnDuplicateReturn = true
	middleware := NewIdempotency(config)

	handler := func(ctx *gin.Context) {
		pusher := ctx.Writer.Pusher()
		ctx.Set("pusher-called", true)
		ctx.JSON(http.StatusOK, gin.H{"has_pusher": pusher != nil})
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	middleware.Attach(engine)
	engine.GET("/", handler)

	rr := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set(IdempotencyKeyHeader, "pusher")
	engine.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestCaptureResponseWriter_Standalone_DirectMethods(t *testing.T) {
	recorder := &captureResponseWriter{
		header: make(http.Header),
		body:   &bytes.Buffer{},
	}

	recorder.Header().Set("X-Test", "value")
	recorder.WriteHeader(http.StatusCreated)
	n, err := recorder.Write([]byte("test-body"))
	assert.NoError(t, err)
	assert.Equal(t, 9, n)

	n, err = recorder.WriteString("string")
	assert.NoError(t, err)
	assert.Equal(t, 6, n)

	assert.Equal(t, http.StatusCreated, recorder.Status())
	assert.Equal(t, 15, recorder.Size())
	assert.True(t, recorder.Written())
	assert.Equal(t, "test-bodystring", recorder.body.String())
	assert.Equal(t, "value", recorder.Header().Get("X-Test"))

	assert.Nil(t, recorder.CloseNotify())
	recorder.Flush()
	recorder.WriteHeaderNow()

	conn, rw, err := recorder.Hijack()
	assert.Error(t, err)
	assert.Nil(t, conn)
	assert.Nil(t, rw)

	assert.Nil(t, recorder.Pusher())
}
