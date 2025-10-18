package eventbus

import (
	"log"
	"sync"
	"time"
)

// Event represents a domain event in the system
type Event struct {
	ID        string
	Type      string
	Payload   interface{}
	Timestamp time.Time
}

// EventHandler is a function that processes events
type EventHandler func(Event) error

// EventBus manages event subscriptions and publishing (Pub/Sub pattern)
type EventBus struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

// NewEventBus creates a new event bus instance
func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[string][]EventHandler),
	}
}

// Subscribe registers a handler for a specific event type
// Use "*" as eventType to subscribe to all events (wildcard)
func (eb *EventBus) Subscribe(eventType string, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

// Publish sends an event to all registered handlers
func (eb *EventBus) Publish(event Event) error {
	eb.mu.RLock()
	handlers := eb.handlers[event.Type]
	wildcardHandlers := eb.handlers["*"]
	eb.mu.RUnlock()

	// Execute specific event handlers
	for _, handler := range handlers {
		if err := handler(event); err != nil {
			log.Printf("Handler error for event %s: %v", event.Type, err)
			// Continue processing other handlers even if one fails
		}
	}

	// Execute wildcard handlers (e.g., event store, logging)
	for _, handler := range wildcardHandlers {
		if err := handler(event); err != nil {
			log.Printf("Wildcard handler error for event %s: %v", event.Type, err)
		}
	}

	return nil
}

// PublishAsync publishes an event asynchronously
func (eb *EventBus) PublishAsync(event Event) {
	go func() {
		if err := eb.Publish(event); err != nil {
			log.Printf("Async publish error: %v", err)
		}
	}()
}

// Unsubscribe removes all handlers for a specific event type
func (eb *EventBus) Unsubscribe(eventType string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	delete(eb.handlers, eventType)
}

// GetSubscriberCount returns the number of subscribers for an event type
func (eb *EventBus) GetSubscriberCount(eventType string) int {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	return len(eb.handlers[eventType])
}
