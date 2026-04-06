package ordercli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

func TestRunnerCreateOrderCommand(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	runner := NewRunner(&mockUseCase{
		createFn: func(_ context.Context, input orderuc.CreateOrder) (domainorder.Order, error) {
			if input.ClientName != "John" || input.Price != 1000 {
				t.Fatalf("Create() input = %+v", input)
			}
			return domainorder.Order{ID: 1, Status: domainorder.StatusNew}, nil
		},
	}, &output)

	err := runner.Run(context.Background(), []string{
		"create-order",
		"--name=John",
		"--phone=123",
		"--address=Street",
		"--price=1000",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(output.String(), "created order #1 status=NEW") {
		t.Fatalf("Run() output = %q", output.String())
	}
}

type mockUseCase struct {
	createFn    func(ctx context.Context, input orderuc.CreateOrder) (domainorder.Order, error)
	updateFn    func(ctx context.Context, input orderuc.UpdateOrderStatus) (domainorder.Order, error)
	getByIDFn   func(ctx context.Context, id int64) (domainorder.Order, error)
	listFn      func(ctx context.Context, input orderuc.ListOrders) ([]domainorder.Order, error)
	findStuckFn func(ctx context.Context, input orderuc.FindStuckOrders) ([]domainorder.Order, error)
}

func (m *mockUseCase) Create(ctx context.Context, input orderuc.CreateOrder) (domainorder.Order, error) {
	return m.createFn(ctx, input)
}

func (m *mockUseCase) UpdateStatus(ctx context.Context, input orderuc.UpdateOrderStatus) (domainorder.Order, error) {
	if m.updateFn == nil {
		return domainorder.Order{}, nil
	}
	return m.updateFn(ctx, input)
}

func (m *mockUseCase) GetByID(ctx context.Context, id int64) (domainorder.Order, error) {
	if m.getByIDFn == nil {
		return domainorder.Order{}, nil
	}
	return m.getByIDFn(ctx, id)
}

func (m *mockUseCase) List(ctx context.Context, input orderuc.ListOrders) ([]domainorder.Order, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx, input)
}

func (m *mockUseCase) FindStuck(ctx context.Context, input orderuc.FindStuckOrders) ([]domainorder.Order, error) {
	if m.findStuckFn == nil {
		return nil, nil
	}
	return m.findStuckFn(ctx, input)
}
