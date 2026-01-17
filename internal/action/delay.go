package action

import (
	"context"
	"fmt"
	"time"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/types"
)

// DelayAction delays execution
type DelayAction struct{}

// NewDelayAction creates a new delay action executor
func NewDelayAction() *DelayAction {
	return &DelayAction{}
}

// Type returns the action type
func (a *DelayAction) Type() domain.ActionType {
	return domain.ActionTypeDelay
}

// Execute executes the delay action
func (a *DelayAction) Execute(ctx context.Context, execCtx types.ExecutionContext, config map[string]any) (map[string]any, error) {
	durationStr := getString(config, "duration", "1s")

	// Parse duration
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return nil, fmt.Errorf("invalid duration '%s': %w", durationStr, err)
	}

	// Skip delay in dry run mode
	if execCtx.IsDryRun() {
		return map[string]any{
			"dry_run":  true,
			"duration": durationStr,
		}, nil
	}

	// Wait for duration or context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(duration):
	}

	return map[string]any{
		"duration": durationStr,
		"delayed":  true,
	}, nil
}

// Validate validates the action configuration
func (a *DelayAction) Validate(config map[string]any) error {
	durationStr := getString(config, "duration", "")
	if durationStr == "" {
		return fmt.Errorf("duration is required")
	}

	_, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	return nil
}

// Schema returns the configuration schema
func (a *DelayAction) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"duration": map[string]any{
				"type":        "string",
				"description": "Duration to delay (e.g., '5s', '1m', '500ms')",
			},
		},
		"required": []string{"duration"},
	}
}
