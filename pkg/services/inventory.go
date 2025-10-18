package services

import (
	"fmt"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// InventoryService handles inventory management
type InventoryService struct{}

// NewInventoryService creates a new inventory service
func NewInventoryService() *InventoryService {
	return &InventoryService{}
}

// HandleOrderPlaced reserves inventory when an order is placed
func (is *InventoryService) HandleOrderPlaced(event eventbus.Event) error {
	payload, ok := event.Payload.(OrderPlacedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.placed event")
	}

	fmt.Printf("📦 [Inventory Service] Reserving inventory for order %s\n", payload.OrderID[:8]+"...")
	for _, item := range payload.Items {
		fmt.Printf("   - Reserved: %s\n", item)
	}

	return nil
}
