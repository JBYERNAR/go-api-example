package postgresorder

import (
	"context"
	"errors"
	"testing"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/postgres/postgrestest"
)

func TestRepositoryListAppliesFiltersAndMapsRows(t *testing.T) {
	t.Parallel()

	updatedBefore := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	status := domainorder.StatusInProgress

	stub, err := postgrestest.Open(postgrestest.Script{
		Queries: []postgrestest.QueryExpectation{
			{
				SQL: `
					SELECT id, client_name, phone, address, status, price, created_at, updated_at
					FROM orders
					WHERE status = $1 AND updated_at < $2
					ORDER BY id
					LIMIT $3
					OFFSET $4
				`,
				Args: []any{string(status), updatedBefore, 10, 5},
				Columns: []string{
					"id",
					"client_name",
					"phone",
					"address",
					"status",
					"price",
					"created_at",
					"updated_at",
				},
				Rows: [][]any{
					{int64(42), "John Doe", "+7 777 000 00 00", "Aktobe", string(status), int64(15000), updatedBefore.Add(-time.Hour), updatedBefore.Add(-30 * time.Minute)},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() {
		if err := stub.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	repo := New(stub.DB)
	orders, err := repo.List(context.Background(), domainorder.ListFilter{
		Status:        &status,
		UpdatedBefore: &updatedBefore,
		Limit:         10,
		Offset:        5,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("List() len = %d, want 1", len(orders))
	}
	if orders[0].ID != 42 || orders[0].Status != status {
		t.Fatalf("List() item = %+v, want ID 42 and status %s", orders[0], status)
	}
}

func TestRepositoryGetByIDMapsNotFound(t *testing.T) {
	t.Parallel()

	stub, err := postgrestest.Open(postgrestest.Script{
		Queries: []postgrestest.QueryExpectation{
			{
				SQL: `
					SELECT id, client_name, phone, address, status, price, created_at, updated_at
					FROM orders
					WHERE id = $1
				`,
				Args: []any{int64(99)},
				Columns: []string{
					"id",
					"client_name",
					"phone",
					"address",
					"status",
					"price",
					"created_at",
					"updated_at",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() {
		if err := stub.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	repo := New(stub.DB)
	_, err = repo.GetByID(context.Background(), 99)
	if !errors.Is(err, domainorder.ErrNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrNotFound", err)
	}
}
