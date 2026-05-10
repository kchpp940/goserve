package network

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthStatus string

const (
	HealthStatusUp      HealthStatus = "UP"
	HealthStatusDown    HealthStatus = "DOWN"
	HealthStatusSkipped HealthStatus = "SKIPPED"
)

type DependencyHealth struct {
	Name     string       `json:"name"`
	Status   HealthStatus `json:"status"`
	Message  string       `json:"message,omitempty"`
	Duration string       `json:"duration,omitempty"`
}

type HealthResponse struct {
	Status       HealthStatus       `json:"status"`
	Timestamp    string             `json:"timestamp"`
	Dependencies []DependencyHealth `json:"dependencies,omitempty"`
}

type DependencyProbe interface {
	Name() string
	Probe(ctx context.Context) error
	IsConfigured() bool
}

type HealthConfig struct {
	Timeout    time.Duration
	Probes     []DependencyProbe
}

type healthController struct {
	controller
	config HealthConfig
}

func NewHealthController(
	config HealthConfig,
) Controller {
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}

	return &healthController{
		controller: controller{
			basePath: "/health",
		},
		config: config,
	}
}

func (c *healthController) Path() string {
	return c.basePath
}

func (c *healthController) MountRoutes(group *gin.RouterGroup) {
	group.GET("/live", c.liveness)
	group.GET("/ready", c.readiness)
}

func (c *healthController) liveness(ctx *gin.Context) {
	response := HealthResponse{
		Status:    HealthStatusUp,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *healthController) readiness(ctx *gin.Context) {
	probeCtx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	var wg sync.WaitGroup
	results := make([]DependencyHealth, len(c.config.Probes))
	status := HealthStatusUp

	for i, probe := range c.config.Probes {
		wg.Add(1)
		go func(index int, p DependencyProbe) {
			defer wg.Done()

			if !p.IsConfigured() {
				results[index] = DependencyHealth{
					Name:    p.Name(),
					Status:  HealthStatusSkipped,
					Message: "not configured",
				}
				return
			}

			start := time.Now()
			err := p.Probe(probeCtx)
			duration := time.Since(start)

			result := DependencyHealth{
				Name:     p.Name(),
				Duration: duration.String(),
			}

			if err != nil {
				result.Status = HealthStatusDown
				result.Message = err.Error()
			} else {
				result.Status = HealthStatusUp
				result.Message = "ok"
			}

			results[index] = result
		}(i, probe)
	}

	wg.Wait()

	for _, result := range results {
		if result.Status == HealthStatusDown {
			status = HealthStatusDown
			break
		}
	}

	response := HealthResponse{
		Status:       status,
		Timestamp:    time.Now().Format(time.RFC3339),
		Dependencies: results,
	}

	httpStatus := http.StatusOK
	if status == HealthStatusDown {
		httpStatus = http.StatusServiceUnavailable
	}

	ctx.JSON(httpStatus, response)
}

func (c *healthController) Authentication() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
	}
}

func (c *healthController) Authorization(role string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
	}
}

func NewHealthResponseFromJSON(data []byte) (HealthResponse, error) {
	var resp HealthResponse
	err := json.Unmarshal(data, &resp)
	return resp, err
}
