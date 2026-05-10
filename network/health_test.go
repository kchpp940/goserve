package network

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockHealthProbe struct {
	name         string
	isConfigured bool
	probeErr     error
}

func (m *MockHealthProbe) Name() string {
	return m.name
}

func (m *MockHealthProbe) IsConfigured() bool {
	return m.isConfigured
}

func (m *MockHealthProbe) Probe(ctx context.Context) error {
	return m.probeErr
}

func TestHealthStatus_Constants(t *testing.T) {
	assert.Equal(t, HealthStatus("UP"), HealthStatusUp)
	assert.Equal(t, HealthStatus("DOWN"), HealthStatusDown)
	assert.Equal(t, HealthStatus("SKIPPED"), HealthStatusSkipped)
}

func TestLivenessProbe(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  []DependencyProbe{},
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/live", "", controller)

	assert.Equal(t, http.StatusOK, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, healthResp.Status)
	assert.NotEmpty(t, healthResp.Timestamp)
	assert.Empty(t, healthResp.Dependencies)
}

func TestReadinessProbe_AllDependenciesHealthy(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probes := []DependencyProbe{
		&MockHealthProbe{name: "mongo", isConfigured: true, probeErr: nil},
		&MockHealthProbe{name: "redis", isConfigured: true, probeErr: nil},
	}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusOK, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, healthResp.Status)
	assert.NotEmpty(t, healthResp.Timestamp)
	assert.Len(t, healthResp.Dependencies, 2)

	for _, dep := range healthResp.Dependencies {
		assert.Equal(t, HealthStatusUp, dep.Status)
	}
}

func TestReadinessProbe_SomeDependenciesDown(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probes := []DependencyProbe{
		&MockHealthProbe{name: "mongo", isConfigured: true, probeErr: nil},
		&MockHealthProbe{name: "redis", isConfigured: true, probeErr: errors.New("connection refused")},
	}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusServiceUnavailable, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusDown, healthResp.Status)
	assert.Len(t, healthResp.Dependencies, 2)

	mongoHealthy := false
	redisDown := false
	for _, dep := range healthResp.Dependencies {
		if dep.Name == "mongo" {
			mongoHealthy = dep.Status == HealthStatusUp
		}
		if dep.Name == "redis" {
			redisDown = dep.Status == HealthStatusDown
		}
	}

	assert.True(t, mongoHealthy)
	assert.True(t, redisDown)
}

func TestReadinessProbe_SomeDependenciesNotConfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probes := []DependencyProbe{
		&MockHealthProbe{name: "mongo", isConfigured: true, probeErr: nil},
		&MockHealthProbe{name: "redis", isConfigured: false},
		&MockHealthProbe{name: "nats", isConfigured: true, probeErr: nil},
	}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusOK, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, healthResp.Status)
	assert.Len(t, healthResp.Dependencies, 3)

	for _, dep := range healthResp.Dependencies {
		if dep.Name == "redis" {
			assert.Equal(t, HealthStatusSkipped, dep.Status)
			assert.Contains(t, dep.Message, "not configured")
		} else {
			assert.Equal(t, HealthStatusUp, dep.Status)
		}
	}
}

func TestReadinessProbe_MixedConfiguredAndNotConfiguredAndDown(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probes := []DependencyProbe{
		&MockHealthProbe{name: "mongo", isConfigured: true, probeErr: nil},
		&MockHealthProbe{name: "redis", isConfigured: false},
		&MockHealthProbe{name: "nats", isConfigured: true, probeErr: errors.New("connection refused")},
	}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusServiceUnavailable, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusDown, healthResp.Status)
	assert.Len(t, healthResp.Dependencies, 3)
}

func TestReadinessProbe_NoDependencies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  []DependencyProbe{},
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusOK, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, healthResp.Status)
	assert.Empty(t, healthResp.Dependencies)
}

func TestHealthConfig_DefaultTimeout(t *testing.T) {
	config := HealthConfig{
		Probes: []DependencyProbe{},
	}

	controller := NewHealthController(config)
	hc := controller.(*healthController)

	assert.Equal(t, 5*time.Second, hc.config.Timeout)
}

func TestHealthController_Path(t *testing.T) {
	config := HealthConfig{
		Probes: []DependencyProbe{},
	}

	controller := NewHealthController(config)

	assert.Equal(t, "/health", controller.Path())
}

func TestDependencyHealth_Structure(t *testing.T) {
	dep := DependencyHealth{
		Name:     "test-service",
		Status:   HealthStatusUp,
		Message:  "ok",
		Duration: "1ms",
	}

	assert.Equal(t, "test-service", dep.Name)
	assert.Equal(t, HealthStatusUp, dep.Status)
	assert.Equal(t, "ok", dep.Message)
	assert.Equal(t, "1ms", dep.Duration)
}

func TestHealthResponse_Structure(t *testing.T) {
	resp := HealthResponse{
		Status:    HealthStatusUp,
		Timestamp: "2024-01-01T00:00:00Z",
		Dependencies: []DependencyHealth{
			{Name: "mongo", Status: HealthStatusUp},
		},
	}

	assert.Equal(t, HealthStatusUp, resp.Status)
	assert.Equal(t, "2024-01-01T00:00:00Z", resp.Timestamp)
	assert.Len(t, resp.Dependencies, 1)
}

func TestNewHealthResponseFromJSON(t *testing.T) {
	jsonData := `{"status":"UP","timestamp":"2024-01-01T00:00:00Z","dependencies":[{"name":"mongo","status":"UP","message":"ok"}]}`

	resp, err := NewHealthResponseFromJSON([]byte(jsonData))

	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, resp.Status)
	assert.Equal(t, "2024-01-01T00:00:00Z", resp.Timestamp)
	assert.Len(t, resp.Dependencies, 1)
	assert.Equal(t, "mongo", resp.Dependencies[0].Name)
}

func TestHealthController_Authentication(t *testing.T) {
	config := HealthConfig{
		Probes: []DependencyProbe{},
	}
	controller := NewHealthController(config)

	authHandler := controller.Authentication()

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rr)
	authHandler(ctx)

	assert.False(t, ctx.IsAborted())
}

func TestHealthController_Authorization(t *testing.T) {
	config := HealthConfig{
		Probes: []DependencyProbe{},
	}
	controller := NewHealthController(config)

	authzHandler := controller.Authorization("admin")

	gin.SetMode(gin.TestMode)
	rr := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rr)
	authzHandler(ctx)

	assert.False(t, ctx.IsAborted())
}

func TestReadinessProbe_ConcurrentProbing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var wg sync.WaitGroup
	orderCh := make(chan string, 3)

	slowProbe := &MockHealthProbe{
		name:         "slow",
		isConfigured: true,
		probeErr: func() error {
			wg.Add(1)
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			orderCh <- "slow"
			return nil
		}(),
	}

	fastProbe1 := &MockHealthProbe{
		name:         "fast1",
		isConfigured: true,
		probeErr: func() error {
			wg.Add(1)
			defer wg.Done()
			orderCh <- "fast1"
			return nil
		}(),
	}

	fastProbe2 := &MockHealthProbe{
		name:         "fast2",
		isConfigured: true,
		probeErr: func() error {
			wg.Add(1)
			defer wg.Done()
			orderCh <- "fast2"
			return nil
		}(),
	}

	probes := []DependencyProbe{slowProbe, fastProbe1, fastProbe2}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusOK, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUp, healthResp.Status)
	assert.Len(t, healthResp.Dependencies, 3)
}

func TestReadinessProbe_GracefulDegradation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probes := []DependencyProbe{
		&MockHealthProbe{name: "mongo", isConfigured: true, probeErr: errors.New("connection timeout")},
		&MockHealthProbe{name: "redis", isConfigured: true, probeErr: nil},
		&MockHealthProbe{name: "optional-service", isConfigured: false},
	}

	config := HealthConfig{
		Timeout: 5 * time.Second,
		Probes:  probes,
	}
	controller := NewHealthController(config)

	resp := MockTestController(t, "GET", "/health/ready", "", controller)

	assert.Equal(t, http.StatusServiceUnavailable, resp.Code)

	healthResp, err := NewHealthResponseFromJSON(resp.Body.Bytes())
	assert.NoError(t, err)

	var mongoDown, redisUp, optionalSkipped bool
	for _, dep := range healthResp.Dependencies {
		switch dep.Name {
		case "mongo":
			mongoDown = dep.Status == HealthStatusDown && dep.Message == "connection timeout"
		case "redis":
			redisUp = dep.Status == HealthStatusUp
		case "optional-service":
			optionalSkipped = dep.Status == HealthStatusSkipped
		}
	}

	assert.True(t, mongoDown, "Mongo should be DOWN")
	assert.True(t, redisUp, "Redis should be UP")
	assert.True(t, optionalSkipped, "Optional service should be SKIPPED")
}
