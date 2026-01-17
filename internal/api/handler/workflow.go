package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/engine"
	"github.com/cyo/flow/internal/storage"
	"github.com/cyo/flow/internal/trigger"
)

// WorkflowHandler handles workflow-related requests
type WorkflowHandler struct {
	store          storage.WorkflowStore
	executor       *engine.Executor
	triggerManager *trigger.Manager
}

// NewWorkflowHandler creates a new workflow handler
func NewWorkflowHandler(store storage.WorkflowStore, executor *engine.Executor, triggerManager *trigger.Manager) *WorkflowHandler {
	return &WorkflowHandler{
		store:          store,
		executor:       executor,
		triggerManager: triggerManager,
	}
}

// List lists all workflows
func (h *WorkflowHandler) List(c *gin.Context) {
	var query ListWorkflowsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filter := storage.WorkflowFilter{
		Status: domain.WorkflowStatus(query.Status),
		Offset: (query.Page - 1) * query.Size,
		Limit:  query.Size,
	}

	workflows, total, err := h.store.ListWorkflows(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  workflows,
		"total": total,
		"page":  query.Page,
		"size":  query.Size,
	})
}

// Create creates a new workflow
func (h *WorkflowHandler) Create(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow := &domain.Workflow{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Version:     1,
		Status:      domain.WorkflowStatusDraft,
		Trigger:     req.Trigger,
		Conditions:  req.Conditions,
		Actions:     req.Actions,
		Tags:        req.Tags,
		Metadata:    req.Metadata,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if workflow.ID == "" {
		workflow.ID = uuid.New().String()
	}

	// Validate workflow
	if err := h.executor.Validate(workflow); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.store.CreateWorkflow(c.Request.Context(), workflow); err != nil {
		if err == domain.ErrWorkflowAlreadyExists {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, workflow)
}

// Get gets a workflow by ID
func (h *WorkflowHandler) Get(c *gin.Context) {
	id := c.Param("id")

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workflow)
}

// Update updates a workflow
func (h *WorkflowHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if req.Name != "" {
		workflow.Name = req.Name
	}
	if req.Description != "" {
		workflow.Description = req.Description
	}
	if req.Trigger.Type != "" {
		workflow.Trigger = req.Trigger
	}
	if len(req.Conditions) > 0 {
		workflow.Conditions = req.Conditions
	}
	if len(req.Actions) > 0 {
		workflow.Actions = req.Actions
	}
	if len(req.Tags) > 0 {
		workflow.Tags = req.Tags
	}
	if len(req.Metadata) > 0 {
		workflow.Metadata = req.Metadata
	}

	// Validate workflow
	if err := h.executor.Validate(workflow); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.store.UpdateWorkflow(c.Request.Context(), workflow); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Reload trigger
	h.triggerManager.Reload(c.Request.Context(), workflow)

	c.JSON(http.StatusOK, workflow)
}

// Delete deletes a workflow
func (h *WorkflowHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	// Unregister trigger first
	h.triggerManager.Unregister(c.Request.Context(), id)

	if err := h.store.DeleteWorkflow(c.Request.Context(), id); err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow deleted"})
}

// Activate activates a workflow
func (h *WorkflowHandler) Activate(c *gin.Context) {
	id := c.Param("id")

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	workflow.Status = domain.WorkflowStatusActive

	if err := h.store.UpdateWorkflow(c.Request.Context(), workflow); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Register trigger
	h.triggerManager.Register(c.Request.Context(), workflow)

	c.JSON(http.StatusOK, workflow)
}

// Deactivate deactivates a workflow
func (h *WorkflowHandler) Deactivate(c *gin.Context) {
	id := c.Param("id")

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	workflow.Status = domain.WorkflowStatusInactive

	if err := h.store.UpdateWorkflow(c.Request.Context(), workflow); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Unregister trigger
	h.triggerManager.Unregister(c.Request.Context(), workflow.ID)

	c.JSON(http.StatusOK, workflow)
}

// Test performs a dry run of the workflow
func (h *WorkflowHandler) Test(c *gin.Context) {
	id := c.Param("id")

	var input map[string]any
	if err := c.ShouldBindJSON(&input); err != nil {
		// Allow empty body
		input = make(map[string]any)
	}

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result, err := h.executor.DryRun(c.Request.Context(), workflow, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Export exports a workflow
func (h *WorkflowHandler) Export(c *gin.Context) {
	id := c.Param("id")

	workflow, err := h.store.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrWorkflowNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workflow)
}

// Import imports a workflow
func (h *WorkflowHandler) Import(c *gin.Context) {
	var workflow domain.Workflow
	if err := c.ShouldBindJSON(&workflow); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if workflow.ID == "" {
		workflow.ID = uuid.New().String()
	}

	// Validate workflow
	if err := h.executor.Validate(&workflow); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow.CreatedAt = time.Now()
	workflow.UpdatedAt = time.Now()
	workflow.Version = 1

	if err := h.store.CreateWorkflow(c.Request.Context(), &workflow); err != nil {
		if err == domain.ErrWorkflowAlreadyExists {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, &workflow)
}

// Request types

type ListWorkflowsQuery struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Size   int    `form:"size,default=20"`
}

type CreateWorkflowRequest struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Trigger     domain.TriggerConfig   `json:"trigger" binding:"required"`
	Conditions  []domain.ConditionNode `json:"conditions"`
	Actions     []domain.ActionNode    `json:"actions" binding:"required,min=1"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]any         `json:"metadata"`
}

type UpdateWorkflowRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Trigger     domain.TriggerConfig   `json:"trigger"`
	Conditions  []domain.ConditionNode `json:"conditions"`
	Actions     []domain.ActionNode    `json:"actions"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]any         `json:"metadata"`
}
