package domain

import "time"

// ExecutionStatus represents the status of an execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

// Execution represents an execution record
type Execution struct {
	ID           string          `json:"id"`
	WorkflowID   string          `json:"workflow_id"`
	WorkflowName string          `json:"workflow_name"`
	Status       ExecutionStatus `json:"status"`
	TriggerType  TriggerType     `json:"trigger_type"`

	// Input data
	Input map[string]any `json:"input"`
	// Output data
	Output map[string]any `json:"output,omitempty"`

	// Step execution details
	Steps []StepExecution `json:"steps"`

	// Error message
	Error string `json:"error,omitempty"`

	// Timestamps
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	DurationMs  int64      `json:"duration_ms,omitempty"`
}

// StepExecution represents step execution details
type StepExecution struct {
	StepID   string          `json:"step_id"`
	StepName string          `json:"step_name"`
	Type     string          `json:"type"` // "condition" or "action"
	Status   ExecutionStatus `json:"status"`
	Input    map[string]any  `json:"input,omitempty"`
	Output   map[string]any  `json:"output,omitempty"`
	Error    string          `json:"error,omitempty"`

	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	DurationMs  int64      `json:"duration_ms,omitempty"`

	// Retry information
	RetryCount int `json:"retry_count,omitempty"`
}

// MarkCompleted marks the execution as completed
func (e *Execution) MarkCompleted(output map[string]any) {
	now := time.Now()
	e.Status = ExecutionStatusCompleted
	e.Output = output
	e.CompletedAt = &now
	e.DurationMs = now.Sub(e.StartedAt).Milliseconds()
}

// MarkFailed marks the execution as failed
func (e *Execution) MarkFailed(err error) {
	now := time.Now()
	e.Status = ExecutionStatusFailed
	e.Error = err.Error()
	e.CompletedAt = &now
	e.DurationMs = now.Sub(e.StartedAt).Milliseconds()
}

// AddStep adds a step execution record
func (e *Execution) AddStep(step StepExecution) {
	e.Steps = append(e.Steps, step)
}

// NewExecution creates a new execution record
func NewExecution(id, workflowID, workflowName string, triggerType TriggerType, input map[string]any) *Execution {
	return &Execution{
		ID:           id,
		WorkflowID:   workflowID,
		WorkflowName: workflowName,
		Status:       ExecutionStatusPending,
		TriggerType:  triggerType,
		Input:        input,
		Steps:        make([]StepExecution, 0),
		StartedAt:    time.Now(),
	}
}
