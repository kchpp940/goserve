package middleware

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/afteracademy/goserve/v2/network"
	"github.com/gin-gonic/gin"
)

const (
	IdempotencyKeyHeader = "Idempotency-Key"
)

type IdempotencyConfig struct {
	Store              IdempotencyStore
	TTL                time.Duration
	KeyHeader          string
	IncludeMethod      bool
	IncludePath        bool
	IncludeUserKey     bool
	UserKeyFunc        func(*gin.Context) string
	OnDuplicateReturn  bool
	ConflictStatusCode int
	ConflictMessage    string
	LockTimeout        time.Duration
}

type IdempotencyStatus string

const (
	StatusProcessing IdempotencyStatus = "processing"
	StatusCompleted  IdempotencyStatus = "completed"
)

type IdempotencyStore interface {
	Get(key string) (*IdempotencyRecord, error)
	Set(key string, record *IdempotencyRecord, ttl time.Duration) error
	TryAcquire(key string, ttl time.Duration) (bool, error)
	Release(key string) error
	Delete(key string) error
}

type IdempotencyRecord struct {
	Status     IdempotencyStatus `json:"status"`
	StatusCode int               `json:"status_code"`
	Headers    http.Header       `json:"headers"`
	Body       []byte            `json:"body"`
}

type idempotencyMiddleware struct {
	config *IdempotencyConfig
}

func DefaultIdempotencyConfig(store IdempotencyStore) *IdempotencyConfig {
	return &IdempotencyConfig{
		Store:              store,
		TTL:                24 * time.Hour,
		KeyHeader:          IdempotencyKeyHeader,
		IncludeMethod:      true,
		IncludePath:        true,
		IncludeUserKey:     false,
		OnDuplicateReturn:  true,
		ConflictStatusCode: http.StatusConflict,
		ConflictMessage:    "duplicate request detected",
		LockTimeout:        10 * time.Second,
	}
}

func NewIdempotency(config *IdempotencyConfig) network.RootMiddleware {
	if config == nil {
		panic("idempotency config is required")
	}
	if config.Store == nil {
		panic("idempotency store is required")
	}
	if config.KeyHeader == "" {
		config.KeyHeader = IdempotencyKeyHeader
	}
	if config.TTL <= 0 {
		config.TTL = 24 * time.Hour
	}
	if config.ConflictStatusCode <= 0 {
		config.ConflictStatusCode = http.StatusConflict
	}
	if config.ConflictMessage == "" {
		config.ConflictMessage = "duplicate request detected"
	}
	if config.LockTimeout <= 0 {
		config.LockTimeout = 10 * time.Second
	}

	return &idempotencyMiddleware{
		config: config,
	}
}

func (m *idempotencyMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *idempotencyMiddleware) Handler(ctx *gin.Context) {
	idempotencyKey := ctx.GetHeader(m.config.KeyHeader)
	if idempotencyKey == "" {
		ctx.Next()
		return
	}

	lockKey := m.generateLockKey(ctx, idempotencyKey)

	record, err := m.config.Store.Get(lockKey)
	if err == nil && record != nil {
		if record.Status == StatusCompleted {
			if m.config.OnDuplicateReturn {
				m.writeCachedResponse(ctx, record)
				return
			}
			m.sendConflict(ctx)
			return
		}

		if record.Status == StatusProcessing {
			if m.config.OnDuplicateReturn {
				m.waitForCompletion(ctx, lockKey)
				return
			}
			m.sendConflict(ctx)
			return
		}
	}

	processingRecord := &IdempotencyRecord{
		Status: StatusProcessing,
	}
	acquired, err := m.config.Store.TryAcquire(lockKey, m.config.LockTimeout)
	if err != nil {
		ctx.Next()
		return
	}
	if !acquired {
		if m.config.OnDuplicateReturn {
			m.waitForCompletion(ctx, lockKey)
			return
		}
		m.sendConflict(ctx)
		return
	}

	err = m.config.Store.Set(lockKey, processingRecord, m.config.LockTimeout)
	if err != nil {
		m.config.Store.Release(lockKey)
		ctx.Next()
		return
	}

	panicked := true
	defer func() {
		if panicked {
			m.config.Store.Delete(lockKey)
			m.config.Store.Release(lockKey)
		}
	}()

	originalWriter := ctx.Writer
	recorder := &captureResponseWriter{
		writer: originalWriter,
		header: make(http.Header),
		body:   &bytes.Buffer{},
	}
	ctx.Writer = recorder

	ctx.Next()

	completedRecord := &IdempotencyRecord{
		Status:     StatusCompleted,
		StatusCode: recorder.Status(),
		Headers:    recorder.header,
		Body:       recorder.body.Bytes(),
	}

	err = m.config.Store.Set(lockKey, completedRecord, m.config.TTL)
	if err != nil {
		m.config.Store.Delete(lockKey)
		m.config.Store.Release(lockKey)
		m.writeRecordToResponse(ctx, originalWriter, completedRecord)
		panicked = false
		return
	}

	m.config.Store.Release(lockKey)
	panicked = false

	m.writeRecordToResponse(ctx, originalWriter, completedRecord)
}

func (m *idempotencyMiddleware) writeRecordToResponse(ctx *gin.Context, writer gin.ResponseWriter, record *IdempotencyRecord) {
	ctx.Writer = writer
	for key, values := range record.Headers {
		for _, value := range values {
			writer.Header().Set(key, value)
		}
	}
	writer.WriteHeader(record.StatusCode)
	writer.Write(record.Body)
}

func (m *idempotencyMiddleware) generateLockKey(ctx *gin.Context, idempotencyKey string) string {
	var parts []string

	parts = append(parts, "idempotency")
	parts = append(parts, idempotencyKey)

	if m.config.IncludeMethod {
		parts = append(parts, ctx.Request.Method)
	}

	if m.config.IncludePath {
		parts = append(parts, ctx.Request.URL.Path)
	}

	if m.config.IncludeUserKey && m.config.UserKeyFunc != nil {
		userKey := m.config.UserKeyFunc(ctx)
		if userKey != "" {
			parts = append(parts, userKey)
		}
	}

	rawKey := strings.Join(parts, ":")
	hash := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(hash[:])
}

func (m *idempotencyMiddleware) writeCachedResponse(ctx *gin.Context, record *IdempotencyRecord) {
	for key, values := range record.Headers {
		for _, value := range values {
			ctx.Header(key, value)
		}
	}
	contentType := record.Headers.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	ctx.Data(record.StatusCode, contentType, record.Body)
	ctx.Abort()
}

func (m *idempotencyMiddleware) sendConflict(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(m.config.ConflictStatusCode, gin.H{
		"code":    network.ResCode("10001"),
		"status":  m.config.ConflictStatusCode,
		"message": m.config.ConflictMessage,
	})
}

func (m *idempotencyMiddleware) waitForCompletion(ctx *gin.Context, lockKey string) {
	timeout := time.After(m.config.LockTimeout)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			ctx.Next()
			return
		case <-ticker.C:
			record, err := m.config.Store.Get(lockKey)
			if err != nil {
				ctx.Next()
				return
			}
			if record == nil {
				ctx.Next()
				return
			}
			if record.Status == StatusCompleted {
				m.writeCachedResponse(ctx, record)
				return
			}
		}
	}
}

type captureResponseWriter struct {
	writer gin.ResponseWriter
	header http.Header
	body   *bytes.Buffer
	status int
}

func (r *captureResponseWriter) Header() http.Header {
	return r.header
}

func (r *captureResponseWriter) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
}

func (r *captureResponseWriter) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

func (r *captureResponseWriter) WriteString(s string) (int, error) {
	return r.body.WriteString(s)
}

func (r *captureResponseWriter) Status() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}

func (r *captureResponseWriter) CloseNotify() <-chan bool {
	if r.writer != nil {
		defer func() {
			recover()
		}()
		return r.writer.CloseNotify()
	}
	return nil
}

func (r *captureResponseWriter) Flush() {
	if r.writer != nil {
		if flusher, ok := r.writer.(http.Flusher); ok {
			flusher.Flush()
		}
	}
}

func (r *captureResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if r.writer != nil {
		if hijacker, ok := r.writer.(http.Hijacker); ok {
			return hijacker.Hijack()
		}
	}
	return nil, nil, errors.New("hijack not supported")
}

func (r *captureResponseWriter) Pusher() http.Pusher {
	if r.writer != nil {
		if pusher, ok := r.writer.(http.Pusher); ok {
			return pusher
		}
	}
	return nil
}

func (r *captureResponseWriter) Size() int {
	return r.body.Len()
}

func (r *captureResponseWriter) Written() bool {
	return r.body.Len() > 0 || r.status != 0
}

func (r *captureResponseWriter) WriteHeaderNow() {}

type RedisIdempotencyStore struct {
	client interface {
		SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Get(ctx context.Context, key string) (string, error)
		Del(ctx context.Context, keys ...string) redisIntCmd
		Exists(ctx context.Context, keys ...string) redisIntCmd
	}
	ctx context.Context
}

type redisIntCmd interface {
	Result() (int64, error)
}

func NewRedisIdempotencyStore(client interface{}, ctx context.Context) *RedisIdempotencyStore {
	return &RedisIdempotencyStore{
		client: client.(interface {
			SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
			Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
			Get(ctx context.Context, key string) (string, error)
			Del(ctx context.Context, keys ...string) redisIntCmd
			Exists(ctx context.Context, keys ...string) redisIntCmd
		}),
		ctx: ctx,
	}
}

func (s *RedisIdempotencyStore) Get(key string) (*IdempotencyRecord, error) {
	data, err := s.client.Get(s.ctx, key)
	if err != nil {
		return nil, err
	}

	var record IdempotencyRecord
	if err := json.Unmarshal([]byte(data), &record); err != nil {
		return nil, err
	}

	return &record, nil
}

func (s *RedisIdempotencyStore) Set(key string, record *IdempotencyRecord, ttl time.Duration) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return s.client.Set(s.ctx, key, string(data), ttl)
}

func (s *RedisIdempotencyStore) TryAcquire(key string, ttl time.Duration) (bool, error) {
	lockKey := key + ":lock"
	locked, err := s.client.SetNX(s.ctx, lockKey, "1", ttl)
	if err != nil {
		return false, err
	}
	return locked, nil
}

func (s *RedisIdempotencyStore) Release(key string) error {
	lockKey := key + ":lock"
	_, err := s.client.Del(s.ctx, lockKey).Result()
	return err
}

func (s *RedisIdempotencyStore) Delete(key string) error {
	_, err := s.client.Del(s.ctx, key).Result()
	return err
}

type MockIdempotencyStore struct {
	mu     sync.RWMutex
	data   map[string]*IdempotencyRecord
	locks  map[string]bool
	errors map[string]error
}

func NewMockIdempotencyStore() *MockIdempotencyStore {
	return &MockIdempotencyStore{
		data:   make(map[string]*IdempotencyRecord),
		locks:  make(map[string]bool),
		errors: make(map[string]error),
	}
}

func (m *MockIdempotencyStore) SetError(op string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errors[op] = err
}

func (m *MockIdempotencyStore) Get(key string) (*IdempotencyRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if err, ok := m.errors["Get"]; ok {
		return nil, err
	}
	if record, ok := m.data[key]; ok {
		clone := *record
		if record.Headers != nil {
			clone.Headers = make(http.Header)
			for k, v := range record.Headers {
				clone.Headers[k] = append([]string{}, v...)
			}
		}
		if record.Body != nil {
			clone.Body = append([]byte{}, record.Body...)
		}
		return &clone, nil
	}
	return nil, errors.New("key not found")
}

func (m *MockIdempotencyStore) Set(key string, record *IdempotencyRecord, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err, ok := m.errors["Set"]; ok {
		return err
	}

	clone := *record
	if record.Headers != nil {
		clone.Headers = make(http.Header)
		for k, v := range record.Headers {
			clone.Headers[k] = append([]string{}, v...)
		}
	}
	if record.Body != nil {
		clone.Body = append([]byte{}, record.Body...)
	}
	m.data[key] = &clone
	return nil
}

func (m *MockIdempotencyStore) TryAcquire(key string, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err, ok := m.errors["TryAcquire"]; ok {
		return false, err
	}

	lockKey := key + ":lock"
	if m.locks[lockKey] {
		return false, nil
	}
	m.locks[lockKey] = true
	return true, nil
}

func (m *MockIdempotencyStore) Release(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err, ok := m.errors["Release"]; ok {
		return err
	}

	lockKey := key + ":lock"
	delete(m.locks, lockKey)
	return nil
}

func (m *MockIdempotencyStore) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err, ok := m.errors["Delete"]; ok {
		return err
	}

	delete(m.data, key)
	return nil
}

func (m *MockIdempotencyStore) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[string]*IdempotencyRecord)
	m.locks = make(map[string]bool)
	m.errors = make(map[string]error)
}

func (m *MockIdempotencyStore) HasRecord(key string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.data[key]
	return ok
}

func (m *MockIdempotencyStore) GetRecordStatus(key string) IdempotencyStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if record, ok := m.data[key]; ok {
		return record.Status
	}
	return ""
}

func (m *MockIdempotencyStore) IsLocked(key string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	lockKey := key + ":lock"
	return m.locks[lockKey]
}
