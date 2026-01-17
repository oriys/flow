package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cyo/flow/internal/action"
	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/expression"
	"github.com/cyo/flow/internal/storage"
)

// Executor is the main workflow executor
type Executor struct {
	store      storage.WorkflowStore
	execStore  storage.ExecutionStore
	registry   *action.Registry
	exprEngine *expression.Engine
	evaluator  *Evaluator
}

// NewExecutor creates a new workflow executor
func NewExecutor(
	store storage.WorkflowStore,
	execStore storage.ExecutionStore,
	registry *action.Registry,
	exprEngine *expression.Engine,
) *Executor {
	return &Executor{
		store:      store,
		execStore:  execStore,
		registry:   registry,
		exprEngine: exprEngine,
		evaluator:  NewEvaluator(),
	}
}

// Execute executes a workflow synchronously
func (e *Executor) Execute(ctx context.Context, workflow *domain.Workflow, input map[string]any) (*domain.Execution, error) {
	// Create execution record
	execution := domain.NewExecution(
		uuid.New().String(),
		workflow.ID,
		workflow.Name,
		workflow.Trigger.Type,
		input,
	)
	execution.Status = domain.ExecutionStatusRunning

	// Create execution context
	execCtx := NewExecutionContext(ctx, e.exprEngine, input)
	execCtx.ExecutionID = execution.ID
	execCtx.WorkflowID = workflow.ID
	execCtx.WorkflowName = workflow.Name

	// Save initial execution state
	if e.execStore != nil {
		if err := e.execStore.CreateExecution(ctx, execution); err != nil {
			return nil, fmt.Errorf("failed to create execution record: %w", err)
		}
	}

	// Execute workflow
	if err := e.executeWorkflow(execCtx, execution, workflow); err != nil {
		execution.MarkFailed(err)
		if e.execStore != nil {
			e.execStore.UpdateExecution(ctx, execution)
		}
		return execution, err
	}

	// Mark completed
	execution.MarkCompleted(execCtx.GetAll())
	if e.execStore != nil {
		e.execStore.UpdateExecution(ctx, execution)
	}

	return execution, nil
}

// ExecuteAsync executes a workflow asynchronously
func (e *Executor) ExecuteAsync(ctx context.Context, workflow *domain.Workflow, input map[string]any) (string, error) {
	// Create execution record
	execution := domain.NewExecution(
		uuid.New().String(),
		workflow.ID,
		workflow.Name,
		workflow.Trigger.Type,
		input,
	)

	// Save initial execution state
	if e.execStore != nil {
		if err := e.execStore.CreateExecution(ctx, execution); err != nil {
			return "", fmt.Errorf("failed to create execution record: %w", err)
		}
	}

	// Execute in goroutine
	go func() {
		execCtx := NewExecutionContext(context.Background(), e.exprEngine, input)
		execCtx.ExecutionID = execution.ID
		execCtx.WorkflowID = workflow.ID
		execCtx.WorkflowName = workflow.Name

		execution.Status = domain.ExecutionStatusRunning
		if e.execStore != nil {
			e.execStore.UpdateExecution(context.Background(), execution)
		}

		if err := e.executeWorkflow(execCtx, execution, workflow); err != nil {
			execution.MarkFailed(err)
		} else {
			execution.MarkCompleted(execCtx.GetAll())
		}

		if e.execStore != nil {
			e.execStore.UpdateExecution(context.Background(), execution)
		}
	}()

	return execution.ID, nil
}

// DryRun performs a dry run of the workflow
func (e *Executor) DryRun(ctx context.Context, workflow *domain.Workflow, input map[string]any) (*DryRunResult, error) {
	result := &DryRunResult{
		Success: true,
		Steps:   make([]StepResult, 0),
	}

	// Create execution context
	execCtx := NewExecutionContext(ctx, e.exprEngine, input)
	execCtx.DryRun = true

	// Evaluate conditions
	conditionsMet, condResults, err := e.evaluator.EvaluateConditions(execCtx, workflow.Conditions)
	if err != nil {
		result.Success = false
		result.Errors = append(result.Errors, err.Error())
	}
	result.ConditionsMet = conditionsMet

	// Add condition results
	for _, cr := range condResults {
		result.Steps = append(result.Steps, StepResult{
			StepID:  cr.ConditionID,
			Type:    "condition",
			Matched: cr.Matched,
		})
	}

	if !conditionsMet {
		return result, nil
	}

	// Dry run actions
	for _, actionNode := range workflow.Actions {
		stepResult := StepResult{
			StepID: actionNode.ID,
			Type:   "action",
		}

		// Check action condition
		if actionNode.Condition != "" {
			shouldRun, err := e.evaluator.EvaluateActionCondition(execCtx, &actionNode)
			if err != nil {
				stepResult.Error = err.Error()
				stepResult.Skipped = true
				result.Steps = append(result.Steps, stepResult)
				continue
			}
			if !shouldRun {
				stepResult.Skipped = true
				result.Steps = append(result.Steps, stepResult)
				continue
			}
		}

		// Get executor
		executor, err := e.registry.Get(actionNode.Type)
		if err != nil {
			stepResult.Error = err.Error()
			result.Success = false
			result.Errors = append(result.Errors, err.Error())
			result.Steps = append(result.Steps, stepResult)
			continue
		}

		// Execute action (dry run)
		output, err := executor.Execute(ctx, execCtx, actionNode.Config)
		if err != nil {
			stepResult.Error = err.Error()
			result.Success = false
			result.Errors = append(result.Errors, err.Error())
		}
		stepResult.Output = output

		// Store output in context
		if actionNode.OutputVar != "" && output != nil {
			execCtx.Set(actionNode.OutputVar, output)
		}

		result.Steps = append(result.Steps, stepResult)
	}

	result.Output = execCtx.GetAll()
	return result, nil
}

// Validate validates a workflow definition
func (e *Executor) Validate(workflow *domain.Workflow) error {
	if err := workflow.Validate(); err != nil {
		return err
	}

	// Validate trigger
	switch workflow.Trigger.Type {
	case domain.TriggerTypeWebhook, domain.TriggerTypeCron, domain.TriggerTypeEvent:
		// Valid trigger types
	default:
		return fmt.Errorf("unknown trigger type: %s", workflow.Trigger.Type)
	}

	// Validate actions
	for _, action := range workflow.Actions {
		executor, err := e.registry.Get(action.Type)
		if err != nil {
			return fmt.Errorf("action '%s': %w", action.ID, err)
		}
		if err := executor.Validate(action.Config); err != nil {
			return fmt.Errorf("action '%s' config: %w", action.ID, err)
		}
	}

	// Validate condition expressions
	for _, cond := range workflow.Conditions {
		if cond.Expression != "" {
			if err := e.exprEngine.ValidateExpression(cond.Expression); err != nil {
				return fmt.Errorf("condition '%s': %w", cond.ID, err)
			}
		}
	}

	return nil
}

// executeWorkflow executes the workflow logic
func (e *Executor) executeWorkflow(execCtx *ExecutionContext, execution *domain.Execution, workflow *domain.Workflow) error {
	// Evaluate conditions
	conditionsMet, condResults, err := e.evaluator.EvaluateConditions(execCtx, workflow.Conditions)
	if err != nil {
		return fmt.Errorf("condition evaluation failed: %w", err)
	}

	// Add condition results to execution
	for _, cr := range condResults {
		step := domain.StepExecution{
			StepID:    cr.ConditionID,
			StepName:  cr.ConditionID,
			Type:      "condition",
			Status:    domain.ExecutionStatusCompleted,
			StartedAt: time.Now(),
		}
		if cr.Error != nil {
			step.Status = domain.ExecutionStatusFailed
			step.Error = cr.Error.Error()
		}
		now := time.Now()
		step.CompletedAt = &now
		execution.AddStep(step)
	}

	if !conditionsMet {
		return nil // Conditions not met, workflow stops here
	}

	// Execute actions
	for _, actionNode := range workflow.Actions {
		if err := e.executeAction(execCtx, execution, &actionNode); err != nil {
			// Check error handling strategy
			if actionNode.OnError != nil {
				switch actionNode.OnError.Strategy {
				case "continue":
					continue
				case "stop":
					return err
				case "goto":
					// TODO: Implement goto action
					return err
				}
			}
			return err
		}
	}

	return nil
}

// executeAction executes a single action
func (e *Executor) executeAction(execCtx *ExecutionContext, execution *domain.Execution, actionNode *domain.ActionNode) error {
	step := domain.StepExecution{
		StepID:    actionNode.ID,
		StepName:  actionNode.Name,
		Type:      "action",
		Status:    domain.ExecutionStatusRunning,
		StartedAt: time.Now(),
	}

	// Check action condition
	if actionNode.Condition != "" {
		shouldRun, err := e.evaluator.EvaluateActionCondition(execCtx, actionNode)
		if err != nil {
			step.Status = domain.ExecutionStatusFailed
			step.Error = err.Error()
			now := time.Now()
			step.CompletedAt = &now
			execution.AddStep(step)
			return err
		}
		if !shouldRun {
			step.Status = domain.ExecutionStatusCompleted
			step.Output = map[string]any{"skipped": true}
			now := time.Now()
			step.CompletedAt = &now
			execution.AddStep(step)
			return nil
		}
	}

	// Get executor
	executor, err := e.registry.Get(actionNode.Type)
	if err != nil {
		step.Status = domain.ExecutionStatusFailed
		step.Error = err.Error()
		now := time.Now()
		step.CompletedAt = &now
		execution.AddStep(step)
		return err
	}

	// Create context with timeout
	ctx := execCtx.Context()
	if actionNode.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(actionNode.Timeout)*time.Second)
		defer cancel()
	}

	// Execute with retry
	var output map[string]any
	maxAttempts := 1
	if actionNode.Retry != nil {
		maxAttempts = actionNode.Retry.MaxAttempts
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		step.RetryCount = attempt - 1
		output, err = executor.Execute(ctx, execCtx, actionNode.Config)
		if err == nil {
			break
		}

		// Wait before retry
		if attempt < maxAttempts && actionNode.Retry != nil {
			interval, _ := time.ParseDuration(actionNode.Retry.Interval)
			if interval > 0 {
				time.Sleep(interval)
			}
		}
	}

	// Update step
	now := time.Now()
	step.CompletedAt = &now
	step.DurationMs = now.Sub(step.StartedAt).Milliseconds()

	if err != nil {
		step.Status = domain.ExecutionStatusFailed
		step.Error = err.Error()
		execution.AddStep(step)
		return err
	}

	step.Status = domain.ExecutionStatusCompleted
	step.Output = output
	execution.AddStep(step)

	// Store output in context
	if actionNode.OutputVar != "" && output != nil {
		execCtx.Set(actionNode.OutputVar, output)
	}

	return nil
}

// DryRunResult represents the result of a dry run
type DryRunResult struct {
	Success       bool                   `json:"success"`
	ConditionsMet bool                   `json:"conditions_met"`
	Steps         []StepResult           `json:"steps"`
	Output        map[string]any         `json:"output"`
	Errors        []string               `json:"errors,omitempty"`
}

// StepResult represents a step result in dry run
type StepResult struct {
	StepID  string         `json:"step_id"`
	Type    string         `json:"type"`
	Matched bool           `json:"matched,omitempty"`
	Skipped bool           `json:"skipped,omitempty"`
	Output  map[string]any `json:"output,omitempty"`
	Error   string         `json:"error,omitempty"`
}
