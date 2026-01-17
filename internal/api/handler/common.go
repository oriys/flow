package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/cyo/flow/internal/action"
	"github.com/cyo/flow/internal/engine"
)

// Health handles health check requests
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

// Ready handles readiness check requests
func Ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

// ActionHandler handles action-related requests
type ActionHandler struct {
	executor *engine.Executor
}

// NewActionHandler creates a new action handler
func NewActionHandler(executor *engine.Executor) *ActionHandler {
	return &ActionHandler{executor: executor}
}

// List lists available actions
func (h *ActionHandler) List(c *gin.Context) {
	registry := action.NewRegistry()
	actions := registry.List()

	c.JSON(http.StatusOK, gin.H{
		"actions": actions,
	})
}
