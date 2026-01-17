package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/cyo/flow/internal/trigger"
)

// EventHandler handles event-related requests
type EventHandler struct {
	manager *trigger.Manager
}

// NewEventHandler creates a new event handler
func NewEventHandler(manager *trigger.Manager) *EventHandler {
	return &EventHandler{manager: manager}
}

// Publish publishes an event
func (h *EventHandler) Publish(c *gin.Context) {
	var req PublishEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event := trigger.NewEvent(req.Type, req.Source, req.Data)
	h.manager.PublishEvent(event)

	c.JSON(http.StatusOK, gin.H{
		"message":  "event published",
		"event_id": event.ID,
	})
}

type PublishEventRequest struct {
	Type   string         `json:"type" binding:"required"`
	Source string         `json:"source"`
	Data   map[string]any `json:"data"`
}
