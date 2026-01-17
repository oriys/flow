package action

import (
	"context"
	"fmt"
	"sync"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/types"
)

// Executor defines the interface for action executors
type Executor interface {
	// Type returns the action type
	Type() domain.ActionType

	// Execute executes the action
	Execute(ctx context.Context, execCtx types.ExecutionContext, config map[string]any) (map[string]any, error)

	// Validate validates the action configuration
	Validate(config map[string]any) error

	// Schema returns the configuration schema
	Schema() map[string]any
}

// Registry manages action executors
type Registry struct {
	executors map[domain.ActionType]Executor
	mu        sync.RWMutex
}

// NewRegistry creates a new action registry with built-in actions
func NewRegistry() *Registry {
	r := &Registry{
		executors: make(map[domain.ActionType]Executor),
	}

	// Register built-in actions
	r.Register(NewHTTPAction())
	r.Register(NewTransformAction())
	r.Register(NewLogAction())
	r.Register(NewDelayAction())

	return r
}

// Register registers an action executor
func (r *Registry) Register(executor Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.executors[executor.Type()] = executor
}

// Get returns an action executor by type
func (r *Registry) Get(actionType domain.ActionType) (Executor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	executor, ok := r.executors[actionType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", domain.ErrActionTypeUnknown, actionType)
	}
	return executor, nil
}

// List returns all available action types
func (r *Registry) List() []ActionInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	actions := make([]ActionInfo, 0, len(r.executors))
	for _, executor := range r.executors {
		actions = append(actions, ActionInfo{
			Type:   executor.Type(),
			Schema: executor.Schema(),
		})
	}
	return actions
}

// ActionInfo contains action metadata
type ActionInfo struct {
	Type   domain.ActionType `json:"type"`
	Schema map[string]any    `json:"schema"`
}

// Helper functions for config parsing

func getString(config map[string]any, key string, defaultVal string) string {
	if v, ok := config[key].(string); ok {
		return v
	}
	return defaultVal
}

func getStringMap(config map[string]any, key string) map[string]string {
	result := make(map[string]string)
	if v, ok := config[key].(map[string]any); ok {
		for k, val := range v {
			if s, ok := val.(string); ok {
				result[k] = s
			}
		}
	}
	return result
}

func getInt(config map[string]any, key string, defaultVal int) int {
	if v, ok := config[key].(int); ok {
		return v
	}
	if v, ok := config[key].(float64); ok {
		return int(v)
	}
	return defaultVal
}

func getBool(config map[string]any, key string, defaultVal bool) bool {
	if v, ok := config[key].(bool); ok {
		return v
	}
	return defaultVal
}
