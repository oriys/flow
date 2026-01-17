package types

import (
	"context"
)

// ExecutionContext defines the interface for execution context
type ExecutionContext interface {
	// Context returns the underlying context
	Context() context.Context

	// Set sets a variable in the context
	Set(key string, value any)

	// Get gets a variable from the context
	Get(key string) (any, bool)

	// GetAll returns all variables
	GetAll() map[string]any

	// Merge merges additional variables into the context
	Merge(vars map[string]any)

	// Evaluate evaluates an expression
	Evaluate(expr string) (any, error)

	// EvaluateBool evaluates a boolean expression
	EvaluateBool(expr string) (bool, error)

	// Interpolate performs string template interpolation
	Interpolate(template string) (string, error)

	// IsDryRun returns true if this is a dry run
	IsDryRun() bool
}
