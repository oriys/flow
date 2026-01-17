package trigger

import (
	"context"
	"log"
	"sync"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/engine"
	"github.com/cyo/flow/internal/storage"
)

// Manager manages all trigger types
type Manager struct {
	store    storage.WorkflowStore
	executor *engine.Executor
	cron     *CronScheduler
	eventBus *EventBus
	webhooks map[string][]*domain.Workflow // path -> workflows
	mu       sync.RWMutex
}

// NewManager creates a new trigger manager
func NewManager(store storage.WorkflowStore, executor *engine.Executor) *Manager {
	m := &Manager{
		store:    store,
		executor: executor,
		webhooks: make(map[string][]*domain.Workflow),
	}
	m.cron = NewCronScheduler(m)
	m.eventBus = NewEventBus(m)
	return m
}

// Start starts the trigger manager
func (m *Manager) Start(ctx context.Context) error {
	// Load all active workflows
	workflows, _, err := m.store.ListWorkflows(ctx, storage.WorkflowFilter{
		Status: domain.WorkflowStatusActive,
	})
	if err != nil {
		return err
	}

	// Register triggers
	for _, wf := range workflows {
		if err := m.Register(ctx, wf); err != nil {
			log.Printf("Warning: failed to register workflow %s: %v", wf.ID, err)
			continue
		}
	}

	// Start cron scheduler
	m.cron.Start()

	log.Printf("Trigger manager started with %d workflows", len(workflows))
	return nil
}

// Stop stops the trigger manager
func (m *Manager) Stop(ctx context.Context) error {
	m.cron.Stop()
	return nil
}

// Register registers a workflow's trigger
func (m *Manager) Register(ctx context.Context, workflow *domain.Workflow) error {
	switch workflow.Trigger.Type {
	case domain.TriggerTypeWebhook:
		return m.registerWebhook(workflow)
	case domain.TriggerTypeCron:
		return m.registerCron(workflow)
	case domain.TriggerTypeEvent:
		return m.registerEvent(workflow)
	}
	return nil
}

// Unregister unregisters a workflow's trigger
func (m *Manager) Unregister(ctx context.Context, workflowID string) error {
	m.cron.Remove(workflowID)
	m.eventBus.Unsubscribe(workflowID)
	m.removeWebhook(workflowID)
	return nil
}

// Reload reloads a workflow's trigger
func (m *Manager) Reload(ctx context.Context, workflow *domain.Workflow) error {
	m.Unregister(ctx, workflow.ID)
	if workflow.Status == domain.WorkflowStatusActive {
		return m.Register(ctx, workflow)
	}
	return nil
}

// registerWebhook registers a webhook trigger
func (m *Manager) registerWebhook(workflow *domain.Workflow) error {
	config, ok := workflow.Trigger.GetWebhookConfig()
	if !ok {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.webhooks[config.Path] = append(m.webhooks[config.Path], workflow)
	log.Printf("Registered webhook trigger for workflow %s at path %s", workflow.ID, config.Path)
	return nil
}

// removeWebhook removes webhook registrations for a workflow
func (m *Manager) removeWebhook(workflowID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for path, workflows := range m.webhooks {
		var remaining []*domain.Workflow
		for _, wf := range workflows {
			if wf.ID != workflowID {
				remaining = append(remaining, wf)
			}
		}
		m.webhooks[path] = remaining
	}
}

// registerCron registers a cron trigger
func (m *Manager) registerCron(workflow *domain.Workflow) error {
	config, ok := workflow.Trigger.GetCronConfig()
	if !ok {
		return nil
	}

	return m.cron.Add(workflow.ID, config.Expression, config.Timezone, func() {
		m.triggerWorkflow(workflow, config.Payload)
	})
}

// registerEvent registers an event trigger
func (m *Manager) registerEvent(workflow *domain.Workflow) error {
	config, ok := workflow.Trigger.GetEventConfig()
	if !ok {
		return nil
	}

	return m.eventBus.Subscribe(workflow.ID, config.EventType, func(event Event) {
		m.triggerWorkflow(workflow, event.Data)
	})
}

// triggerWorkflow triggers a workflow execution
func (m *Manager) triggerWorkflow(workflow *domain.Workflow, input map[string]any) {
	_, err := m.executor.ExecuteAsync(context.Background(), workflow, input)
	if err != nil {
		log.Printf("Failed to trigger workflow %s: %v", workflow.ID, err)
	}
}

// FindWebhookWorkflows finds workflows by webhook path
func (m *Manager) FindWebhookWorkflows(ctx context.Context, path string) ([]*domain.Workflow, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.webhooks[path], nil
}

// GetExecutor returns the executor
func (m *Manager) GetExecutor() *engine.Executor {
	return m.executor
}

// PublishEvent publishes an event to the event bus
func (m *Manager) PublishEvent(event Event) {
	m.eventBus.Publish(event)
}
