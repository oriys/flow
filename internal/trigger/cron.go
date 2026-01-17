package trigger

import (
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// CronScheduler manages cron triggers
type CronScheduler struct {
	cron    *cron.Cron
	entries map[string]cron.EntryID // workflowID -> entryID
	mu      sync.RWMutex
	manager *Manager
}

// NewCronScheduler creates a new cron scheduler
func NewCronScheduler(manager *Manager) *CronScheduler {
	return &CronScheduler{
		cron:    cron.New(cron.WithSeconds()), // Support second-level scheduling
		entries: make(map[string]cron.EntryID),
		manager: manager,
	}
}

// Start starts the cron scheduler
func (s *CronScheduler) Start() {
	s.cron.Start()
	log.Println("Cron scheduler started")
}

// Stop stops the cron scheduler
func (s *CronScheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("Cron scheduler stopped")
}

// Add adds a cron job
func (s *CronScheduler) Add(workflowID, expression, timezone string, fn func()) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove existing entry if any
	if entryID, ok := s.entries[workflowID]; ok {
		s.cron.Remove(entryID)
	}

	// Parse schedule with optional timezone
	var schedule cron.Schedule
	var err error

	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err = parser.Parse(expression)
	if err != nil {
		return err
	}

	// Handle timezone
	if timezone != "" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			return err
		}
		schedule = &cronLocationSchedule{schedule: schedule, loc: loc}
	}

	entryID := s.cron.Schedule(schedule, cron.FuncJob(fn))
	s.entries[workflowID] = entryID

	log.Printf("Added cron job for workflow %s: %s", workflowID, expression)
	return nil
}

// Remove removes a cron job
func (s *CronScheduler) Remove(workflowID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entryID, ok := s.entries[workflowID]; ok {
		s.cron.Remove(entryID)
		delete(s.entries, workflowID)
		log.Printf("Removed cron job for workflow %s", workflowID)
	}
}

// List lists all cron entries
func (s *CronScheduler) List() []CronEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var entries []CronEntry
	for workflowID, entryID := range s.entries {
		entry := s.cron.Entry(entryID)
		entries = append(entries, CronEntry{
			WorkflowID: workflowID,
			Next:       entry.Next,
			Prev:       entry.Prev,
		})
	}
	return entries
}

// CronEntry represents a cron entry
type CronEntry struct {
	WorkflowID string    `json:"workflow_id"`
	Next       time.Time `json:"next"`
	Prev       time.Time `json:"prev"`
}

// cronLocationSchedule wraps a schedule with a location
type cronLocationSchedule struct {
	schedule cron.Schedule
	loc      *time.Location
}

func (s *cronLocationSchedule) Next(t time.Time) time.Time {
	return s.schedule.Next(t.In(s.loc))
}
