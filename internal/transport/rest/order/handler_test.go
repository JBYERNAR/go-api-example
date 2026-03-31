package orderhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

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
	repo := newTestRepository()
	notifier := stubNotifier{}
	uc := orderuc.New(repo, notifier, logger.Nop{})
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

type stubNotifier struct{}

func (stubNotifier) NotifyOrderCreated(_ context.Context, _ domainorder.Order) error {
	return nil
}

func (stubNotifier) NotifyStatusChanged(_ context.Context, _ domainorder.Order) error {
	return nil
}

type testRepository struct {
	mu     sync.RWMutex
	nextID int64
	byID   map[int64]domainorder.Order
	ids    []int64
}

func newTestRepository() *testRepository {
	return &testRepository{
		nextID: 1,
		byID:   make(map[int64]domainorder.Order),
	}
}

func (r *testRepository) GetByID(_ context.Context, id int64) (domainorder.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.byID[id]
	if !ok {
		return domainorder.Order{}, domainorder.ErrNotFound
	}

	return order, nil
}

func (r *testRepository) List(_ context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if filter.Offset >= len(r.ids) {
		return []domainorder.Order{}, nil
	}

	end := filter.Offset + filter.Limit
	if end > len(r.ids) {
		end = len(r.ids)
	}

	orders := make([]domainorder.Order, 0, end-filter.Offset)
	for _, id := range r.ids[filter.Offset:end] {
		orders = append(orders, r.byID[id])
	}

	return orders, nil
}

func (r *testRepository) Create(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order.ID = r.nextID
	r.nextID++
	r.byID[order.ID] = order
	r.ids = append(r.ids, order.ID)

	return order, nil
}

func (r *testRepository) Update(_ context.Context, order domainorder.Order) (domainorder.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.byID[order.ID]; !ok {
		return domainorder.Order{}, domainorder.ErrNotFound
	}

	r.byID[order.ID] = order
	return order, nil
}
