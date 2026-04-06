package order

import (
	"context"
	"errors"
	"testing"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

func TestUseCaseCreateSetsDefaultsAndSendsNotification(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	repo := &mockRepository{
		createFn: func(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
			order.ID = 1
			return order, nil
		},
	}
	publisher := &mockPublisher{}

	uc := New(repo, publisher, logger.Nop{}).(*useCase)
	uc.now = func() time.Time { return now }

	created, err := uc.Create(context.Background(), CreateOrder{
		ClientName: "  John Doe  ",
		Phone:      " +7 777 000 00 00 ",
		Address:    "  Aktobe ",
		Price:      15000,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID != 1 {
		t.Fatalf("Create() ID = %d, want 1", created.ID)
	}
	if created.Status != domainorder.StatusNew {
		t.Fatalf("Create() status = %s, want %s", created.Status, domainorder.StatusNew)
	}
	if created.CreatedAt != now || created.UpdatedAt != now {
		t.Fatalf("Create() timestamps = %v / %v, want %v", created.CreatedAt, created.UpdatedAt, now)
	}
	if created.ClientName != "John Doe" {
		t.Fatalf("Create() client name = %q, want %q", created.ClientName, "John Doe")
	}
	if len(publisher.published) != 1 {
		t.Fatalf("Publish() calls = %d, want 1", len(publisher.published))
	}
	if _, ok := publisher.published[0].(domainorder.OrderCreatedEvent); !ok {
		t.Fatalf("Publish() event type = %T, want %T", publisher.published[0], domainorder.OrderCreatedEvent{})
	}
}

func TestUseCaseUpdateStatusRejectsInvalidTransition(t *testing.T) {
	t.Parallel()

	repo := &mockRepository{
		getByIDFn: func(_ context.Context, id int64) (domainorder.Order, error) {
			return domainorder.Order{
				ID:         id,
				ClientName: "John Doe",
				Phone:      "+7 777 000 00 00",
				Address:    "Aktobe",
				Status:     domainorder.StatusNew,
				Price:      15000,
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}, nil
		},
		updateFn: func(context.Context, domainorder.Order) (domainorder.Order, error) {
			t.Fatal("Update() should not be called for invalid transition")
			return domainorder.Order{}, nil
		},
	}
	publisher := &mockPublisher{
		publishFn: func(context.Context, domainorder.Event) error {
			t.Fatal("Publish() should not be called for invalid transition")
			return nil
		},
	}

	uc := New(repo, publisher, logger.Nop{})
	_, err := uc.UpdateStatus(context.Background(), UpdateOrderStatus{
		OrderID: 1,
		Status:  domainorder.StatusReady,
	})
	if !errors.Is(err, domainorder.ErrInvalidTransition) {
		t.Fatalf("UpdateStatus() error = %v, want ErrInvalidTransition", err)
	}
}

func TestUseCaseUpdateStatusPersistsAndNotifies(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 13, 0, 0, 0, time.UTC)
	originalUpdatedAt := now.Add(-time.Hour)
	repo := &mockRepository{
		getByIDFn: func(_ context.Context, id int64) (domainorder.Order, error) {
			return domainorder.Order{
				ID:         id,
				ClientName: "John Doe",
				Phone:      "+7 777 000 00 00",
				Address:    "Aktobe",
				Status:     domainorder.StatusNew,
				Price:      15000,
				CreatedAt:  now.Add(-2 * time.Hour),
				UpdatedAt:  originalUpdatedAt,
			}, nil
		},
		updateFn: func(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
			if order.Status != domainorder.StatusPickedUp {
				t.Fatalf("Update() status = %s, want %s", order.Status, domainorder.StatusPickedUp)
			}
			if order.UpdatedAt != now {
				t.Fatalf("Update() updatedAt = %v, want %v", order.UpdatedAt, now)
			}
			return order, nil
		},
	}
	publisher := &mockPublisher{}

	uc := New(repo, publisher, logger.Nop{}).(*useCase)
	uc.now = func() time.Time { return now }

	updated, err := uc.UpdateStatus(context.Background(), UpdateOrderStatus{
		OrderID: 1,
		Status:  domainorder.StatusPickedUp,
	})
	if err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}
	if updated.Status != domainorder.StatusPickedUp {
		t.Fatalf("UpdateStatus() status = %s, want %s", updated.Status, domainorder.StatusPickedUp)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("Publish() calls = %d, want 1", len(publisher.published))
	}
	if _, ok := publisher.published[0].(domainorder.OrderStatusUpdatedEvent); !ok {
		t.Fatalf("Publish() event type = %T, want %T", publisher.published[0], domainorder.OrderStatusUpdatedEvent{})
	}
}

func TestUseCaseListNormalizesLimit(t *testing.T) {
	t.Parallel()

	repo := &mockRepository{
		listFn: func(_ context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
			if filter.Limit != defaultListLimit {
				t.Fatalf("List() limit = %d, want %d", filter.Limit, defaultListLimit)
			}
			if filter.Offset != 5 {
				t.Fatalf("List() offset = %d, want 5", filter.Offset)
			}
			return []domainorder.Order{{ID: 1, Status: domainorder.StatusNew}}, nil
		},
	}

	uc := New(repo, nil, logger.Nop{})
	orders, err := uc.List(context.Background(), ListOrders{Limit: 0, Offset: 5})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("List() len = %d, want 1", len(orders))
	}
}

func TestUseCaseFindStuckReturnsInProgressOrdersOlderThanThreshold(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 15, 0, 0, 0, time.UTC)
	repo := &mockRepository{
		listFn: func(_ context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
			if filter.Status == nil || *filter.Status != domainorder.StatusInProgress {
				t.Fatalf("FindStuck() status filter = %v, want %s", filter.Status, domainorder.StatusInProgress)
			}
			if filter.UpdatedBefore == nil {
				t.Fatal("FindStuck() expected UpdatedBefore to be set")
			}
			want := now.Add(-2 * time.Hour)
			if !filter.UpdatedBefore.Equal(want) {
				t.Fatalf("FindStuck() updatedBefore = %v, want %v", *filter.UpdatedBefore, want)
			}
			return []domainorder.Order{{ID: 42, Status: domainorder.StatusInProgress}}, nil
		},
	}

	uc := New(repo, nil, logger.Nop{}).(*useCase)
	uc.now = func() time.Time { return now }

	orders, err := uc.FindStuck(context.Background(), FindStuckOrders{OlderThan: 2 * time.Hour})
	if err != nil {
		t.Fatalf("FindStuck() error = %v", err)
	}
	if len(orders) != 1 || orders[0].ID != 42 {
		t.Fatalf("FindStuck() = %+v, want one order with ID 42", orders)
	}
}

type mockRepository struct {
	getByIDFn func(ctx context.Context, id int64) (domainorder.Order, error)
	listFn    func(ctx context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error)
	createFn  func(ctx context.Context, order domainorder.Order) (domainorder.Order, error)
	updateFn  func(ctx context.Context, order domainorder.Order) (domainorder.Order, error)
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (domainorder.Order, error) {
	if m.getByIDFn == nil {
		return domainorder.Order{}, errors.New("unexpected GetByID call")
	}
	return m.getByIDFn(ctx, id)
}

func (m *mockRepository) List(ctx context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
	if m.listFn == nil {
		return nil, errors.New("unexpected List call")
	}
	return m.listFn(ctx, filter)
}

func (m *mockRepository) Create(ctx context.Context, order domainorder.Order) (domainorder.Order, error) {
	if m.createFn == nil {
		return domainorder.Order{}, errors.New("unexpected Create call")
	}
	return m.createFn(ctx, order)
}

func (m *mockRepository) Update(ctx context.Context, order domainorder.Order) (domainorder.Order, error) {
	if m.updateFn == nil {
		return domainorder.Order{}, errors.New("unexpected Update call")
	}
	return m.updateFn(ctx, order)
}

type mockPublisher struct {
	published []domainorder.Event
	publishFn func(ctx context.Context, event domainorder.Event) error
}

func (m *mockPublisher) Publish(ctx context.Context, event domainorder.Event) error {
	m.published = append(m.published, event)
	if m.publishFn == nil {
		return nil
	}
	return m.publishFn(ctx, event)
}
