package api

import (
	"github.com/gin-gonic/gin"

	"github.com/cyo/flow/internal/api/handler"
	"github.com/cyo/flow/internal/api/middleware"
	"github.com/cyo/flow/internal/engine"
	"github.com/cyo/flow/internal/storage"
	"github.com/cyo/flow/internal/trigger"
)

// Router sets up the API routes
type Router struct {
	engine         *gin.Engine
	workflowStore  storage.WorkflowStore
	executionStore storage.ExecutionStore
	executor       *engine.Executor
	triggerManager *trigger.Manager
}

// NewRouter creates a new router
func NewRouter(
	workflowStore storage.WorkflowStore,
	executionStore storage.ExecutionStore,
	executor *engine.Executor,
	triggerManager *trigger.Manager,
) *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	// Disable automatic redirects for SPA support
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false

	r := &Router{
		engine:         engine,
		workflowStore:  workflowStore,
		executionStore: executionStore,
		executor:       executor,
		triggerManager: triggerManager,
	}
	r.setupRoutes()
	return r
}

// setupRoutes sets up all routes
func (r *Router) setupRoutes() {
	// Middleware
	r.engine.Use(middleware.Logger())
	r.engine.Use(middleware.Recovery())
	r.engine.Use(middleware.CORS())

	// Health check
	r.engine.GET("/health", handler.Health)
	r.engine.GET("/ready", handler.Ready)

	// API v1
	v1 := r.engine.Group("/api/v1")
	{
		// Workflows
		workflowHandler := handler.NewWorkflowHandler(r.workflowStore, r.executor, r.triggerManager)
		workflows := v1.Group("/workflows")
		{
			workflows.GET("", workflowHandler.List)
			workflows.POST("", workflowHandler.Create)
			workflows.GET("/:id", workflowHandler.Get)
			workflows.PUT("/:id", workflowHandler.Update)
			workflows.DELETE("/:id", workflowHandler.Delete)
			workflows.POST("/:id/activate", workflowHandler.Activate)
			workflows.POST("/:id/deactivate", workflowHandler.Deactivate)
			workflows.POST("/:id/test", workflowHandler.Test)
			workflows.GET("/:id/export", workflowHandler.Export)
		}
		v1.POST("/workflows/import", workflowHandler.Import)

		// Executions
		executionHandler := handler.NewExecutionHandler(r.executionStore)
		executions := v1.Group("/executions")
		{
			executions.GET("", executionHandler.List)
			executions.GET("/:id", executionHandler.Get)
		}

		// Webhook endpoint
		webhookHandler := handler.NewWebhookHandler(r.triggerManager)
		v1.Any("/webhook/*path", webhookHandler.Handle)

		// Events
		eventHandler := handler.NewEventHandler(r.triggerManager)
		v1.POST("/events", eventHandler.Publish)

		// Actions
		actionHandler := handler.NewActionHandler(r.executor)
		v1.GET("/actions", actionHandler.List)
	}
}

// Handler returns the HTTP handler
func (r *Router) Handler() *gin.Engine {
	return r.engine
}
