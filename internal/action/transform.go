package action

import (
	"context"
	"fmt"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/types"
)

// TransformAction transforms data using expressions
type TransformAction struct{}

// NewTransformAction creates a new transform action executor
func NewTransformAction() *TransformAction {
	return &TransformAction{}
}

// Type returns the action type
func (a *TransformAction) Type() domain.ActionType {
	return domain.ActionTypeTransform
}

// Execute executes the transform action
func (a *TransformAction) Execute(ctx context.Context, execCtx types.ExecutionContext, config map[string]any) (map[string]any, error) {
	mappingsRaw, ok := config["mappings"]
	if !ok {
		return nil, fmt.Errorf("mappings is required")
	}

	mappings, ok := mappingsRaw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("mappings must be an object")
	}

	result := make(map[string]any)

	for key, exprRaw := range mappings {
		expr, ok := exprRaw.(string)
		if !ok {
			// If not a string, use value directly
			result[key] = exprRaw
			continue
		}

		// Check if it's a template or expression
		if len(expr) > 0 && expr[0] == '$' {
			// Template interpolation
			val, err := execCtx.Interpolate(expr)
			if err != nil {
				return nil, fmt.Errorf("failed to interpolate '%s': %w", key, err)
			}
			result[key] = val
		} else {
			// Expression evaluation
			val, err := execCtx.Evaluate(expr)
			if err != nil {
				return nil, fmt.Errorf("failed to evaluate '%s': %w", key, err)
			}
			result[key] = val
		}
	}

	return result, nil
}

// Validate validates the action configuration
func (a *TransformAction) Validate(config map[string]any) error {
	if _, ok := config["mappings"]; !ok {
		return fmt.Errorf("mappings is required")
	}
	return nil
}

// Schema returns the configuration schema
func (a *TransformAction) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mappings": map[string]any{
				"type":        "object",
				"description": "Field mappings where keys are output field names and values are expressions",
			},
		},
		"required": []string{"mappings"},
	}
}
