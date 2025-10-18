package services

import (
	"fmt"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// WarehouseService handles warehouse operations
type WarehouseService struct{}

// NewWarehouseService creates a new warehouse service
func NewWarehouseService() *WarehouseService {
	return &WarehouseService{}
}

// HandleOrderPlaced notifies warehouse when an order is placed
func (ws *WarehouseService) HandleOrderPlaced(event eventbus.Event) error {
	payload, ok := event.Payload.(OrderPlacedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.placed event")
	}

	fmt.Printf("🏭 [Warehouse Service] Preparing shipment for order %s\n", payload.OrderID[:8]+"...")
	fmt.Printf("   Items to ship: %d\n", len(payload.Items))

	return nil
}
