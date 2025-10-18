package services

import (
	"time"

	"github.com/google/uuid"
	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// OrderPlacedPayload represents the data for an order placed event
type OrderPlacedPayload struct {
	OrderID    string
	CustomerID string
	Amount     float64
	Items      []string
}

// OrderService handles order-related operations
type OrderService struct {
	bus *eventbus.EventBus
}

// NewOrderService creates a new order service
func NewOrderService(bus *eventbus.EventBus) *OrderService {
	return &OrderService{
		bus: bus,
	}
}

// CreateOrder creates a new order and publishes an event
func (os *OrderService) CreateOrder(customerID string, items []string, amount float64) error {
	orderID := uuid.New().String()

	event := eventbus.Event{
		ID:        uuid.New().String(),
		Type:      "order.placed",
		Timestamp: time.Now(),
		Payload: OrderPlacedPayload{
			OrderID:    orderID,
			CustomerID: customerID,
			Amount:     amount,
			Items:      items,
		},
	}

	return os.bus.Publish(event)
}
