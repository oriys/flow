package action

import (
	"context"
	"fmt"
	"log"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/types"
)

// LogAction logs a message
type LogAction struct{}

// NewLogAction creates a new log action executor
func NewLogAction() *LogAction {
	return &LogAction{}
}

// Type returns the action type
func (a *LogAction) Type() domain.ActionType {
	return domain.ActionTypeLog
}

// Execute executes the log action
func (a *LogAction) Execute(ctx context.Context, execCtx types.ExecutionContext, config map[string]any) (map[string]any, error) {
	level := getString(config, "level", "info")
	message := getString(config, "message", "")

	// Interpolate message
	finalMessage, err := execCtx.Interpolate(message)
	if err != nil {
		return nil, fmt.Errorf("failed to interpolate message: %w", err)
	}

	// Log based on level
	switch level {
	case "debug":
		log.Printf("[DEBUG] %s", finalMessage)
	case "info":
		log.Printf("[INFO] %s", finalMessage)
	case "warn":
		log.Printf("[WARN] %s", finalMessage)
	case "error":
		log.Printf("[ERROR] %s", finalMessage)
	default:
		log.Printf("[INFO] %s", finalMessage)
	}

	return map[string]any{
		"level":   level,
		"message": finalMessage,
	}, nil
}

// Validate validates the action configuration
func (a *LogAction) Validate(config map[string]any) error {
	if _, ok := config["message"]; !ok {
		return fmt.Errorf("message is required")
	}
	return nil
}

// Schema returns the configuration schema
func (a *LogAction) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"level": map[string]any{
				"type":        "string",
				"enum":        []string{"debug", "info", "warn", "error"},
				"default":     "info",
				"description": "Log level",
			},
			"message": map[string]any{
				"type":        "string",
				"description": "Log message, supports ${expression} interpolation",
			},
		},
		"required": []string{"message"},
	}
}
