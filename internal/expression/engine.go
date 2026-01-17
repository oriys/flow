package expression

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Engine is the expression evaluation engine
type Engine struct {
	cache     map[string]*vm.Program
	functions map[string]any
	mu        sync.RWMutex
}

// NewEngine creates a new expression engine
func NewEngine() *Engine {
	e := &Engine{
		cache:     make(map[string]*vm.Program),
		functions: make(map[string]any),
	}
	e.registerBuiltinFunctions()
	return e
}

// registerBuiltinFunctions registers built-in functions
func (e *Engine) registerBuiltinFunctions() {
	// String functions
	e.functions["upper"] = strings.ToUpper
	e.functions["lower"] = strings.ToLower
	e.functions["trim"] = strings.TrimSpace
	e.functions["split"] = strings.Split
	e.functions["join"] = strings.Join
	e.functions["contains"] = strings.Contains
	e.functions["hasPrefix"] = strings.HasPrefix
	e.functions["hasSuffix"] = strings.HasSuffix
	e.functions["replace"] = strings.ReplaceAll
	e.functions["substring"] = func(s string, start, length int) string {
		if start < 0 || start >= len(s) {
			return ""
		}
		end := start + length
		if end > len(s) {
			end = len(s)
		}
		return s[start:end]
	}

	// Regex functions
	e.functions["match"] = func(pattern, s string) bool {
		matched, _ := regexp.MatchString(pattern, s)
		return matched
	}
	e.functions["extract"] = func(pattern, s string) string {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(s)
		if len(matches) > 1 {
			return matches[1]
		}
		return ""
	}
	e.functions["extractAll"] = func(pattern, s string) []string {
		re := regexp.MustCompile(pattern)
		return re.FindAllString(s, -1)
	}

	// Time functions
	e.functions["now"] = time.Now
	e.functions["parseTime"] = func(layout, value string) time.Time {
		t, _ := time.Parse(layout, value)
		return t
	}
	e.functions["formatTime"] = func(t time.Time, layout string) string {
		return t.Format(layout)
	}
	e.functions["duration"] = func(s string) time.Duration {
		d, _ := time.ParseDuration(s)
		return d
	}
	e.functions["addDuration"] = func(t time.Time, d string) time.Time {
		dur, _ := time.ParseDuration(d)
		return t.Add(dur)
	}

	// Type conversion functions
	e.functions["toString"] = func(v any) string {
		return fmt.Sprintf("%v", v)
	}
	e.functions["toInt"] = func(v any) int {
		switch val := v.(type) {
		case float64:
			return int(val)
		case float32:
			return int(val)
		case int64:
			return int(val)
		case int32:
			return int(val)
		case int:
			return val
		case string:
			var i int
			fmt.Sscanf(val, "%d", &i)
			return i
		default:
			return 0
		}
	}
	e.functions["toFloat"] = func(v any) float64 {
		switch val := v.(type) {
		case int:
			return float64(val)
		case int64:
			return float64(val)
		case int32:
			return float64(val)
		case float32:
			return float64(val)
		case float64:
			return val
		case string:
			var f float64
			fmt.Sscanf(val, "%f", &f)
			return f
		default:
			return 0
		}
	}
	e.functions["toBool"] = func(v any) bool {
		switch val := v.(type) {
		case bool:
			return val
		case string:
			return val == "true" || val == "1" || val == "yes"
		case int:
			return val != 0
		case float64:
			return val != 0
		default:
			return false
		}
	}

	// Collection functions
	e.functions["count"] = func(arr any) int {
		switch v := arr.(type) {
		case []any:
			return len(v)
		case []string:
			return len(v)
		case []int:
			return len(v)
		case []float64:
			return len(v)
		case map[string]any:
			return len(v)
		default:
			return 0
		}
	}
	e.functions["first"] = func(arr []any) any {
		if len(arr) > 0 {
			return arr[0]
		}
		return nil
	}
	e.functions["last"] = func(arr []any) any {
		if len(arr) > 0 {
			return arr[len(arr)-1]
		}
		return nil
	}
	e.functions["reverse"] = func(arr []any) []any {
		result := make([]any, len(arr))
		for i, v := range arr {
			result[len(arr)-1-i] = v
		}
		return result
	}
	e.functions["unique"] = func(arr []any) []any {
		seen := make(map[any]bool)
		var result []any
		for _, v := range arr {
			if !seen[v] {
				seen[v] = true
				result = append(result, v)
			}
		}
		return result
	}

	// Math functions
	e.functions["abs"] = func(n float64) float64 {
		if n < 0 {
			return -n
		}
		return n
	}
	e.functions["min"] = func(a, b float64) float64 {
		if a < b {
			return a
		}
		return b
	}
	e.functions["max"] = func(a, b float64) float64 {
		if a > b {
			return a
		}
		return b
	}
	e.functions["round"] = func(n float64) int {
		return int(n + 0.5)
	}
	e.functions["floor"] = func(n float64) int {
		return int(n)
	}
	e.functions["ceil"] = func(n float64) int {
		if n == float64(int(n)) {
			return int(n)
		}
		return int(n) + 1
	}

	// Object functions
	e.functions["keys"] = func(m map[string]any) []string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		return keys
	}
	e.functions["values"] = func(m map[string]any) []any {
		values := make([]any, 0, len(m))
		for _, v := range m {
			values = append(values, v)
		}
		return values
	}
	e.functions["hasKey"] = func(m map[string]any, key string) bool {
		_, ok := m[key]
		return ok
	}
	e.functions["get"] = func(m map[string]any, key string, defaultVal any) any {
		if v, ok := m[key]; ok {
			return v
		}
		return defaultVal
	}

	// Conditional functions
	e.functions["coalesce"] = func(values ...any) any {
		for _, v := range values {
			if v != nil && v != "" {
				return v
			}
		}
		return nil
	}
	e.functions["default"] = func(value, defaultValue any) any {
		if value == nil || value == "" {
			return defaultValue
		}
		return value
	}
}

// RegisterFunction registers a custom function
func (e *Engine) RegisterFunction(name string, fn any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.functions[name] = fn
}

// Compile compiles an expression
func (e *Engine) Compile(expression string, env map[string]any) (*vm.Program, error) {
	// Build full environment
	fullEnv := e.buildEnv(env)

	// Compile
	prog, err := expr.Compile(expression, expr.Env(fullEnv))
	if err != nil {
		return nil, fmt.Errorf("compile expression failed: %w", err)
	}

	return prog, nil
}

// Evaluate evaluates an expression
func (e *Engine) Evaluate(expression string, env map[string]any) (any, error) {
	prog, err := e.Compile(expression, env)
	if err != nil {
		return nil, err
	}

	fullEnv := e.buildEnv(env)

	result, err := expr.Run(prog, fullEnv)
	if err != nil {
		return nil, fmt.Errorf("evaluate expression failed: %w", err)
	}

	return result, nil
}

// EvaluateBool evaluates an expression that should return a boolean
func (e *Engine) EvaluateBool(expression string, env map[string]any) (bool, error) {
	result, err := e.Evaluate(expression, env)
	if err != nil {
		return false, err
	}

	if b, ok := result.(bool); ok {
		return b, nil
	}

	return false, fmt.Errorf("expression result is not boolean: %T", result)
}

// EvaluateString evaluates an expression that should return a string
func (e *Engine) EvaluateString(expression string, env map[string]any) (string, error) {
	result, err := e.Evaluate(expression, env)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", result), nil
}

// Interpolate performs string template interpolation
// Supports ${expression} syntax
func (e *Engine) Interpolate(template string, env map[string]any) (string, error) {
	re := regexp.MustCompile(`\$\{([^}]+)\}`)

	var lastErr error
	result := re.ReplaceAllStringFunc(template, func(match string) string {
		exprStr := match[2 : len(match)-1] // Extract content from ${}
		val, err := e.Evaluate(exprStr, env)
		if err != nil {
			lastErr = err
			return match
		}
		return fmt.Sprintf("%v", val)
	})

	return result, lastErr
}

// buildEnv builds the full environment with functions
func (e *Engine) buildEnv(env map[string]any) map[string]any {
	e.mu.RLock()
	defer e.mu.RUnlock()

	fullEnv := make(map[string]any)
	for k, v := range e.functions {
		fullEnv[k] = v
	}
	for k, v := range env {
		fullEnv[k] = v
	}

	return fullEnv
}

// ValidateExpression validates an expression without evaluating it
func (e *Engine) ValidateExpression(expression string) error {
	_, err := expr.Compile(expression)
	return err
}
