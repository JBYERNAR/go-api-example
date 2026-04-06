package order

import "context"

const (
	EventNameOrderCreated       = "order.created"
	EventNameOrderStatusUpdated = "order.status_updated"
)

type Event interface {
	EventName() string
}

type EventPublisher interface {
	Publish(ctx context.Context, event Event) error
}

type EventHandler interface {
	Handle(ctx context.Context, event Event) error
}

type OrderCreatedEvent struct {
	Order Order
}

func (OrderCreatedEvent) EventName() string {
	return EventNameOrderCreated
}

type OrderStatusUpdatedEvent struct {
	Order Order
}

func (OrderStatusUpdatedEvent) EventName() string {
	return EventNameOrderStatusUpdated
}
