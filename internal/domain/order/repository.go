package order

import "context"

type ListFilter struct {
	Limit  int
	Offset int
}

type Repository interface {
	GetByID(ctx context.Context, id int64) (Order, error)
	List(ctx context.Context, filter ListFilter) ([]Order, error)
	Create(ctx context.Context, order Order) (Order, error)
	Update(ctx context.Context, order Order) (Order, error)
}

type Notifier interface {
	NotifyOrderCreated(ctx context.Context, order Order) error
	NotifyStatusChanged(ctx context.Context, order Order) error
}
