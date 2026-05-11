package network

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type bootstrapStage int

const (
	stageCreated bootstrapStage = iota
	stageInitBootstrapped
	stageUserMiddlewaresBootstrapped
	stageControllersBootstrapped
	stageStarted
)

type bootstrapStep func(*gin.Engine)

type bootstrapPipeline struct {
	steps    []bootstrapStep
	executed []bootstrapStep
}

func newBootstrapPipeline() *bootstrapPipeline {
	return &bootstrapPipeline{
		steps:    make([]bootstrapStep, 0),
		executed: make([]bootstrapStep, 0),
	}
}

func (p *bootstrapPipeline) AddStep(step bootstrapStep) {
	p.steps = append(p.steps, step)
}

func (p *bootstrapPipeline) AddSteps(steps ...bootstrapStep) {
	p.steps = append(p.steps, steps...)
}

func (p *bootstrapPipeline) Execute(engine *gin.Engine) {
	for _, step := range p.steps {
		step(engine)
		p.executed = append(p.executed, step)
	}
	p.steps = p.steps[:0]
}

func defaultInitBootstrapSteps() []bootstrapStep {
	return []bootstrapStep{
		func(engine *gin.Engine) {
			NewRequestID().Attach(engine)
		},
	}
}

func defaultNotFoundBootstrapSteps() []bootstrapStep {
	return []bootstrapStep{
		func(engine *gin.Engine) {
			engine.NoRoute(func(ctx *gin.Context) {
				SendNotFoundError(ctx, "url not found", nil)
			})
		},
	}
}

type router struct {
	engine               *gin.Engine
	stage                bootstrapStage
	initPipeline         *bootstrapPipeline
	userMiddlewarePipeline *bootstrapPipeline
	controllerPipeline   *bootstrapPipeline
	finalPipeline        *bootstrapPipeline
}

func NewRouter(mode string) Router {
	gin.SetMode(mode)
	eng := gin.Default()
	
	r := &router{
		engine:               eng,
		stage:                stageCreated,
		initPipeline:         newBootstrapPipeline(),
		userMiddlewarePipeline: newBootstrapPipeline(),
		controllerPipeline:   newBootstrapPipeline(),
		finalPipeline:        newBootstrapPipeline(),
	}
	
	r.initPipeline.AddSteps(defaultInitBootstrapSteps()...)
	r.initPipeline.Execute(r.engine)
	r.stage = stageInitBootstrapped
	
	return r
}

func (r *router) GetEngine() *gin.Engine {
	return r.engine
}

func (r *router) LoadRootMiddlewares(middlewares []RootMiddleware) {
	for _, m := range middlewares {
		r.userMiddlewarePipeline.AddStep(m.Attach)
	}
	r.userMiddlewarePipeline.Execute(r.engine)
	r.stage = stageUserMiddlewaresBootstrapped
}

func (r *router) LoadControllers(controllers []Controller) {
	for _, c := range controllers {
		controller := c
		r.controllerPipeline.AddStep(func(engine *gin.Engine) {
			g := engine.Group(controller.Path())
			controller.MountRoutes(g)
		})
	}
	r.controllerPipeline.Execute(r.engine)
	
	r.finalPipeline.AddSteps(defaultNotFoundBootstrapSteps()...)
	r.finalPipeline.Execute(r.engine)
	
	r.stage = stageControllersBootstrapped
}

func (r *router) Start(ip string, port uint16) {
	address := fmt.Sprintf("%s:%d", ip, port)
	r.stage = stageStarted
	r.engine.Run(address)
}

func (r *router) RegisterValidationParsers(tagNameFunc validator.TagNameFunc) {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(tagNameFunc)
	}
}
