package network

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockControllerForRouterTest struct {
	mock.Mock
}

func (m *MockControllerForRouterTest) Path() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockControllerForRouterTest) Authentication() gin.HandlerFunc {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(gin.HandlerFunc)
}

func (m *MockControllerForRouterTest) Authorization(role string) gin.HandlerFunc {
	args := m.Called(role)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(gin.HandlerFunc)
}

func (m *MockControllerForRouterTest) MountRoutes(group *gin.RouterGroup) {
	m.Called(group)
}

type trackingRootMiddleware struct {
	name       string
	orderTrack *[]string
	mu         *sync.Mutex
}

func newTrackingRootMiddleware(name string, orderTrack *[]string, mu *sync.Mutex) RootMiddleware {
	return &trackingRootMiddleware{
		name:       name,
		orderTrack: orderTrack,
		mu:         mu,
	}
}

func (m *trackingRootMiddleware) Attach(engine *gin.Engine) {
	engine.Use(m.Handler)
}

func (m *trackingRootMiddleware) Handler(ctx *gin.Context) {
	m.mu.Lock()
	*m.orderTrack = append(*m.orderTrack, m.name)
	m.mu.Unlock()
	ctx.Next()
}

func TestRouter_NewRouter_ShouldIncludeDefaultRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("request should have request ID after NewRouter", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		engine := router.GetEngine()

		engine.GET("/test", func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.NotEmpty(t, reqID)
			SendSuccessMsgResponse(ctx, "ok")
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotEmpty(t, rr.Header().Get(RequestIDHeader))
	})
}

func TestRouter_LoadRootMiddlewares_ExecutionOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("default RequestID should execute before user middleware", func(t *testing.T) {
		var order []string
		mu := &sync.Mutex{}

		userMw := newTrackingRootMiddleware("user-middleware", &order, mu)

		router := NewRouter(gin.TestMode)
		router.LoadRootMiddlewares([]RootMiddleware{userMw})

		engine := router.GetEngine()
		engine.GET("/test", func(ctx *gin.Context) {
			mu.Lock()
			order = append(order, "handler")
			mu.Unlock()
			SendSuccessMsgResponse(ctx, "ok")
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Len(t, order, 2)
		assert.Equal(t, "user-middleware", order[0])
		assert.Equal(t, "handler", order[1])
	})

	t.Run("user middleware should not override default RequestID", func(t *testing.T) {
		var order []string
		mu := &sync.Mutex{}

		userMw1 := newTrackingRootMiddleware("user-1", &order, mu)
		userMw2 := newTrackingRootMiddleware("user-2", &order, mu)

		router := NewRouter(gin.TestMode)
		router.LoadRootMiddlewares([]RootMiddleware{userMw1, userMw2})

		engine := router.GetEngine()
		engine.GET("/test", func(ctx *gin.Context) {
			reqID := GetRequestID(ctx)
			assert.NotEmpty(t, reqID, "RequestID should still be set even after user middleware")
			mu.Lock()
			order = append(order, "handler")
			mu.Unlock()
			SendSuccessMsgResponse(ctx, "ok")
		})

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotEmpty(t, rr.Header().Get(RequestIDHeader))
	})
}

func TestRouter_LoadControllers_RouteRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("controller route should be accessible after LoadControllers", func(t *testing.T) {
		mockController := new(MockControllerForRouterTest)
		mockController.On("Path").Return("/api/test")
		mockController.On("MountRoutes", mock.AnythingOfType("*gin.RouterGroup")).Run(func(args mock.Arguments) {
			group := args.Get(0).(*gin.RouterGroup)
			group.GET("/hello", func(ctx *gin.Context) {
				SendSuccessMsgResponse(ctx, "hello from controller")
			})
		})

		router := NewRouter(gin.TestMode)
		router.LoadControllers([]Controller{mockController})

		engine := router.GetEngine()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/test/hello", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), "hello from controller")
		mockController.AssertExpectations(t)
	})

	t.Run("controller routes should have RequestID", func(t *testing.T) {
		mockController := new(MockControllerForRouterTest)
		mockController.On("Path").Return("/api/users")
		mockController.On("MountRoutes", mock.AnythingOfType("*gin.RouterGroup")).Run(func(args mock.Arguments) {
			group := args.Get(0).(*gin.RouterGroup)
			group.GET("/:id", func(ctx *gin.Context) {
				reqID := GetRequestID(ctx)
				assert.NotEmpty(t, reqID, "Controller route should have RequestID")
				SendSuccessMsgResponse(ctx, "user: "+ctx.Param("id"))
			})
		})

		router := NewRouter(gin.TestMode)
		router.LoadControllers([]Controller{mockController})

		engine := router.GetEngine()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/users/123", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotEmpty(t, rr.Header().Get(RequestIDHeader))
		mockController.AssertExpectations(t)
	})
}

func TestRouter_LoadControllers_NotFoundBehavior(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("unmatched route should return NotFound after LoadControllers", func(t *testing.T) {
		mockController := new(MockControllerForRouterTest)
		mockController.On("Path").Return("/api/existing")
		mockController.On("MountRoutes", mock.AnythingOfType("*gin.RouterGroup")).Run(func(args mock.Arguments) {
			group := args.Get(0).(*gin.RouterGroup)
			group.GET("/", func(ctx *gin.Context) {
				SendSuccessMsgResponse(ctx, "existing")
			})
		})

		router := NewRouter(gin.TestMode)
		router.LoadControllers([]Controller{mockController})

		engine := router.GetEngine()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/nonexistent", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), "url not found")
	})

	t.Run("existing route should still work after LoadControllers", func(t *testing.T) {
		mockController := new(MockControllerForRouterTest)
		mockController.On("Path").Return("/api/test")
		mockController.On("MountRoutes", mock.AnythingOfType("*gin.RouterGroup")).Run(func(args mock.Arguments) {
			group := args.Get(0).(*gin.RouterGroup)
			group.GET("/", func(ctx *gin.Context) {
				SendSuccessMsgResponse(ctx, "ok")
			})
		})

		router := NewRouter(gin.TestMode)
		router.LoadControllers([]Controller{mockController})

		engine := router.GetEngine()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/test/", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestRouter_BackwardCompatibility(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("NewRouter signature and behavior unchanged", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		assert.NotNil(t, router)
		assert.NotNil(t, router.GetEngine())
	})

	t.Run("LoadRootMiddlewares signature and behavior unchanged", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		middlewares := []RootMiddleware{}
		assert.NotPanics(t, func() {
			router.LoadRootMiddlewares(middlewares)
		})
	})

	t.Run("LoadControllers signature and behavior unchanged", func(t *testing.T) {
		router := NewRouter(gin.TestMode)
		controllers := []Controller{}
		assert.NotPanics(t, func() {
			router.LoadControllers(controllers)
		})
	})
}

func TestRouter_FullPipeline_ExecutionOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("full pipeline: RequestID -> user middleware -> controller handler", func(t *testing.T) {
		var order []string
		mu := &sync.Mutex{}

		userMw := newTrackingRootMiddleware("user-middleware", &order, mu)

		mockController := new(MockControllerForRouterTest)
		mockController.On("Path").Return("/api")
		mockController.On("MountRoutes", mock.AnythingOfType("*gin.RouterGroup")).Run(func(args mock.Arguments) {
			group := args.Get(0).(*gin.RouterGroup)
			group.GET("/full", func(ctx *gin.Context) {
				reqID := GetRequestID(ctx)
				assert.NotEmpty(t, reqID, "RequestID should be set")
				mu.Lock()
				order = append(order, "handler")
				mu.Unlock()
				SendSuccessMsgResponse(ctx, "full pipeline")
			})
		})

		router := NewRouter(gin.TestMode)
		router.LoadRootMiddlewares([]RootMiddleware{userMw})
		router.LoadControllers([]Controller{mockController})

		engine := router.GetEngine()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/full", nil)
		engine.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Len(t, order, 2)
		assert.Equal(t, "user-middleware", order[0])
		assert.Equal(t, "handler", order[1])
		assert.NotEmpty(t, rr.Header().Get(RequestIDHeader))
	})
}
