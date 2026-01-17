package domain

import (
	"time"
)

// WorkflowStatus represents the status of a workflow
type WorkflowStatus string

const (
	WorkflowStatusActive   WorkflowStatus = "active"
	WorkflowStatusInactive WorkflowStatus = "inactive"
	WorkflowStatusDraft    WorkflowStatus = "draft"
)

// Workflow represents a workflow definition
type Workflow struct {
	ID          string            `json:"id" yaml:"id"`
	Name        string            `json:"name" yaml:"name"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Version     int               `json:"version" yaml:"version"`
	Status      WorkflowStatus    `json:"status" yaml:"status"`

	// Trigger configuration
	Trigger TriggerConfig `json:"trigger" yaml:"trigger"`

	// Condition nodes (optional)
	Conditions []ConditionNode `json:"conditions,omitempty" yaml:"conditions,omitempty"`

	// Action list
	Actions []ActionNode `json:"actions" yaml:"actions"`

	// Metadata
	Tags     []string       `json:"tags,omitempty" yaml:"tags,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// WorkflowNode is the base interface for workflow nodes
type WorkflowNode interface {
	GetID() string
	GetType() string
}

// Validate validates the workflow definition
func (w *Workflow) Validate() error {
	if w.ID == "" {
		return ErrWorkflowIDRequired
	}
	if w.Name == "" {
		return ErrWorkflowNameRequired
	}
	if len(w.Actions) == 0 {
		return ErrWorkflowActionsRequired
	}
	return nil
}
