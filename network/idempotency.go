package network

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	IdempotencyKeyHeader = "Idempotency-Key"
	DefaultLockTimeout   = 10 * time.Second
	DefaultCacheTTL      = 5 * time.Minute
	DefaultWaitTimeout   = 30 * time.Second
	DefaultWaitPoll      = 100 * time.Millisecond
)

type IdempotencyMode string

const (
	IdempotencyModeFailFast IdempotencyMode = "fail_fast"
	IdempotencyModeWait     IdempotencyMode = "wait"
)

type IdempotencyConfig struct {
	RedisClient *redis.Client
	LockTimeout time.Duration
	CacheTTL    time.Duration
	Mode        IdempotencyMode
	WaitTimeout time.Duration
	WaitPoll    time.Duration
	CacheErrors bool
}

type CachedResponse struct {
	Status  int                 `json:"status"`
	Headers map[string][]string `json:"headers"`
	Body    string              `json:"body"`
}

type idempotencyRecord struct {
	Status    string          `json:"status"`
	Response  *CachedResponse `json:"response,omitempty"`
	ExpiresAt time.Time       `json:"expires_at"`
}

type idempotencyStore interface {
	get(ctx context.Context, key string) (*idempotencyRecord, error)
	set(ctx context.Context, key string, record *idempotencyRecord, ttl time.Duration) error
	lock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	unlock(ctx context.Context, key string) error
	delete(ctx context.Context, key string) error
}

type redisStore struct {
	client *redis.Client
}

func newRedisStore(client *redis.Client) idempotencyStore {
	return &redisStore{
		client: client,
	}
}

func (s *redisStore) get(ctx context.Context, key string) (*idempotencyRecord, error) {
	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var record idempotencyRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}

	return &record, nil
}

func (s *redisStore) set(ctx context.Context, key string, record *idempotencyRecord, ttl time.Duration) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, key, data, ttl).Err()
}

func (s *redisStore) lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	lockKey := fmt.Sprintf("%s:lock", key)
	return s.client.SetNX(ctx, lockKey, "1", ttl).Result()
}

func (s *redisStore) unlock(ctx context.Context, key string) error {
	lockKey := fmt.Sprintf("%s:lock", key)
	return s.client.Del(ctx, lockKey).Err()
}

func (s *redisStore) delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

type responseWriter struct {
	gin.ResponseWriter
	status  int
	headers http.Header
	body    *bytes.Buffer
}

func newResponseWriter(w gin.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		status:         http.StatusOK,
		headers:        make(http.Header),
		body:           bytes.NewBuffer(nil),
	}
}

func (w *responseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *responseWriter) Header() http.Header {
	return w.headers
}

func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

type IdempotencyMiddleware struct {
	config IdempotencyConfig
	store  idempotencyStore
	mu     sync.RWMutex
}

func NewIdempotencyMiddleware(config IdempotencyConfig) *IdempotencyMiddleware {
	if config.LockTimeout == 0 {
		config.LockTimeout = DefaultLockTimeout
	}
	if config.CacheTTL == 0 {
		config.CacheTTL = DefaultCacheTTL
	}
	if config.WaitTimeout == 0 {
		config.WaitTimeout = DefaultWaitTimeout
	}
	if config.WaitPoll == 0 {
		config.WaitPoll = DefaultWaitPoll
	}
	if config.Mode == "" {
		config.Mode = IdempotencyModeWait
	}

	var store idempotencyStore
	if config.RedisClient != nil {
		store = newRedisStore(config.RedisClient)
	}

	return &IdempotencyMiddleware{
		config: config,
		store:  store,
	}
}

func (m *IdempotencyMiddleware) Handler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if m.store == nil {
			ctx.Next()
			return
		}

		key := ctx.GetHeader(IdempotencyKeyHeader)
		if key == "" {
			ctx.Next()
			return
		}

		cacheKey := m.buildCacheKey(ctx, key)

		record, err := m.store.get(ctx, cacheKey)
		if err == nil && record != nil {
			if record.Response != nil {
				m.sendCachedResponse(ctx, record.Response)
				ctx.Abort()
				return
			}
			if record.Status == "processing" {
				if m.config.Mode == IdempotencyModeFailFast {
					ctx.JSON(http.StatusConflict, gin.H{
						"error":   "request_in_progress",
						"message": "A request with this Idempotency-Key is already being processed",
					})
					ctx.Abort()
					return
				} else if m.config.Mode == IdempotencyModeWait {
					record, err = m.waitForCompletion(ctx, cacheKey)
					if err != nil {
						ctx.Next()
						return
					}
					if record != nil && record.Response != nil {
						m.sendCachedResponse(ctx, record.Response)
						ctx.Abort()
						return
					}
				}
			}
		}

		locked, err := m.store.lock(ctx, cacheKey, m.config.LockTimeout)
		if err != nil {
			ctx.Next()
			return
		}

		if !locked {
			if m.config.Mode == IdempotencyModeFailFast {
				ctx.JSON(http.StatusConflict, gin.H{
					"error":   "request_in_progress",
					"message": "A request with this Idempotency-Key is already being processed",
				})
				ctx.Abort()
				return
			} else {
				record, err = m.waitForCompletion(ctx, cacheKey)
				if err != nil {
					ctx.Next()
					return
				}
				if record != nil && record.Response != nil {
					m.sendCachedResponse(ctx, record.Response)
					ctx.Abort()
					return
				}
				ctx.Next()
				return
			}
		}

		defer m.store.unlock(ctx, cacheKey)

		processingRecord := &idempotencyRecord{
			Status:    "processing",
			ExpiresAt: time.Now().Add(m.config.LockTimeout),
		}
		m.store.set(ctx, cacheKey, processingRecord, m.config.LockTimeout)

		originalWriter := ctx.Writer
		rw := newResponseWriter(originalWriter)
		ctx.Writer = rw

		shouldCache := true

		defer func() {
			if r := recover(); r != nil {
				shouldCache = false
				m.store.delete(ctx, cacheKey)
				panic(r)
			}
		}()

		ctx.Next()

		if ctx.IsAborted() {
			shouldCache = false
		}

		if !m.config.CacheErrors && rw.status >= 400 {
			shouldCache = false
		}

		if shouldCache {
			allHeaders := make(http.Header)
			copyHeaders(allHeaders, originalWriter.Header())
			copyHeaders(allHeaders, rw.headers)

			cachedResp := &CachedResponse{
				Status:  rw.status,
				Headers: allHeaders,
				Body:    rw.body.String(),
			}

			completedRecord := &idempotencyRecord{
				Status:    "completed",
				Response:  cachedResp,
				ExpiresAt: time.Now().Add(m.config.CacheTTL),
			}

			m.store.set(ctx, cacheKey, completedRecord, m.config.CacheTTL)
		} else {
			m.store.delete(ctx, cacheKey)
		}
	}
}

func (m *IdempotencyMiddleware) buildCacheKey(ctx *gin.Context, idempotencyKey string) string {
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%s:%s:%s", ctx.Request.Method, ctx.FullPath(), idempotencyKey)))

	if ctx.Request.Body != nil {
		bodyBytes, _ := io.ReadAll(ctx.Request.Body)
		ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		if len(bodyBytes) > 0 {
			h.Write(bodyBytes)
		}
	}

	return fmt.Sprintf("idempotency:%s", hex.EncodeToString(h.Sum(nil)))
}

func (m *IdempotencyMiddleware) waitForCompletion(ctx context.Context, key string) (*idempotencyRecord, error) {
	deadline := time.Now().Add(m.config.WaitTimeout)

	for time.Now().Before(deadline) {
		record, err := m.store.get(ctx, key)
		if err == nil && record != nil && record.Response != nil {
			return record, nil
		}
		if err == nil && record != nil && record.Status == "completed" {
			return record, nil
		}
		if err != nil {
			break
		}
		time.Sleep(m.config.WaitPoll)
	}

	return nil, fmt.Errorf("timeout waiting for request completion")
}

func (m *IdempotencyMiddleware) sendCachedResponse(ctx *gin.Context, cached *CachedResponse) {
	for key, values := range cached.Headers {
		for _, value := range values {
			ctx.Writer.Header().Add(key, value)
		}
	}

	ctx.Writer.WriteHeader(cached.Status)
	ctx.Writer.Write([]byte(cached.Body))
}

type IdempotencyRootMiddleware struct {
	middleware *IdempotencyMiddleware
}

func NewIdempotency(config IdempotencyConfig) RootMiddleware {
	return &IdempotencyRootMiddleware{
		middleware: NewIdempotencyMiddleware(config),
	}
}

func (m *IdempotencyRootMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.middleware.Handler())
}

func (m *IdempotencyRootMiddleware) Handler(ctx *gin.Context) {
	m.middleware.Handler()(ctx)
}
