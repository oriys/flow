package domain

// ConditionOperator represents logical operators for combining conditions
type ConditionOperator string

const (
	ConditionOperatorAnd ConditionOperator = "and"
	ConditionOperatorOr  ConditionOperator = "or"
)

// ConditionNode represents a condition node in the workflow
type ConditionNode struct {
	ID   string `json:"id" yaml:"id"`
	Name string `json:"name,omitempty" yaml:"name,omitempty"`

	// Simple condition: use expression directly
	Expression string `json:"expression,omitempty" yaml:"expression,omitempty"`

	// Compound condition: logical combination
	Operator   ConditionOperator `json:"operator,omitempty" yaml:"operator,omitempty"`
	Conditions []ConditionNode   `json:"conditions,omitempty" yaml:"conditions,omitempty"`

	// Actions to execute when condition is met (optional, for branching)
	ThenActions []string `json:"then_actions,omitempty" yaml:"then_actions,omitempty"`
	// Actions to execute when condition is not met (optional)
	ElseActions []string `json:"else_actions,omitempty" yaml:"else_actions,omitempty"`
}

// GetID returns the condition ID
func (c *ConditionNode) GetID() string { return c.ID }

// GetType returns the node type
func (c *ConditionNode) GetType() string { return "condition" }

// IsCompound returns true if this is a compound condition
func (c *ConditionNode) IsCompound() bool {
	return len(c.Conditions) > 0
}

// ConditionResult represents the result of condition evaluation
type ConditionResult struct {
	ConditionID string
	Matched     bool
	Expression  string
	Error       error
}
