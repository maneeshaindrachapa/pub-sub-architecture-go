package eventstore

import (
	"sync"
	"time"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// EventStore provides persistence for events
type EventStore struct {
	events []eventbus.Event
	mu     sync.RWMutex
}

// NewEventStore creates a new event store instance
func NewEventStore() *EventStore {
	return &EventStore{
		events: make([]eventbus.Event, 0),
	}
}

// Save persists an event to the store
func (es *EventStore) Save(event eventbus.Event) error {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.events = append(es.events, event)
	return nil
}

// GetByType retrieves all events of a specific type
func (es *EventStore) GetByType(eventType string) []eventbus.Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	var filtered []eventbus.Event
	for _, event := range es.events {
		if event.Type == eventType {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

// GetAll retrieves all events
func (es *EventStore) GetAll() []eventbus.Event {
	es.mu.RLock()
	defer es.mu.RUnlock()
	return append([]eventbus.Event{}, es.events...)
}

// GetByTimeRange retrieves events within a time range
func (es *EventStore) GetByTimeRange(start, end time.Time) []eventbus.Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	var filtered []eventbus.Event
	for _, event := range es.events {
		if event.Timestamp.After(start) && event.Timestamp.Before(end) {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

// Count returns the total number of events
func (es *EventStore) Count() int {
	es.mu.RLock()
	defer es.mu.RUnlock()
	return len(es.events)
}

// GetLatest retrieves the N most recent events
func (es *EventStore) GetLatest(n int) []eventbus.Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	if n > len(es.events) {
		n = len(es.events)
	}

	start := len(es.events) - n
	return append([]eventbus.Event{}, es.events[start:]...)
}
