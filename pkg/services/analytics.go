package services

import (
	"fmt"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// AnalyticsService handles analytics and tracking
type AnalyticsService struct{}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{}
}

// HandleOrderPlaced tracks analytics when an order is placed
func (as *AnalyticsService) HandleOrderPlaced(event eventbus.Event) error {
	payload, ok := event.Payload.(OrderPlacedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.placed event")
	}

	fmt.Printf("📊 [Analytics Service] Tracking order %s\n", payload.OrderID[:8]+"...")
	fmt.Printf("   Customer: %s | Amount: $%.2f | Items: %d\n",
		payload.CustomerID, payload.Amount, len(payload.Items))

	return nil
}
