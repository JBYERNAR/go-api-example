package orderhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

func TestHandlerCreateAndGetByID(t *testing.T) {
	t.Parallel()

	server := newTestServer()

	createResponse := performJSONRequest(t, server, http.MethodPost, "/orders", map[string]any{
		"client_name": "John Doe",
		"phone":       "+7 777 000 00 00",
		"address":     "Aktobe",
		"price":       15000,
	})
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /orders status = %d, want %d", createResponse.Code, http.StatusCreated)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/orders/1", nil)
	getResponse := httptest.NewRecorder()
	server.ServeHTTP(getResponse, getRequest)

	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET /orders/1 status = %d, want %d", getResponse.Code, http.StatusOK)
	}

	var order OrderResponse
	if err := json.NewDecoder(getResponse.Body).Decode(&order); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if order.ID != 1 {
		t.Fatalf("GET /orders/1 ID = %d, want 1", order.ID)
	}
	if order.Status != string(domainorder.StatusNew) {
		t.Fatalf("GET /orders/1 status = %q, want %q", order.Status, domainorder.StatusNew)
	}
}

func TestHandlerUpdateStatusReturnsConflictForInvalidTransition(t *testing.T) {
	t.Parallel()

	server := newTestServer()

	createResponse := performJSONRequest(t, server, http.MethodPost, "/orders", map[string]any{
		"client_name": "John Doe",
		"phone":       "+7 777 000 00 00",
		"address":     "Aktobe",
		"price":       15000,
	})
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /orders status = %d, want %d", createResponse.Code, http.StatusCreated)
	}

	updateResponse := performJSONRequest(t, server, http.MethodPatch, "/orders/1/status", map[string]any{
		"status": domainorder.StatusReady,
	})
	if updateResponse.Code != http.StatusConflict {
		t.Fatalf("PATCH /orders/1/status status = %d, want %d", updateResponse.Code, http.StatusConflict)
	}
}

func TestHandlerListSupportsPagination(t *testing.T) {
	t.Parallel()

	server := newTestServer()

	for i := 0; i < 3; i++ {
		resp := performJSONRequest(t, server, http.MethodPost, "/orders", map[string]any{
			"client_name": "John Doe",
			"phone":       "+7 777 000 00 00",
			"address":     "Aktobe",
			"price":       15000,
		})
		if resp.Code != http.StatusCreated {
			t.Fatalf("POST /orders status = %d, want %d", resp.Code, http.StatusCreated)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/orders?limit=2&offset=1", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /orders status = %d, want %d", response.Code, http.StatusOK)
	}

	var payload ListOrdersResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Items) != 2 {
		t.Fatalf("GET /orders item count = %d, want 2", len(payload.Items))
	}
	if payload.Items[0].ID != 2 {
		t.Fatalf("GET /orders first item ID = %d, want 2", payload.Items[0].ID)
	}
}

func newTestServer() *http.ServeMux {
	repo := &testRepository{}
	uc := orderuc.New(repo, nil, logger.Nop{})
	handler := NewHandler(uc)

	mux := http.NewServeMux()
	handler.Register(mux)

	return mux
}

func performJSONRequest(t *testing.T, handler http.Handler, method string, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	return resp
}

type testRepository struct {
	nextID int64
	byID   map[int64]domainorder.Order
	ids    []int64
}

func (r *testRepository) GetByID(_ context.Context, id int64) (domainorder.Order, error) {
	if order, ok := r.orders()[id]; ok {
		return order, nil
	}
	return domainorder.Order{}, domainorder.ErrNotFound
}

func (r *testRepository) List(_ context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
	orders := make([]domainorder.Order, 0, len(r.ids))
	for _, id := range r.ids {
		order := r.byID[id]
		if filter.Status != nil && order.Status != *filter.Status {
			continue
		}
		if filter.UpdatedBefore != nil && !order.UpdatedAt.Before(*filter.UpdatedBefore) {
			continue
		}
		orders = append(orders, order)
	}

	if filter.Offset >= len(orders) {
		return []domainorder.Order{}, nil
	}

	end := len(orders)
	if filter.Limit > 0 && filter.Offset+filter.Limit < end {
		end = filter.Offset + filter.Limit
	}

	return append([]domainorder.Order(nil), orders[filter.Offset:end]...), nil
}

func (r *testRepository) Create(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
	if r.byID == nil {
		r.byID = make(map[int64]domainorder.Order)
	}
	r.nextID++
	order.ID = r.nextID
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now().UTC()
	}
	if order.UpdatedAt.IsZero() {
		order.UpdatedAt = order.CreatedAt
	}
	r.byID[order.ID] = order
	r.ids = append(r.ids, order.ID)
	return order, nil
}

func (r *testRepository) Update(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
	if _, ok := r.orders()[order.ID]; !ok {
		return domainorder.Order{}, domainorder.ErrNotFound
	}
	r.byID[order.ID] = order
	return order, nil
}

func (r *testRepository) orders() map[int64]domainorder.Order {
	if r.byID == nil {
		r.byID = make(map[int64]domainorder.Order)
	}
	return r.byID
}

var _ domainorder.Repository = (*testRepository)(nil)
