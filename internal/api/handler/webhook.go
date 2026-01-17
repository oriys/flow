package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/cyo/flow/internal/trigger"
)

// WebhookHandler handles webhook requests
type WebhookHandler struct {
	manager *trigger.Manager
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(manager *trigger.Manager) *WebhookHandler {
	return &WebhookHandler{manager: manager}
}

// Handle handles incoming webhook requests
func (h *WebhookHandler) Handle(c *gin.Context) {
	path := strings.TrimPrefix(c.Param("path"), "/")

	// Find matching workflows
	workflows, err := h.manager.FindWebhookWorkflows(c.Request.Context(), path)
	if err != nil || len(workflows) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no workflow found for this webhook"})
		return
	}

	// Read request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	// Build trigger data
	triggerData := map[string]any{
		"method":  c.Request.Method,
		"path":    path,
		"headers": extractHeaders(c.Request.Header),
		"query":   extractQuery(c),
		"body":    parseBody(body, c.ContentType()),
	}

	// Execute workflows
	var executionIDs []string
	executor := h.manager.GetExecutor()

	for _, workflow := range workflows {
		// Verify method
		config, ok := workflow.Trigger.GetWebhookConfig()
		if ok && len(config.Methods) > 0 {
			methodAllowed := false
			for _, m := range config.Methods {
				if strings.EqualFold(m, c.Request.Method) {
					methodAllowed = true
					break
				}
			}
			if !methodAllowed {
				continue
			}
		}

		execID, err := executor.ExecuteAsync(c.Request.Context(), workflow, triggerData)
		if err != nil {
			continue
		}
		executionIDs = append(executionIDs, execID)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "webhook received",
		"executions": executionIDs,
	})
}

func extractHeaders(h http.Header) map[string]string {
	result := make(map[string]string)
	for k, v := range h {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}

func extractQuery(c *gin.Context) map[string]string {
	result := make(map[string]string)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}

func parseBody(body []byte, contentType string) any {
	if len(body) == 0 {
		return nil
	}

	// Try to parse as JSON
	if strings.Contains(contentType, "application/json") {
		var result any
		if err := json.Unmarshal(body, &result); err == nil {
			return result
		}
	}

	return string(body)
}
