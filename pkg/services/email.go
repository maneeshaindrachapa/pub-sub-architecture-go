package services

import (
	"fmt"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
)

// EmailService handles email notifications
type EmailService struct{}

// NewEmailService creates a new email service
func NewEmailService() *EmailService {
	return &EmailService{}
}

// HandleOrderPlaced sends a confirmation email when an order is placed
func (es *EmailService) HandleOrderPlaced(event eventbus.Event) error {
	payload, ok := event.Payload.(OrderPlacedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.placed event")
	}

	fmt.Printf("📧 [Email Service] Sending confirmation email for order %s to customer %s\n",
		payload.OrderID[:8]+"...", payload.CustomerID)
	fmt.Printf("   Order total: $%.2f\n", payload.Amount)

	return nil
}
