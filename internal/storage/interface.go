package storage

import (
	"context"

	"github.com/cyo/flow/internal/domain"
)

// WorkflowFilter represents filter options for listing workflows
type WorkflowFilter struct {
	Status domain.WorkflowStatus
	Tags   []string
	Offset int
	Limit  int
}

// ExecutionFilter represents filter options for listing executions
type ExecutionFilter struct {
	WorkflowID string
	Status     domain.ExecutionStatus
	Offset     int
	Limit      int
}

// WorkflowStore defines the interface for workflow storage
type WorkflowStore interface {
	// CreateWorkflow creates a new workflow
	CreateWorkflow(ctx context.Context, workflow *domain.Workflow) error

	// GetWorkflow retrieves a workflow by ID
	GetWorkflow(ctx context.Context, id string) (*domain.Workflow, error)

	// UpdateWorkflow updates an existing workflow
	UpdateWorkflow(ctx context.Context, workflow *domain.Workflow) error

	// DeleteWorkflow deletes a workflow by ID
	DeleteWorkflow(ctx context.Context, id string) error

	// ListWorkflows lists workflows with optional filters
	ListWorkflows(ctx context.Context, filter WorkflowFilter) ([]*domain.Workflow, int64, error)

	// FindByWebhookPath finds workflows by webhook path
	FindByWebhookPath(ctx context.Context, path string) ([]*domain.Workflow, error)

	// FindByEventType finds workflows by event type
	FindByEventType(ctx context.Context, eventType string) ([]*domain.Workflow, error)

	// FindActiveCronWorkflows finds all active workflows with cron triggers
	FindActiveCronWorkflows(ctx context.Context) ([]*domain.Workflow, error)
}

// ExecutionStore defines the interface for execution storage
type ExecutionStore interface {
	// CreateExecution creates a new execution record
	CreateExecution(ctx context.Context, execution *domain.Execution) error

	// GetExecution retrieves an execution by ID
	GetExecution(ctx context.Context, id string) (*domain.Execution, error)

	// UpdateExecution updates an existing execution
	UpdateExecution(ctx context.Context, execution *domain.Execution) error

	// ListExecutions lists executions with optional filters
	ListExecutions(ctx context.Context, filter ExecutionFilter) ([]*domain.Execution, int64, error)

	// DeleteExecution deletes an execution by ID
	DeleteExecution(ctx context.Context, id string) error
}

// Store combines all storage interfaces
type Store interface {
	WorkflowStore
	ExecutionStore

	// Close closes the storage connection
	Close() error
}
