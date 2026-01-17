package action

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/types"
)

// HTTPAction executes HTTP requests
type HTTPAction struct {
	client *http.Client
}

// NewHTTPAction creates a new HTTP action executor
func NewHTTPAction() *HTTPAction {
	return &HTTPAction{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Type returns the action type
func (a *HTTPAction) Type() domain.ActionType {
	return domain.ActionTypeHTTP
}

// Execute executes the HTTP action
func (a *HTTPAction) Execute(ctx context.Context, execCtx types.ExecutionContext, config map[string]any) (map[string]any, error) {
	// Parse configuration
	method := strings.ToUpper(getString(config, "method", "GET"))
	rawURL := getString(config, "url", "")
	headers := getStringMap(config, "headers")
	body := config["body"]
	bodyType := getString(config, "body_type", "json")
	timeout := getInt(config, "timeout", 30)

	// Interpolate URL
	finalURL, err := execCtx.Interpolate(rawURL)
	if err != nil {
		return nil, fmt.Errorf("failed to interpolate URL: %w", err)
	}

	// Update client timeout if specified
	client := a.client
	if timeout != 30 {
		client = &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		}
	}

	// Build request body
	var reqBody io.Reader
	var contentType string

	if body != nil {
		switch bodyType {
		case "json":
			processedBody, err := a.processBody(execCtx, body)
			if err != nil {
				return nil, fmt.Errorf("failed to process body: %w", err)
			}
			jsonData, err := json.Marshal(processedBody)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal JSON body: %w", err)
			}
			reqBody = bytes.NewReader(jsonData)
			contentType = "application/json"

		case "form":
			formData := url.Values{}
			if m, ok := body.(map[string]any); ok {
				for k, v := range m {
					val, _ := execCtx.Interpolate(fmt.Sprintf("%v", v))
					formData.Set(k, val)
				}
			}
			reqBody = strings.NewReader(formData.Encode())
			contentType = "application/x-www-form-urlencoded"

		case "raw":
			rawBody, _ := execCtx.Interpolate(fmt.Sprintf("%v", body))
			reqBody = strings.NewReader(rawBody)
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, finalURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		val, _ := execCtx.Interpolate(v)
		req.Header.Set(k, val)
	}

	// Execute request (skip if dry run)
	if execCtx.IsDryRun() {
		return map[string]any{
			"dry_run":     true,
			"method":      method,
			"url":         finalURL,
			"headers":     headers,
			"status_code": 200,
		}, nil
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Build result
	result := map[string]any{
		"status_code": resp.StatusCode,
		"headers":     headerToMap(resp.Header),
	}

	// Try to parse JSON response
	var jsonResp any
	if err := json.Unmarshal(respBody, &jsonResp); err == nil {
		result["body"] = jsonResp
	} else {
		result["body"] = string(respBody)
	}

	// Check status code
	if resp.StatusCode >= 400 {
		return result, fmt.Errorf("HTTP request failed with status %d", resp.StatusCode)
	}

	return result, nil
}

// processBody processes body values with interpolation
func (a *HTTPAction) processBody(execCtx types.ExecutionContext, body any) (any, error) {
	switch v := body.(type) {
	case string:
		return execCtx.Interpolate(v)
	case map[string]any:
		result := make(map[string]any)
		for key, value := range v {
			processed, err := a.processBody(execCtx, value)
			if err != nil {
				return nil, err
			}
			result[key] = processed
		}
		return result, nil
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			processed, err := a.processBody(execCtx, item)
			if err != nil {
				return nil, err
			}
			result[i] = processed
		}
		return result, nil
	default:
		return v, nil
	}
}

// Validate validates the action configuration
func (a *HTTPAction) Validate(config map[string]any) error {
	if _, ok := config["url"]; !ok {
		return fmt.Errorf("url is required")
	}
	return nil
}

// Schema returns the configuration schema
func (a *HTTPAction) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"method": map[string]any{
				"type":        "string",
				"enum":        []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
				"default":     "GET",
				"description": "HTTP method",
			},
			"url": map[string]any{
				"type":        "string",
				"description": "Request URL, supports ${expression} interpolation",
			},
			"headers": map[string]any{
				"type":        "object",
				"description": "Request headers",
			},
			"body": map[string]any{
				"description": "Request body, supports ${expression} interpolation",
			},
			"body_type": map[string]any{
				"type":        "string",
				"enum":        []string{"json", "form", "raw"},
				"default":     "json",
				"description": "Body content type",
			},
			"timeout": map[string]any{
				"type":        "integer",
				"default":     30,
				"description": "Request timeout in seconds",
			},
		},
		"required": []string{"url"},
	}
}

func headerToMap(h http.Header) map[string]string {
	result := make(map[string]string)
	for k, v := range h {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}
