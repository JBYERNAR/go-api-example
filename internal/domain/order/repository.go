package order

import (
	"context"
	"time"
)

type ListFilter struct {
	Status        *Status
	Limit         int
	Offset        int
	UpdatedBefore *time.Time
}

type Repository interface {
	GetByID(ctx context.Context, id int64) (Order, error)
	List(ctx context.Context, filter ListFilter) ([]Order, error)
	Create(ctx context.Context, order Order) (Order, error)
	Update(ctx context.Context, order Order) (Order, error)
}
