package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/cyo/flow/internal/domain"
	"github.com/cyo/flow/internal/storage"
)

// FileStore implements storage using JSON/YAML files
type FileStore struct {
	workflowDir  string
	executionDir string
	workflows    map[string]*domain.Workflow
	executions   map[string]*domain.Execution
	mu           sync.RWMutex
}

// NewFileStore creates a new file-based store
func NewFileStore(workflowDir, executionDir string) (*FileStore, error) {
	store := &FileStore{
		workflowDir:  workflowDir,
		executionDir: executionDir,
		workflows:    make(map[string]*domain.Workflow),
		executions:   make(map[string]*domain.Execution),
	}

	// Create directories if they don't exist
	if err := os.MkdirAll(workflowDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workflow directory: %w", err)
	}
	if err := os.MkdirAll(executionDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create execution directory: %w", err)
	}

	// Load existing workflows
	if err := store.loadWorkflows(); err != nil {
		return nil, fmt.Errorf("failed to load workflows: %w", err)
	}

	return store, nil
}

// loadWorkflows loads all workflow files from the workflow directory
func (s *FileStore) loadWorkflows() error {
	entries, err := os.ReadDir(s.workflowDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		if ext != ".json" && ext != ".yaml" && ext != ".yml" {
			continue
		}

		filePath := filepath.Join(s.workflowDir, entry.Name())
		workflow, err := s.loadWorkflowFile(filePath)
		if err != nil {
			fmt.Printf("Warning: failed to load workflow file %s: %v\n", filePath, err)
			continue
		}

		s.workflows[workflow.ID] = workflow
	}

	return nil
}

// loadWorkflowFile loads a single workflow file
func (s *FileStore) loadWorkflowFile(filePath string) (*domain.Workflow, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var workflow domain.Workflow
	ext := filepath.Ext(filePath)

	if ext == ".json" {
		if err := json.Unmarshal(data, &workflow); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			return nil, fmt.Errorf("failed to parse YAML: %w", err)
		}
	}

	return &workflow, nil
}

// CreateWorkflow creates a new workflow
func (s *FileStore) CreateWorkflow(ctx context.Context, workflow *domain.Workflow) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.workflows[workflow.ID]; exists {
		return domain.ErrWorkflowAlreadyExists
	}

	workflow.CreatedAt = time.Now()
	workflow.UpdatedAt = workflow.CreatedAt

	if err := s.saveWorkflow(workflow); err != nil {
		return err
	}

	s.workflows[workflow.ID] = workflow
	return nil
}

// GetWorkflow retrieves a workflow by ID
func (s *FileStore) GetWorkflow(ctx context.Context, id string) (*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	workflow, ok := s.workflows[id]
	if !ok {
		return nil, domain.ErrWorkflowNotFound
	}

	return workflow, nil
}

// UpdateWorkflow updates an existing workflow
func (s *FileStore) UpdateWorkflow(ctx context.Context, workflow *domain.Workflow) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.workflows[workflow.ID]; !exists {
		return domain.ErrWorkflowNotFound
	}

	workflow.UpdatedAt = time.Now()
	workflow.Version++

	if err := s.saveWorkflow(workflow); err != nil {
		return err
	}

	s.workflows[workflow.ID] = workflow
	return nil
}

// DeleteWorkflow deletes a workflow by ID
func (s *FileStore) DeleteWorkflow(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.workflows[id]; !exists {
		return domain.ErrWorkflowNotFound
	}

	// Delete file
	filePath := filepath.Join(s.workflowDir, id+".yaml")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete workflow file: %w", err)
	}

	// Also try JSON extension
	filePath = filepath.Join(s.workflowDir, id+".json")
	os.Remove(filePath)

	delete(s.workflows, id)
	return nil
}

// ListWorkflows lists workflows with optional filters
func (s *FileStore) ListWorkflows(ctx context.Context, filter storage.WorkflowFilter) ([]*domain.Workflow, int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Workflow

	for _, workflow := range s.workflows {
		if filter.Status != "" && workflow.Status != filter.Status {
			continue
		}
		if len(filter.Tags) > 0 && !hasAllTags(workflow.Tags, filter.Tags) {
			continue
		}
		result = append(result, workflow)
	}

	total := int64(len(result))

	if filter.Offset > 0 && filter.Offset < len(result) {
		result = result[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}

	return result, total, nil
}

// FindByWebhookPath finds workflows by webhook path
func (s *FileStore) FindByWebhookPath(ctx context.Context, path string) ([]*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Workflow

	for _, workflow := range s.workflows {
		if workflow.Status != domain.WorkflowStatusActive {
			continue
		}

		config, ok := workflow.Trigger.GetWebhookConfig()
		if !ok {
			continue
		}

		if config.Path == path {
			result = append(result, workflow)
		}
	}

	return result, nil
}

// FindByEventType finds workflows by event type
func (s *FileStore) FindByEventType(ctx context.Context, eventType string) ([]*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Workflow

	for _, workflow := range s.workflows {
		if workflow.Status != domain.WorkflowStatusActive {
			continue
		}

		config, ok := workflow.Trigger.GetEventConfig()
		if !ok {
			continue
		}

		if matchEventType(config.EventType, eventType) {
			result = append(result, workflow)
		}
	}

	return result, nil
}

// FindActiveCronWorkflows finds all active workflows with cron triggers
func (s *FileStore) FindActiveCronWorkflows(ctx context.Context) ([]*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Workflow

	for _, workflow := range s.workflows {
		if workflow.Status != domain.WorkflowStatusActive {
			continue
		}

		if workflow.Trigger.Type == domain.TriggerTypeCron {
			result = append(result, workflow)
		}
	}

	return result, nil
}

// saveWorkflow saves a workflow to a YAML file
func (s *FileStore) saveWorkflow(workflow *domain.Workflow) error {
	data, err := yaml.Marshal(workflow)
	if err != nil {
		return fmt.Errorf("failed to marshal workflow: %w", err)
	}

	filePath := filepath.Join(s.workflowDir, workflow.ID+".yaml")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write workflow file: %w", err)
	}

	return nil
}

// CreateExecution creates a new execution record
func (s *FileStore) CreateExecution(ctx context.Context, execution *domain.Execution) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.executions[execution.ID] = execution
	return s.saveExecution(execution)
}

// GetExecution retrieves an execution by ID
func (s *FileStore) GetExecution(ctx context.Context, id string) (*domain.Execution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	execution, ok := s.executions[id]
	if !ok {
		return nil, domain.ErrExecutionNotFound
	}

	return execution, nil
}

// UpdateExecution updates an existing execution
func (s *FileStore) UpdateExecution(ctx context.Context, execution *domain.Execution) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.executions[execution.ID] = execution
	return s.saveExecution(execution)
}

// ListExecutions lists executions with optional filters
func (s *FileStore) ListExecutions(ctx context.Context, filter storage.ExecutionFilter) ([]*domain.Execution, int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Execution

	for _, execution := range s.executions {
		if filter.WorkflowID != "" && execution.WorkflowID != filter.WorkflowID {
			continue
		}
		if filter.Status != "" && execution.Status != filter.Status {
			continue
		}
		result = append(result, execution)
	}

	total := int64(len(result))

	if filter.Offset > 0 && filter.Offset < len(result) {
		result = result[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}

	return result, total, nil
}

// DeleteExecution deletes an execution by ID
func (s *FileStore) DeleteExecution(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.executions, id)

	filePath := filepath.Join(s.executionDir, id+".json")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

func (s *FileStore) saveExecution(execution *domain.Execution) error {
	data, err := json.MarshalIndent(execution, "", "  ")
	if err != nil {
		return err
	}

	filePath := filepath.Join(s.executionDir, execution.ID+".json")
	return os.WriteFile(filePath, data, 0644)
}

// Close closes the store
func (s *FileStore) Close() error {
	return nil
}

// Helper functions

func hasAllTags(workflowTags, filterTags []string) bool {
	tagMap := make(map[string]bool)
	for _, tag := range workflowTags {
		tagMap[tag] = true
	}
	for _, tag := range filterTags {
		if !tagMap[tag] {
			return false
		}
	}
	return true
}

func matchEventType(pattern, eventType string) bool {
	pattern = strings.ReplaceAll(pattern, ".", "\\.")
	pattern = strings.ReplaceAll(pattern, "*", ".*")
	pattern = "^" + pattern + "$"

	matched, _ := regexp.MatchString(pattern, eventType)
	return matched
}
