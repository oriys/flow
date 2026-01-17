package domain

// ActionType represents the type of action
type ActionType string

const (
	ActionTypeHTTP      ActionType = "http"
	ActionTypeEmail     ActionType = "email"
	ActionTypeTransform ActionType = "transform"
	ActionTypeDelay     ActionType = "delay"
	ActionTypeLog       ActionType = "log"
	ActionTypeLoop      ActionType = "loop"
	ActionTypeParallel  ActionType = "parallel"
	ActionTypeCondition ActionType = "condition"
	ActionTypeCustom    ActionType = "custom"
)

// ActionNode represents an action node in the workflow
type ActionNode struct {
	ID   string     `json:"id" yaml:"id"`
	Name string     `json:"name,omitempty" yaml:"name,omitempty"`
	Type ActionType `json:"type" yaml:"type"`

	// Action configuration (varies by Type)
	Config map[string]any `json:"config" yaml:"config"`

	// Execution condition (optional)
	Condition string `json:"condition,omitempty" yaml:"condition,omitempty"`

	// Retry configuration
	Retry *RetryConfig `json:"retry,omitempty" yaml:"retry,omitempty"`

	// Timeout in seconds
	Timeout int `json:"timeout,omitempty" yaml:"timeout,omitempty"`

	// Error handling
	OnError *ErrorHandler `json:"on_error,omitempty" yaml:"on_error,omitempty"`

	// Output variable name (store action result in context)
	OutputVar string `json:"output_var,omitempty" yaml:"output_var,omitempty"`
}

// GetID returns the action ID
func (a *ActionNode) GetID() string { return a.ID }

// GetType returns the action type
func (a *ActionNode) GetType() string { return string(a.Type) }

// RetryConfig represents retry configuration
type RetryConfig struct {
	MaxAttempts int    `json:"max_attempts" yaml:"max_attempts"`
	Interval    string `json:"interval" yaml:"interval"` // e.g., "5s", "1m"
	Backoff     string `json:"backoff,omitempty" yaml:"backoff,omitempty"` // "linear", "exponential"
}

// ErrorHandler represents error handling configuration
type ErrorHandler struct {
	Strategy   string `json:"strategy" yaml:"strategy"` // "continue", "stop", "goto"
	GotoAction string `json:"goto_action,omitempty" yaml:"goto_action,omitempty"`
	Notify     bool   `json:"notify,omitempty" yaml:"notify,omitempty"`
}

// HTTPActionConfig represents HTTP action configuration
type HTTPActionConfig struct {
	Method   string            `json:"method" yaml:"method"`
	URL      string            `json:"url" yaml:"url"`
	Headers  map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	Body     any               `json:"body,omitempty" yaml:"body,omitempty"`
	BodyType string            `json:"body_type,omitempty" yaml:"body_type,omitempty"` // "json", "form", "raw"
}

// TransformActionConfig represents data transformation configuration
type TransformActionConfig struct {
	// Field mappings, values are expressions
	Mappings map[string]string `json:"mappings" yaml:"mappings"`
}

// DelayActionConfig represents delay action configuration
type DelayActionConfig struct {
	Duration string `json:"duration" yaml:"duration"` // e.g., "5s", "1m"
}

// LogActionConfig represents log action configuration
type LogActionConfig struct {
	Level   string `json:"level" yaml:"level"`     // "debug", "info", "warn", "error"
	Message string `json:"message" yaml:"message"` // Supports ${expression} interpolation
}

// LoopActionConfig represents loop action configuration
type LoopActionConfig struct {
	// Array to iterate over (expression)
	Items string `json:"items" yaml:"items"`
	// Current item variable name
	ItemVar string `json:"item_var" yaml:"item_var"`
	// Index variable name
	IndexVar string `json:"index_var,omitempty" yaml:"index_var,omitempty"`
	// Loop body action IDs
	Actions []string `json:"actions" yaml:"actions"`
	// Max concurrency (0 means sequential)
	Concurrent int `json:"concurrent,omitempty" yaml:"concurrent,omitempty"`
}

// ParallelActionConfig represents parallel action configuration
type ParallelActionConfig struct {
	// Action IDs to execute in parallel
	Actions []string `json:"actions" yaml:"actions"`
	// Wait for all to complete
	WaitAll bool `json:"wait_all,omitempty" yaml:"wait_all,omitempty"`
}
