package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/storage"
)

// ExecutionHandler handles execution-related requests
type ExecutionHandler struct {
	store storage.ExecutionStore
}

// NewExecutionHandler creates a new execution handler
func NewExecutionHandler(store storage.ExecutionStore) *ExecutionHandler {
	return &ExecutionHandler{store: store}
}

// List lists executions
func (h *ExecutionHandler) List(c *gin.Context) {
	var query ListExecutionsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filter := storage.ExecutionFilter{
		WorkflowID: query.WorkflowID,
		Status:     domain.ExecutionStatus(query.Status),
		Offset:     (query.Page - 1) * query.Size,
		Limit:      query.Size,
	}

	executions, total, err := h.store.ListExecutions(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  executions,
		"total": total,
		"page":  query.Page,
		"size":  query.Size,
	})
}

// Get gets an execution by ID
func (h *ExecutionHandler) Get(c *gin.Context) {
	id := c.Param("id")

	execution, err := h.store.GetExecution(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrExecutionNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, execution)
}

type ListExecutionsQuery struct {
	WorkflowID string `form:"workflow_id"`
	Status     string `form:"status"`
	Page       int    `form:"page,default=1"`
	Size       int    `form:"size,default=20"`
}
