package engine

import (
	"context"
	"sync"

	"github.com/cyo/flow/internal/expression"
)

// ExecutionContext holds the execution state and variables
type ExecutionContext struct {
	ctx        context.Context
	exprEngine *expression.Engine
	variables  map[string]any
	mu         sync.RWMutex

	// Execution metadata
	ExecutionID  string
	WorkflowID   string
	WorkflowName string
	DryRun       bool
}

// NewExecutionContext creates a new execution context
func NewExecutionContext(ctx context.Context, exprEngine *expression.Engine, input map[string]any) *ExecutionContext {
	variables := make(map[string]any)
	for k, v := range input {
		variables[k] = v
	}

	return &ExecutionContext{
		ctx:        ctx,
		exprEngine: exprEngine,
		variables:  variables,
	}
}

// Context returns the underlying context
func (c *ExecutionContext) Context() context.Context {
	return c.ctx
}

// Set sets a variable in the context
func (c *ExecutionContext) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.variables[key] = value
}

// Get gets a variable from the context
func (c *ExecutionContext) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.variables[key]
	return v, ok
}

// GetAll returns all variables
func (c *ExecutionContext) GetAll() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]any)
	for k, v := range c.variables {
		result[k] = v
	}
	return result
}

// Merge merges additional variables into the context
func (c *ExecutionContext) Merge(vars map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range vars {
		c.variables[k] = v
	}
}

// Evaluate evaluates an expression in the current context
func (c *ExecutionContext) Evaluate(expr string) (any, error) {
	c.mu.RLock()
	env := make(map[string]any)
	for k, v := range c.variables {
		env[k] = v
	}
	c.mu.RUnlock()

	return c.exprEngine.Evaluate(expr, env)
}

// EvaluateBool evaluates a boolean expression
func (c *ExecutionContext) EvaluateBool(expr string) (bool, error) {
	c.mu.RLock()
	env := make(map[string]any)
	for k, v := range c.variables {
		env[k] = v
	}
	c.mu.RUnlock()

	return c.exprEngine.EvaluateBool(expr, env)
}

// Interpolate performs string template interpolation
func (c *ExecutionContext) Interpolate(template string) (string, error) {
	c.mu.RLock()
	env := make(map[string]any)
	for k, v := range c.variables {
		env[k] = v
	}
	c.mu.RUnlock()

	return c.exprEngine.Interpolate(template, env)
}

// IsDryRun returns true if this is a dry run
func (c *ExecutionContext) IsDryRun() bool {
	return c.DryRun
}

// Clone creates a copy of the execution context
func (c *ExecutionContext) Clone() *ExecutionContext {
	c.mu.RLock()
	defer c.mu.RUnlock()

	variables := make(map[string]any)
	for k, v := range c.variables {
		variables[k] = v
	}

	return &ExecutionContext{
		ctx:          c.ctx,
		exprEngine:   c.exprEngine,
		variables:    variables,
		ExecutionID:  c.ExecutionID,
		WorkflowID:   c.WorkflowID,
		WorkflowName: c.WorkflowName,
		DryRun:       c.DryRun,
	}
}

// WithContext returns a new execution context with the given context
func (c *ExecutionContext) WithContext(ctx context.Context) *ExecutionContext {
	clone := c.Clone()
	clone.ctx = ctx
	return clone
}
