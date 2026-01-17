package engine

import (
	"github.com/cyo/flow/internal/domain"
)

// Evaluator evaluates conditions in the workflow
type Evaluator struct{}

// NewEvaluator creates a new evaluator
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// EvaluateConditions evaluates all condition nodes
func (e *Evaluator) EvaluateConditions(ctx *ExecutionContext, conditions []domain.ConditionNode) (bool, []domain.ConditionResult, error) {
	if len(conditions) == 0 {
		return true, nil, nil
	}

	results := make([]domain.ConditionResult, 0, len(conditions))
	allMatched := true

	for _, cond := range conditions {
		result, err := e.EvaluateCondition(ctx, &cond)
		if err != nil {
			result.Error = err
			allMatched = false
		}
		if !result.Matched {
			allMatched = false
		}
		results = append(results, result)
	}

	return allMatched, results, nil
}

// EvaluateCondition evaluates a single condition node
func (e *Evaluator) EvaluateCondition(ctx *ExecutionContext, cond *domain.ConditionNode) (domain.ConditionResult, error) {
	result := domain.ConditionResult{
		ConditionID: cond.ID,
		Expression:  cond.Expression,
	}

	// Handle compound conditions
	if cond.IsCompound() {
		matched, err := e.evaluateCompoundCondition(ctx, cond)
		result.Matched = matched
		if err != nil {
			result.Error = err
			return result, err
		}
		return result, nil
	}

	// Handle simple expression
	if cond.Expression == "" {
		result.Matched = true
		return result, nil
	}

	matched, err := ctx.EvaluateBool(cond.Expression)
	if err != nil {
		result.Error = err
		return result, err
	}

	result.Matched = matched
	return result, nil
}

// evaluateCompoundCondition evaluates a compound condition with nested conditions
func (e *Evaluator) evaluateCompoundCondition(ctx *ExecutionContext, cond *domain.ConditionNode) (bool, error) {
	switch cond.Operator {
	case domain.ConditionOperatorAnd:
		for _, subCond := range cond.Conditions {
			result, err := e.EvaluateCondition(ctx, &subCond)
			if err != nil {
				return false, err
			}
			if !result.Matched {
				return false, nil
			}
		}
		return true, nil

	case domain.ConditionOperatorOr:
		for _, subCond := range cond.Conditions {
			result, err := e.EvaluateCondition(ctx, &subCond)
			if err != nil {
				continue // Try next condition on error
			}
			if result.Matched {
				return true, nil
			}
		}
		return false, nil

	default:
		// Default to AND behavior
		for _, subCond := range cond.Conditions {
			result, err := e.EvaluateCondition(ctx, &subCond)
			if err != nil {
				return false, err
			}
			if !result.Matched {
				return false, nil
			}
		}
		return true, nil
	}
}

// EvaluateActionCondition evaluates the condition on an action node
func (e *Evaluator) EvaluateActionCondition(ctx *ExecutionContext, action *domain.ActionNode) (bool, error) {
	if action.Condition == "" {
		return true, nil
	}

	return ctx.EvaluateBool(action.Condition)
}
