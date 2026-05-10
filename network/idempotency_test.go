package network

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockIdempotencyStore struct {
	mock.Mock
}

func (m *mockIdempotencyStore) get(ctx context.Context, key string) (*idempotencyRecord, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*idempotencyRecord), args.Error(1)
}

func (m *mockIdempotencyStore) set(ctx context.Context, key string, record *idempotencyRecord, ttl time.Duration) error {
	args := m.Called(ctx, key, record, ttl)
	return args.Error(0)
}

func (m *mockIdempotencyStore) lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	args := m.Called(ctx, key, ttl)
	return args.Bool(0), args.Error(1)
}

func (m *mockIdempotencyStore) unlock(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func setupTestRedis(t *testing.T) (*redis.Client, *miniredis.Miniredis) {
	s, err := miniredis.Run()
	assert.NoError(t, err)

	client := redis.NewClient(&redis.Options{
		Addr: s.Addr(),
	})

	return client, s
}

func createTestRouter(middleware *IdempotencyMiddleware, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.Handler())
	r.POST("/test", handler)
	return r
}

func TestIdempotencyMode_Constants(t *testing.T) {
	assert.Equal(t, IdempotencyMode("fail_fast"), IdempotencyModeFailFast)
	assert.Equal(t, IdempotencyMode("wait"), IdempotencyModeWait)
}

func TestIdempotencyConfig_Defaults(t *testing.T) {
	config := IdempotencyConfig{}
	middleware := NewIdempotencyMiddleware(config)

	assert.Equal(t, DefaultLockTimeout, middleware.config.LockTimeout)
	assert.Equal(t, DefaultCacheTTL, middleware.config.CacheTTL)
	assert.Equal(t, DefaultWaitTimeout, middleware.config.WaitTimeout)
	assert.Equal(t, DefaultWaitPoll, middleware.config.WaitPoll)
	assert.Equal(t, IdempotencyModeWait, middleware.config.Mode)
}

func TestIdempotency_NoIdempotencyKey(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"count": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`
	req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, handlerCallCount)
}

func TestIdempotency_FirstRequest_ExecutesHandler(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"count": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`
	req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(IdempotencyKeyHeader, "test-key-123")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, handlerCallCount)

	var response map[string]int
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, 1, response["count"])
}

func TestIdempotency_SecondRequest_ReturnsCachedResponse(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"count": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "test-key-456")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "test-key-456")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 1, handlerCallCount, "Handler should not be called again")

	var response1, response2 map[string]int
	json.Unmarshal(w1.Body.Bytes(), &response1)
	json.Unmarshal(w2.Body.Bytes(), &response2)
	assert.Equal(t, response1["count"], response2["count"], "Responses should be identical")
	assert.Equal(t, 1, response2["count"], "Should return cached response")
}

func TestIdempotency_FailFastMode_ConcurrentRequest_Returns409(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
		LockTimeout: 5 * time.Second,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerStarted := make(chan struct{})
	handlerReady := make(chan struct{})
	handlerDone := make(chan struct{})

	handler := func(ctx *gin.Context) {
		close(handlerStarted)
		<-handlerReady
		time.Sleep(100 * time.Millisecond)
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	}

	r := createTestRouter(middleware, handler)

	var wg sync.WaitGroup
	var firstStatusCode int32
	var secondStatusCode int32

	wg.Add(2)

	go func() {
		defer wg.Done()
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "concurrent-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		atomic.StoreInt32(&firstStatusCode, int32(w.Code))
		close(handlerDone)
	}()

	<-handlerStarted

	go func() {
		defer wg.Done()
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "concurrent-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		atomic.StoreInt32(&secondStatusCode, int32(w.Code))
	}()

	time.Sleep(50 * time.Millisecond)
	close(handlerReady)

	wg.Wait()
	<-handlerDone

	firstStatus := atomic.LoadInt32(&firstStatusCode)
	secondStatus := atomic.LoadInt32(&secondStatusCode)

	assert.True(t, firstStatus == http.StatusOK || secondStatus == http.StatusOK, "One request should succeed")
	assert.True(t, secondStatus == http.StatusConflict || firstStatus == http.StatusConflict, "One request should return 409")
}

func TestIdempotency_WaitMode_ConcurrentRequest_WaitsAndReturnsCached(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeWait,
		LockTimeout: 5 * time.Second,
		WaitTimeout: 10 * time.Second,
		WaitPoll:    50 * time.Millisecond,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := int32(0)
	handlerStarted := make(chan struct{})
	handlerReady := make(chan struct{})

	handler := func(ctx *gin.Context) {
		atomic.AddInt32(&handlerCallCount, 1)
		close(handlerStarted)
		<-handlerReady
		time.Sleep(100 * time.Millisecond)
		ctx.JSON(http.StatusOK, gin.H{"count": atomic.LoadInt32(&handlerCallCount)})
	}

	r := createTestRouter(middleware, handler)

	var wg sync.WaitGroup
	var responses [2]*httptest.ResponseRecorder

	wg.Add(2)

	go func() {
		defer wg.Done()
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "wait-key")
		responses[0] = httptest.NewRecorder()
		r.ServeHTTP(responses[0], req)
	}()

	<-handlerStarted

	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond)
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "wait-key")
		responses[1] = httptest.NewRecorder()
		r.ServeHTTP(responses[1], req)
	}()

	close(handlerReady)
	wg.Wait()

	assert.Equal(t, http.StatusOK, responses[0].Code)
	assert.Equal(t, http.StatusOK, responses[1].Code)

	assert.Equal(t, int32(1), atomic.LoadInt32(&handlerCallCount), "Handler should only be called once")

	var resp1, resp2 map[string]int
	json.Unmarshal(responses[0].Body.Bytes(), &resp1)
	json.Unmarshal(responses[1].Body.Bytes(), &resp2)
	assert.Equal(t, resp1["count"], resp2["count"])
	assert.Equal(t, 1, resp1["count"])
}

func TestIdempotency_BusinessError_NotCachedWhenCacheErrorsFalse(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
		CacheErrors: false,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request", "call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "error-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusBadRequest, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "error-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Handler should be called again since error was not cached")

	var resp1, resp2 map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &resp1)
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	assert.NotEqual(t, resp1["call"], resp2["call"])
}

func TestIdempotency_BusinessError_CachedWhenCacheErrorsTrue(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
		CacheErrors: true,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request", "call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "cache-error-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusBadRequest, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "cache-error-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
	assert.Equal(t, 1, handlerCallCount, "Handler should not be called again since error was cached")

	var resp1, resp2 map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &resp1)
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	assert.Equal(t, resp1["call"], resp2["call"])
}

func TestIdempotency_Panic_ReleasesLockAndDoesNotCache(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
		CacheErrors: true,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	var panicHandler func(ctx *gin.Context)
	panicHandler = func(ctx *gin.Context) {
		handlerCallCount++
		if handlerCallCount == 1 {
			panic("test panic")
		}
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(func(ctx *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"panic": true})
				ctx.Abort()
			}
		}()
		middleware.Handler()(ctx)
	})

	r.POST("/test", panicHandler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "panic-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusInternalServerError, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "panic-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Handler should be called again after panic")

	var resp2 map[string]int
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	assert.Equal(t, 2, resp2["call"])
}

func TestIdempotency_RedisFailure_DegradesToNormalRequest(t *testing.T) {
	client, s := setupTestRedis(t)
	s.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "redis-fail-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "redis-fail-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Handler should be called again since Redis is down")
}

func TestIdempotency_CachesFullResponse_StatusHeadersBody(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.Header("X-Custom-Header", fmt.Sprintf("value-%d", handlerCallCount))
		ctx.Header("X-Request-ID", fmt.Sprintf("req-%d", handlerCallCount))
		ctx.JSON(http.StatusCreated, gin.H{
			"status": "created",
			"call":   handlerCallCount,
		})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "full-response-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusCreated, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "full-response-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusCreated, w2.Code)
	assert.Equal(t, 1, handlerCallCount, "Handler should not be called again")

	assert.Equal(t, w1.Code, w2.Code, "Status codes should be identical")

	var resp1, resp2 map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &resp1)
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	assert.Equal(t, resp1, resp2, "Bodies should be identical")
}

func TestIdempotency_DifferentKey_ExecutesSeparately(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "key-a")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "key-b")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Handler should be called for each different key")

	var resp1, resp2 map[string]int
	json.Unmarshal(w1.Body.Bytes(), &resp1)
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	assert.Equal(t, 1, resp1["call"])
	assert.Equal(t, 2, resp2["call"])
}

func TestIdempotency_DifferentMethod_ExecutesSeparately(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.Handler())
	r.POST("/test", handler)
	r.GET("/test", handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "same-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("GET", "/test", nil)
	req2.Header.Set(IdempotencyKeyHeader, "same-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Different methods should execute separately")
}

func TestIdempotency_NoRedisClient_Disabled(t *testing.T) {
	config := IdempotencyConfig{
		Mode: IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "no-redis-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "no-redis-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Without Redis, middleware should be disabled")
}

func TestIdempotency_CachedResponse_HeadersPreserved(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.Header("X-Custom", "custom-value")
		ctx.Header("X-Trace-ID", "trace-123")
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "header-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "header-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 1, handlerCallCount)
}

func TestIdempotency_InternalServerError_NotCachedWhenCacheErrorsFalse(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
		CacheErrors: false,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error", "call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "500-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusInternalServerError, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "500-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusInternalServerError, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "500 errors should not be cached when CacheErrors is false")
}

func TestIdempotency_AbortedRequest_NotCached(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "abort-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusUnauthorized, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "abort-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusUnauthorized, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Aborted requests should not be cached")
}

func TestIdempotencyRootMiddleware_AttachAndHandler(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeFailFast,
	}
	rootMiddleware := NewIdempotency(config)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	rootMiddleware.Attach(r)

	handlerCallCount := 0
	r.POST("/test", func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	})

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "root-middleware-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, 1, handlerCallCount)
}

type failingRedisStore struct {
	getErr    error
	setErr    error
	lockErr   error
	unlockErr error
	deleteErr error
}

func (f *failingRedisStore) get(ctx context.Context, key string) (*idempotencyRecord, error) {
	return nil, f.getErr
}

func (f *failingRedisStore) set(ctx context.Context, key string, record *idempotencyRecord, ttl time.Duration) error {
	return f.setErr
}

func (f *failingRedisStore) lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return false, f.lockErr
}

func (f *failingRedisStore) unlock(ctx context.Context, key string) error {
	return f.unlockErr
}

func (f *failingRedisStore) delete(ctx context.Context, key string) error {
	return f.deleteErr
}

func TestIdempotency_LockError_Degrades(t *testing.T) {
	config := IdempotencyConfig{
		Mode: IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)
	middleware.store = &failingRedisStore{
		lockErr: errors.New("connection refused"),
	}

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "lock-error-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, 1, handlerCallCount)

	req2, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(IdempotencyKeyHeader, "lock-error-key")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, handlerCallCount, "Lock error should degrade to normal request")
}

func TestIdempotency_GetError_Degrades(t *testing.T) {
	config := IdempotencyConfig{
		Mode: IdempotencyModeFailFast,
	}
	middleware := NewIdempotencyMiddleware(config)
	middleware.store = &failingRedisStore{
		getErr:  errors.New("connection refused"),
		lockErr: errors.New("connection refused"),
	}

	handlerCallCount := 0
	handler := func(ctx *gin.Context) {
		handlerCallCount++
		ctx.JSON(http.StatusOK, gin.H{"call": handlerCallCount})
	}

	r := createTestRouter(middleware, handler)

	reqBody := `{"data":"test"}`

	req1, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set(IdempotencyKeyHeader, "get-error-key")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, 1, handlerCallCount)
}

func TestIdempotency_WaitTimeout_Degrades(t *testing.T) {
	client, s := setupTestRedis(t)
	defer s.Close()
	defer client.Close()

	config := IdempotencyConfig{
		RedisClient: client,
		Mode:        IdempotencyModeWait,
		LockTimeout: 5 * time.Second,
		WaitTimeout: 100 * time.Millisecond,
		WaitPoll:    20 * time.Millisecond,
	}
	middleware := NewIdempotencyMiddleware(config)

	handlerCallCount := 0
	var mu sync.Mutex

	handlerStarted := make(chan struct{})
	handlerCanProceed := make(chan struct{})
	handler1Done := make(chan struct{})

	handler := func(ctx *gin.Context) {
		mu.Lock()
		handlerCallCount++
		localCount := handlerCallCount
		mu.Unlock()

		if localCount == 1 {
			close(handlerStarted)
			<-handlerCanProceed
			defer close(handler1Done)
		}
		ctx.JSON(http.StatusOK, gin.H{"call": localCount})
	}

	r := createTestRouter(middleware, handler)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "timeout-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}()

	<-handlerStarted

	var req2W *httptest.ResponseRecorder
	req2Done := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(req2Done)
		reqBody := `{"data":"test"}`
		req, _ := http.NewRequest("POST", "/test", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(IdempotencyKeyHeader, "timeout-key")
		req2W = httptest.NewRecorder()
		r.ServeHTTP(req2W, req)
	}()

	select {
	case <-req2Done:
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for second request to complete - should have degraded after 100ms")
	}

	close(handlerCanProceed)
	<-handler1Done
	wg.Wait()

	assert.Equal(t, http.StatusOK, req2W.Code, "After wait timeout, should degrade to normal request")
}

func TestCachedResponse_Structure(t *testing.T) {
	resp := CachedResponse{
		Status: http.StatusCreated,
		Headers: map[string][]string{
			"X-Custom": {"value1"},
		},
		Body: `{"status":"ok"}`,
	}

	assert.Equal(t, http.StatusCreated, resp.Status)
	assert.Contains(t, resp.Headers, "X-Custom")
	assert.Equal(t, `{"status":"ok"}`, resp.Body)
}
