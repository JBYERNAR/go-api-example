package order

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type UseCase interface {
	Create(ctx context.Context, input CreateOrder) (domainorder.Order, error)
	UpdateStatus(ctx context.Context, input UpdateOrderStatus) (domainorder.Order, error)
	GetByID(ctx context.Context, id int64) (domainorder.Order, error)
	List(ctx context.Context, input ListOrders) ([]domainorder.Order, error)
}

type CreateOrder struct {
	ClientName string
	Phone      string
	Address    string
	Price      int64
}

type UpdateOrderStatus struct {
	OrderID int64
	Status  domainorder.Status
}

type ListOrders struct {
	Limit  int
	Offset int
}

type useCase struct {
	repo     domainorder.Repository
	notifier domainorder.Notifier
	logger   logger.Logger
	now      func() time.Time
}

func New(
	repo domainorder.Repository,
	notifier domainorder.Notifier,
	log logger.Logger,
) UseCase {
	if repo == nil {
		panic("order usecase: nil repository")
	}
	if notifier == nil {
		notifier = noopNotifier{}
	}
	if log == nil {
		log = logger.Nop{}
	}

	return &useCase{
		repo:     repo,
		notifier: notifier,
		logger:   log,
		now:      time.Now,
	}
}

func (uc *useCase) Create(ctx context.Context, input CreateOrder) (domainorder.Order, error) {
	now := uc.now().UTC()
	order := domainorder.Order{
		ClientName: strings.TrimSpace(input.ClientName),
		Phone:      strings.TrimSpace(input.Phone),
		Address:    strings.TrimSpace(input.Address),
		Price:      input.Price,
		Status:     domainorder.StatusNew,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := order.Validate(); err != nil {
		return domainorder.Order{}, err
	}

	created, err := uc.repo.Create(ctx, order)
	if err != nil {
		return domainorder.Order{}, fmt.Errorf("create order: %w", err)
	}

	if err := uc.notifier.NotifyOrderCreated(ctx, created); err != nil {
		uc.logger.Warn("order created notification failed", "order_id", created.ID, "err", err)
	}

	return created, nil
}

func (uc *useCase) UpdateStatus(ctx context.Context, input UpdateOrderStatus) (domainorder.Order, error) {
	if input.OrderID <= 0 {
		return domainorder.Order{}, fmt.Errorf("%w: order id must be positive", domainorder.ErrInvalidData)
	}

	current, err := uc.repo.GetByID(ctx, input.OrderID)
	if err != nil {
		return domainorder.Order{}, fmt.Errorf("get order for status update: %w", err)
	}

	if err := current.TransitionTo(input.Status, uc.now().UTC()); err != nil {
		return domainorder.Order{}, err
	}

	updated, err := uc.repo.Update(ctx, current)
	if err != nil {
		return domainorder.Order{}, fmt.Errorf("update order status: %w", err)
	}

	if err := uc.notifier.NotifyStatusChanged(ctx, updated); err != nil {
		uc.logger.Warn("order status notification failed", "order_id", updated.ID, "status", updated.Status, "err", err)
	}

	return updated, nil
}

func (uc *useCase) GetByID(ctx context.Context, id int64) (domainorder.Order, error) {
	if id <= 0 {
		return domainorder.Order{}, fmt.Errorf("%w: order id must be positive", domainorder.ErrInvalidData)
	}

	order, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return domainorder.Order{}, fmt.Errorf("get order by id: %w", err)
	}

	return order, nil
}

func (uc *useCase) List(ctx context.Context, input ListOrders) ([]domainorder.Order, error) {
	if input.Offset < 0 {
		return nil, fmt.Errorf("%w: offset must be non-negative", domainorder.ErrInvalidData)
	}

	filter := domainorder.ListFilter{
		Limit:  normalizeLimit(input.Limit),
		Offset: input.Offset,
	}

	orders, err := uc.repo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return orders, nil
}

func normalizeLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultListLimit
	case limit > maxListLimit:
		return maxListLimit
	default:
		return limit
	}
}

type noopNotifier struct{}

func (noopNotifier) NotifyOrderCreated(context.Context, domainorder.Order) error {
	return nil
}

func (noopNotifier) NotifyStatusChanged(context.Context, domainorder.Order) error {
	return nil
}
