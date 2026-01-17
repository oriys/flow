package domain

// TriggerType represents the type of trigger
type TriggerType string

const (
	TriggerTypeWebhook TriggerType = "webhook"
	TriggerTypeCron    TriggerType = "cron"
	TriggerTypeEvent   TriggerType = "event"
)

// TriggerConfig represents trigger configuration
type TriggerConfig struct {
	Type   TriggerType `json:"type" yaml:"type"`
	Config any         `json:"config" yaml:"config"`
}

// WebhookTriggerConfig represents webhook trigger configuration
type WebhookTriggerConfig struct {
	// Unique webhook path identifier
	Path string `json:"path" yaml:"path"`
	// Allowed HTTP methods
	Methods []string `json:"methods,omitempty" yaml:"methods,omitempty"`
	// Request header validation
	Headers map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	// Signature verification configuration
	Signature *SignatureConfig `json:"signature,omitempty" yaml:"signature,omitempty"`
}

// SignatureConfig represents signature verification configuration
type SignatureConfig struct {
	Header    string `json:"header" yaml:"header"`       // e.g., "X-Signature"
	Algorithm string `json:"algorithm" yaml:"algorithm"` // e.g., "sha256"
	Secret    string `json:"secret" yaml:"secret"`       // Can use env var reference ${ENV_VAR}
}

// CronTriggerConfig represents cron trigger configuration
type CronTriggerConfig struct {
	// Cron expression (supports seconds)
	Expression string `json:"expression" yaml:"expression"`
	// Timezone
	Timezone string `json:"timezone,omitempty" yaml:"timezone,omitempty"`
	// Static input data
	Payload map[string]any `json:"payload,omitempty" yaml:"payload,omitempty"`
}

// EventTriggerConfig represents event trigger configuration
type EventTriggerConfig struct {
	// Event type (supports wildcards)
	EventType string `json:"event_type" yaml:"event_type"`
	// Event source filter
	Source string `json:"source,omitempty" yaml:"source,omitempty"`
	// Additional filter condition expression
	Filter string `json:"filter,omitempty" yaml:"filter,omitempty"`
}

// GetWebhookConfig returns the webhook configuration if trigger type is webhook
func (t *TriggerConfig) GetWebhookConfig() (*WebhookTriggerConfig, bool) {
	if t.Type != TriggerTypeWebhook {
		return nil, false
	}
	if config, ok := t.Config.(*WebhookTriggerConfig); ok {
		return config, true
	}
	if config, ok := t.Config.(map[string]any); ok {
		return mapToWebhookConfig(config), true
	}
	return nil, false
}

// GetCronConfig returns the cron configuration if trigger type is cron
func (t *TriggerConfig) GetCronConfig() (*CronTriggerConfig, bool) {
	if t.Type != TriggerTypeCron {
		return nil, false
	}
	if config, ok := t.Config.(*CronTriggerConfig); ok {
		return config, true
	}
	if config, ok := t.Config.(map[string]any); ok {
		return mapToCronConfig(config), true
	}
	return nil, false
}

// GetEventConfig returns the event configuration if trigger type is event
func (t *TriggerConfig) GetEventConfig() (*EventTriggerConfig, bool) {
	if t.Type != TriggerTypeEvent {
		return nil, false
	}
	if config, ok := t.Config.(*EventTriggerConfig); ok {
		return config, true
	}
	if config, ok := t.Config.(map[string]any); ok {
		return mapToEventConfig(config), true
	}
	return nil, false
}

func mapToWebhookConfig(m map[string]any) *WebhookTriggerConfig {
	config := &WebhookTriggerConfig{}
	if v, ok := m["path"].(string); ok {
		config.Path = v
	}
	if v, ok := m["methods"].([]any); ok {
		for _, method := range v {
			if s, ok := method.(string); ok {
				config.Methods = append(config.Methods, s)
			}
		}
	}
	if v, ok := m["headers"].(map[string]any); ok {
		config.Headers = make(map[string]string)
		for k, val := range v {
			if s, ok := val.(string); ok {
				config.Headers[k] = s
			}
		}
	}
	return config
}

func mapToCronConfig(m map[string]any) *CronTriggerConfig {
	config := &CronTriggerConfig{}
	if v, ok := m["expression"].(string); ok {
		config.Expression = v
	}
	if v, ok := m["timezone"].(string); ok {
		config.Timezone = v
	}
	if v, ok := m["payload"].(map[string]any); ok {
		config.Payload = v
	}
	return config
}

func mapToEventConfig(m map[string]any) *EventTriggerConfig {
	config := &EventTriggerConfig{}
	if v, ok := m["event_type"].(string); ok {
		config.EventType = v
	}
	if v, ok := m["source"].(string); ok {
		config.Source = v
	}
	if v, ok := m["filter"].(string); ok {
		config.Filter = v
	}
	return config
}
