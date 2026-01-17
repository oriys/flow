package domain

import "errors"

var (
	// Workflow errors
	ErrWorkflowNotFound        = errors.New("workflow not found")
	ErrWorkflowIDRequired      = errors.New("workflow id is required")
	ErrWorkflowNameRequired    = errors.New("workflow name is required")
	ErrWorkflowActionsRequired = errors.New("workflow must have at least one action")
	ErrWorkflowAlreadyExists   = errors.New("workflow already exists")

	// Execution errors
	ErrExecutionNotFound = errors.New("execution not found")
	ErrExecutionFailed   = errors.New("execution failed")

	// Action errors
	ErrActionNotFound     = errors.New("action not found")
	ErrActionTypeUnknown  = errors.New("unknown action type")
	ErrActionConfigInvalid = errors.New("invalid action configuration")

	// Trigger errors
	ErrTriggerNotFound    = errors.New("trigger not found")
	ErrTriggerTypeUnknown = errors.New("unknown trigger type")

	// Condition errors
	ErrConditionEvalFailed = errors.New("condition evaluation failed")

	// Expression errors
	ErrExpressionInvalid = errors.New("invalid expression")
	ErrExpressionEvalFailed = errors.New("expression evaluation failed")
)
