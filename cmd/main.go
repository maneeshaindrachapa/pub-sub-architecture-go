package main

import (
	"fmt"
	"time"

	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventbus"
	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/eventstore"
	"github.com/maneeshaindrachapa/go-event-driven-architecture-demo/pkg/services"
)

func main() {
	fmt.Println("🚀 Starting Event-Driven Architecture Example (Pub/Sub Pattern)\n")
	fmt.Println("=" + string(make([]byte, 70)) + "=\n")

	// Initialize event bus and store
	bus := eventbus.NewEventBus()
	store := eventstore.NewEventStore()

	// Store all events using wildcard subscription
	bus.Subscribe("*", func(e eventbus.Event) error {
		return store.Save(e)
	})

	// Initialize services
	orderService := services.NewOrderService(bus)
	emailService := services.NewEmailService()
	inventoryService := services.NewInventoryService()
	warehouseService := services.NewWarehouseService()
	analyticsService := services.NewAnalyticsService()

	// Subscribe services to order.placed events
	fmt.Println("📋 Subscribing services to events...")
	bus.Subscribe("order.placed", emailService.HandleOrderPlaced)
	bus.Subscribe("order.placed", inventoryService.HandleOrderPlaced)
	bus.Subscribe("order.placed", warehouseService.HandleOrderPlaced)
	bus.Subscribe("order.placed", analyticsService.HandleOrderPlaced)

	fmt.Printf("   ✓ %d subscribers registered for 'order.placed' events\n\n",
		bus.GetSubscriberCount("order.placed"))

	// Create orders
	fmt.Println("🛒 Creating orders...\n")

	// Order 1
	fmt.Println("Order 1:")
	if err := orderService.CreateOrder(
		"customer-123",
		[]string{"Laptop", "Mouse", "Keyboard"},
		1299.99,
	); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Println()
	time.Sleep(100 * time.Millisecond)

	// Order 2
	fmt.Println("Order 2:")
	if err := orderService.CreateOrder(
		"customer-123",
		[]string{"Monitor", "HDMI Cable"},
		399.99,
	); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Println()
	time.Sleep(100 * time.Millisecond)

	// Order 3
	fmt.Println("Order 3:")
	if err := orderService.CreateOrder(
		"customer-456",
		[]string{"Desk Chair", "Standing Desk"},
		749.99,
	); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Println()
	time.Sleep(100 * time.Millisecond)

	// Display event store statistics
	fmt.Println("=" + string(make([]byte, 70)) + "=\n")
	fmt.Println("📊 Event Store Statistics:")
	fmt.Printf("   Total events stored: %d\n", store.Count())

	orderEvents := store.GetByType("order.placed")
	fmt.Printf("   Order placed events: %d\n\n", len(orderEvents))

	// Show recent events
	fmt.Println("🔍 Recent Events:")
	recentEvents := store.GetLatest(3)
	for i, event := range recentEvents {
		fmt.Printf("   %d. [%s] %s at %s\n",
			i+1,
			event.Type,
			event.ID[:8]+"...",
			event.Timestamp.Format("15:04:05"))
	}
}
