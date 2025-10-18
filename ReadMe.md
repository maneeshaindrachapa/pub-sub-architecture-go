# Pub/Sub Architecture in Go

A comprehensive example of building pub/sub systems in Go using a lightweight pipeline with multiple subscribers.

## Features

- In-memory event bus implementing the Pub/Sub pattern
- Wildcard subscriptions for cross-cutting concerns like persistence and logging
- Event store with filtering, time-range queries, and recent-event retrieval
- Example domain services (Order, Email, Inventory, Warehouse, Analytics)
- Thread-safe components with both synchronous and async publish options

## Event-Driven Architecture Concepts

Event-driven architecture (EDA) builds systems out of loosely coupled components that communicate by publishing and reacting to immutable events. Instead of calling each other directly, services raise domain events that describe what happened, and any interested listener can process them. This yields highly decoupled, extensible systems because new consumers can subscribe without altering producers.

- **Events** represent domain facts (`order.placed`) that capture a state change.
- **Producers** emit events after completing work (this demo uses the `OrderService`).
- **Event Bus** decouples producers from consumers by routing events purely by type.
- **Subscribers/Handlers** react to events to execute side effects (Email, Inventory, Warehouse, Analytics).
- **Wildcard subscribers** (e.g., the event store) listen to every event without the publisher knowing.
- **Event Store** persists each event so the system can replay, audit, or build projections later.

## How This Example Works

1. `cmd/main.go` wires together the in-memory `EventBus`, `EventStore`, and domain services, then registers subscribers.
2. `OrderService.CreateOrder` publishes an `order.placed` event containing the order metadata.
3. The event bus fans the event out to every subscriber:
   - The event store listens with a wildcard subscription (`*`) to persist every event.
   - The email service sends a confirmation message.
   - The inventory service reserves stock for each item.
   - The warehouse service prepares a shipment.
   - The analytics service tracks the order.
4. After processing, the demo prints event store statistics and shows the latest events captured.

### Event Flow

```
+-------------+    CreateOrder    +--------------+
| cmd/main.go | ----------------> | OrderService |
+-------------+                   +--------------+
                                        |
                                        | publish order.placed
                                        v
                               +-------------------+
                               | EventBus          |
                               +-------------------+
                 _____________/  |    |     |    |    \_____________
                /               /     |     |     \                \
               v               v      v     v      v                v
   +-------------------+ +----------------+ +-----------------+ +-------------------+ +-------------------+
   | EventStore   (*)  | | EmailService   | | InventoryService| | WarehouseService  | | AnalyticsService  |
   +-------------------+ +----------------+ +-----------------+ +-------------------+ +-------------------+
```

## Installation

```bash
git clone https://github.com/maneeshaindrachapa/go-pub-sub-architecture-demo.git
cd go-pub-sub-architecture-demo
go mod download
```

## Running the Example

```bash
go run cmd/main.go
```

## Project Structure

```
go-pub-sub-architecture-demo/
├── cmd/
│   └── main.go          # Demo wiring and orchestration
├── pkg/
│   ├── eventbus/
│   │   └── eventbus.go      # Event bus implementation
│   ├── eventstore/
│   │   └── eventstore.go    # In-memory event store
│   └── services/
│       ├── order.go         # Event producer (OrderService)
│       ├── email.go         # Email subscriber
│       ├── inventory.go     # Inventory subscriber
│       ├── warehouse.go     # Warehouse subscriber
│       └── analytics.go     # Analytics subscriber
├── go.mod
└── ReadMe.md
```

## Usage Examples

### Publishing Events

```go
bus := eventbus.NewEventBus()
store := eventstore.NewEventStore()
bus.Subscribe("*", store.Save) // Persist every event

orderService := services.NewOrderService(bus)

if err := orderService.CreateOrder("customer-123", []string{"Laptop", "Mouse"}, 1299.99); err != nil {
	fmt.Printf("publish error: %v\n", err)
}
```

### Subscribing to Events

```go
emailService := services.NewEmailService()
inventoryService := services.NewInventoryService()
warehouseService := services.NewWarehouseService()
analyticsService := services.NewAnalyticsService()

bus.Subscribe("order.placed", emailService.HandleOrderPlaced)
bus.Subscribe("order.placed", inventoryService.HandleOrderPlaced)
bus.Subscribe("order.placed", warehouseService.HandleOrderPlaced)
bus.Subscribe("order.placed", analyticsService.HandleOrderPlaced)

fmt.Println(bus.GetSubscriberCount("order.placed")) // 4
```

### Inspecting Stored Events

```go
latest := store.GetLatest(3)
for _, event := range latest {
	fmt.Printf("[%s] %s\n", event.Type, event.ID)
}
```

## Production Considerations

This is a reference implementation. For production use, consider:

- Using message brokers (RabbitMQ, Kafka, NATS)
- Persistent storage (PostgreSQL, MongoDB)
- Error handling and retry mechanisms
- Event versioning
- Idempotency guarantees
- Monitoring and observability

## License

MIT License
