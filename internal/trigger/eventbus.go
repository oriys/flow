package trigger

import (
	"log"
	"regexp"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event represents an event
type Event struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Source    string         `json:"source"`
	Data      map[string]any `json:"data"`
	Timestamp time.Time      `json:"timestamp"`
}

// NewEvent creates a new event
func NewEvent(eventType, source string, data map[string]any) Event {
	return Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Source:    source,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// EventHandler is a function that handles events
type EventHandler func(event Event)

// EventBus is an event bus for event triggers
type EventBus struct {
	subscribers map[string][]subscription // eventType pattern -> subscriptions
	mu          sync.RWMutex
	manager     *Manager
}

type subscription struct {
	workflowID string
	pattern    *regexp.Regexp
	handler    EventHandler
}

// NewEventBus creates a new event bus
func NewEventBus(manager *Manager) *EventBus {
	return &EventBus{
		subscribers: make(map[string][]subscription),
		manager:     manager,
	}
}

// Subscribe subscribes to events matching a pattern
func (b *EventBus) Subscribe(workflowID, eventTypePattern string, handler EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Convert wildcard pattern to regex
	regexPattern := wildcardToRegex(eventTypePattern)
	pattern, err := regexp.Compile(regexPattern)
	if err != nil {
		return err
	}

	sub := subscription{
		workflowID: workflowID,
		pattern:    pattern,
		handler:    handler,
	}

	b.subscribers[eventTypePattern] = append(b.subscribers[eventTypePattern], sub)
	log.Printf("Subscribed workflow %s to event pattern %s", workflowID, eventTypePattern)
	return nil
}

// Unsubscribe unsubscribes a workflow from all events
func (b *EventBus) Unsubscribe(workflowID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for pattern, subs := range b.subscribers {
		var remaining []subscription
		for _, sub := range subs {
			if sub.workflowID != workflowID {
				remaining = append(remaining, sub)
			}
		}
		b.subscribers[pattern] = remaining
	}
}

// Publish publishes an event
func (b *EventBus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	log.Printf("Publishing event: type=%s, source=%s", event.Type, event.Source)

	for _, subs := range b.subscribers {
		for _, sub := range subs {
			if sub.pattern.MatchString(event.Type) {
				// Handle asynchronously
				go func(s subscription, e Event) {
					defer func() {
						if r := recover(); r != nil {
							log.Printf("Event handler panic for workflow %s: %v", s.workflowID, r)
						}
					}()
					s.handler(e)
				}(sub, event)
			}
		}
	}
}

// PublishAsync publishes an event asynchronously
func (b *EventBus) PublishAsync(event Event) {
	go b.Publish(event)
}

// wildcardToRegex converts a wildcard pattern to regex
func wildcardToRegex(pattern string) string {
	result := "^"
	for _, char := range pattern {
		switch char {
		case '*':
			result += ".*"
		case '?':
			result += "."
		case '.':
			result += "\\."
		case '\\':
			result += "\\\\"
		default:
			result += string(char)
		}
	}
	result += "$"
	return result
}
